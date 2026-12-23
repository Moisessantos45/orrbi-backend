package embeddings

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

type CandidateSkillPromptItem struct {
	Name  string `json:"name"`
	Level uint8  `json:"level"`
}

type CandidateTrajectoryPromptItem struct {
	Title       string `json:"title"`
	CompanyName string `json:"company_name"`
	Position    string `json:"position"`
	Description string `json:"description"`
}

type CandidatePromptData struct {
	AuthID          uint64                          `gorm:"column:auth_id"`
	CandidateType   string                          `gorm:"column:candidate_type"`
	CareerName      string                          `gorm:"column:career_name"`
	Description     string                          `gorm:"column:description"`
	ContentHash     string                          `gorm:"column:content_hash"`
	HasBaseVector   bool                            `gorm:"column:has_base_vector"`
	SkillsRaw       []byte                          `gorm:"column:skills_raw"`
	Skills          []CandidateSkillPromptItem      `gorm:"-"`
	TrajectoriesRaw []byte                          `gorm:"column:trajectories_raw"`
	Trajectories    []CandidateTrajectoryPromptItem `gorm:"-"`
}

type JobOfferSkillPromptItem struct {
	Name        string `json:"name"`
	IsMandatory bool   `json:"is_mandatory"`
}

type JobOfferPromptData struct {
	JobOfferID       uint64                    `gorm:"column:job_offer_id"`
	Title            string                    `gorm:"column:title"`
	Description      string                    `gorm:"column:description"`
	Responsibilities string                    `gorm:"column:responsibilities"`
	SkillsRequired   string                    `gorm:"column:skills_required"`
	ContentHash      string                    `gorm:"column:content_hash"`
	HasEmbedding     bool                      `gorm:"column:has_embedding"`
	SkillsRaw        []byte                    `gorm:"column:skills_raw"`
	Skills           []JobOfferSkillPromptItem `gorm:"-"`
}

func skillLevelLabel(level uint8) string {
	switch level {
	case 3:
		return "avanzado"
	case 2:
		return "intermedio"
	default:
		return "básico"
	}
}

func candidateTypeLabel(candidateType string) string {
	switch strings.ToLower(strings.TrimSpace(candidateType)) {
	case "student":
		return "Estudiante"
	case "graduate":
		return "Egresado"
	default:
		return "Candidato externo"
	}
}

func BuildCandidateEmbeddingText(data CandidatePromptData) string {
	lines := make([]string, 0, 4)

	roleLabel := candidateTypeLabel(data.CandidateType)
	career := strings.TrimSpace(data.CareerName)
	if career != "" {
		lines = append(lines, fmt.Sprintf("Perfil: %s de %s.", roleLabel, career))
	} else {
		lines = append(lines, fmt.Sprintf("Perfil: %s.", roleLabel))
	}

	if len(data.Skills) > 0 {
		parts := make([]string, 0, len(data.Skills))
		for _, s := range data.Skills {
			name := strings.TrimSpace(s.Name)
			if name == "" {
				continue
			}
			parts = append(parts, fmt.Sprintf("%s (%s)", name, skillLevelLabel(s.Level)))
		}
		if len(parts) > 0 {
			lines = append(lines, fmt.Sprintf("Habilidades principales: %s.", strings.Join(parts, ", ")))
		}
	}

	if len(data.Trajectories) > 0 {
		parts := make([]string, 0, len(data.Trajectories))
		for _, t := range data.Trajectories {
			entry := make([]string, 0, 3)
			if v := strings.TrimSpace(t.Position); v != "" {
				entry = append(entry, v)
			} else if v := strings.TrimSpace(t.Title); v != "" {
				entry = append(entry, v)
			}
			if v := strings.TrimSpace(t.CompanyName); v != "" {
				entry = append(entry, fmt.Sprintf("en %s", v))
			}
			if v := strings.TrimSpace(t.Description); v != "" {
				entry = append(entry, v)
			}
			if len(entry) > 0 {
				parts = append(parts, strings.Join(entry, " "))
			}
		}
		if len(parts) > 0 {
			lines = append(lines, fmt.Sprintf("Experiencia y proyectos: %s.", strings.Join(parts, ". ")))
		}
	}

	if desc := strings.TrimSpace(data.Description); desc != "" {
		lines = append(lines, fmt.Sprintf("Resumen: %s", desc))
	}

	return strings.Join(lines, "\n")
}

func BuildJobOfferEmbeddingText(data JobOfferPromptData) string {
	lines := make([]string, 0, 4)

	if title := strings.TrimSpace(data.Title); title != "" {
		lines = append(lines, fmt.Sprintf("Puesto: %s.", title))
	}

	mandatory := make([]string, 0)
	optional := make([]string, 0)
	for _, s := range data.Skills {
		name := strings.TrimSpace(s.Name)
		if name == "" {
			continue
		}
		if s.IsMandatory {
			mandatory = append(mandatory, name)
		} else {
			optional = append(optional, name)
		}
	}

	if len(mandatory) > 0 {
		lines = append(lines, fmt.Sprintf("Requisitos indispensables: %s.", strings.Join(mandatory, ", ")))
	} else if fallback := strings.TrimSpace(data.SkillsRequired); fallback != "" {
		lines = append(lines, fmt.Sprintf("Requisitos indispensables: %s.", fallback))
	}

	if len(optional) > 0 {
		lines = append(lines, fmt.Sprintf("Requisitos deseables: %s.", strings.Join(optional, ", ")))
	}

	descParts := make([]string, 0, 2)
	if desc := strings.TrimSpace(data.Description); desc != "" {
		descParts = append(descParts, desc)
	}
	if resp := strings.TrimSpace(data.Responsibilities); resp != "" {
		descParts = append(descParts, resp)
	}
	if len(descParts) > 0 {
		lines = append(lines, fmt.Sprintf("Descripción: %s", strings.Join(descParts, " ")))
	}

	return strings.Join(lines, "\n")
}

func ComputeContentHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
