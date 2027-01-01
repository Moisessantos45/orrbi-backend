package match

import (
	"context"
	"fmt"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"strings"
	"time"

	"github.com/pgvector/pgvector-go"
)

const (
	ActionView    = "view"
	ActionSave    = "save"
	ActionDismiss = "dismiss"
	ActionApply   = "apply"

	StatusJobOfferPublished = "publicada"
	StatusUserEnabled       = "habilitado"

	weightApply   = 0.30
	weightSave    = 0.20
	weightView    = 0.05
	weightDismiss = -0.15

	DefaultSkillRecLimit      = 10
	MaxSkillRecLimit          = 30
	DefaultSkillRecSampleSize = 25
	MaxSkillRecSampleSize     = 50

	DefaultDigestMinOffers = 3
	DefaultDigestBatchSize = 100
	DefaultDigestTopOffers = 3
	DefaultDigestMinScore  = 0.55
)

type RecordInteractionInput struct {
	JobOfferID uint64 `json:"job_offer_id" binding:"required"`
	Action     string `json:"action" binding:"required"`
}

type FeedFilter struct {
	Latitude  *float64
	Longitude *float64
	RadiusKM  *float64
	Page      int
	PageSize  int
}

type FeedJobOfferItem struct {
	ID              uint64    `json:"id"`
	CompanyID       uint64    `json:"company_id"`
	CompanyName     string    `json:"company_name"`
	CompanyLogoSlug string    `json:"-"`
	CompanyLogoURL  string    `json:"company_logo_url,omitempty" gorm:"-"`
	ModalityID      uint64    `json:"modality_id"`
	ModalityName    string    `json:"modality_name"`
	JobTypeID       uint64    `json:"job_type_id"`
	JobTypeName     string    `json:"job_type_name"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	SalaryMin       *float64  `json:"salary_min,omitempty"`
	SalaryMax       *float64  `json:"salary_max,omitempty"`
	SalaryCurrency  string    `json:"salary_currency"`
	SalaryPeriod    string    `json:"salary_period"`
	ShowSalary      bool      `json:"show_salary"`
	Vacancies       uint      `json:"vacancies"`
	Latitude        *float64  `json:"latitude,omitempty"`
	Longitude       *float64  `json:"longitude,omitempty"`
	PublicationDate time.Time `json:"publication_date"`
	ExpirationDate  time.Time `json:"expiration_date"`
	IsSaved         bool      `json:"is_saved"`
	VectorScore     float64   `json:"vector_score"`
	SkillsScore     float64   `json:"skills_score"`
	LanguageScore   float64   `json:"language_score"`
	PreferenceScore float64   `json:"preference_score"`
	MatchScore      float64   `json:"match_score"`
}

type PaginatedFeed struct {
	Data     []FeedJobOfferItem `json:"data"`
	Paginate models.Pagination  `json:"paginate"`
}

type SavedJobOfferItem struct {
	ID              uint64    `json:"id"`
	CompanyID       uint64    `json:"company_id"`
	CompanyName     string    `json:"company_name"`
	CompanyLogoSlug string    `json:"-"`
	CompanyLogoURL  string    `json:"company_logo_url,omitempty" gorm:"-"`
	ModalityName    string    `json:"modality_name"`
	JobTypeName     string    `json:"job_type_name"`
	Title           string    `json:"title"`
	SalaryMin       *float64  `json:"salary_min,omitempty"`
	SalaryMax       *float64  `json:"salary_max,omitempty"`
	SalaryCurrency  string    `json:"salary_currency"`
	SalaryPeriod    string    `json:"salary_period"`
	ShowSalary        bool      `json:"show_salary"`
	ExpirationDate    time.Time `json:"expiration_date"`
	SavedAt           time.Time `json:"saved_at"`
	IsSaved           bool      `json:"is_saved"`
	HasApplied        bool      `json:"has_applied"`
	PostulationStatus string    `json:"postulation_status"`
}

type PaginatedSavedOffers struct {
	Data     []SavedJobOfferItem `json:"data"`
	Paginate models.Pagination   `json:"paginate"`
}

type OfferAudienceSnapshot struct {
	ID           uint64
	CompanyID    uint64
	ForStudents  bool
	ForGraduates bool
	ForExternals bool
}

type SuggestedCandidateSkill struct {
	SkillID   uint64 `json:"skill_id"`
	SkillName string `json:"skill_name"`
	Level     uint8  `json:"level"`
}

type SuggestedCandidateItem struct {
	AuthID                 uint64                    `json:"auth_id"`
	FirstName              string                    `json:"first_name"`
	LastName               string                    `json:"last_name"`
	CandidateType          string                    `json:"candidate_type"`
	Description            string                    `json:"description,omitempty"`
	LinkedinURL            string                    `json:"linkedin_url,omitempty"`
	AvatarSlug             string                    `json:"-"`
	AvatarURL              string                    `json:"avatar_url,omitempty" gorm:"-"`
	CurriculumVitaeSlug    string                    `json:"-" gorm:"column:cv_slug"`
	CurriculumVitaeURL     string                    `json:"curriculum_vitae_url,omitempty" gorm:"-"`
	CareerName             string                    `json:"career_name,omitempty"`
	FacultyName            string                    `json:"faculty_name,omitempty"`
	Semester               *uint8                    `json:"semester,omitempty"`
	GraduationYear         *uint16                   `json:"graduation_year,omitempty"`
	MatchedSkillsRaw       []byte                    `json:"-"`
	MatchedSkills          []SuggestedCandidateSkill `json:"matched_skills" gorm:"-"`
	VectorScore            float64                   `json:"vector_score"`
	SkillsScore            float64                   `json:"skills_score"`
	LanguageScore          float64                   `json:"language_score"`
	MatchScore             float64                   `json:"match_score"`
	MandatorySkillsMatched int                       `json:"mandatory_skills_matched"`
	MandatorySkillsTotal   int                       `json:"mandatory_skills_total"`
}

type PaginatedSuggestedCandidates struct {
	Data     []SuggestedCandidateItem `json:"data"`
	Paginate models.Pagination        `json:"paginate"`
}

type ExplainSkillItem struct {
	SkillID        uint64 `json:"skill_id"`
	SkillName      string `json:"skill_name"`
	Category       string `json:"category"`
	IsMandatory    bool   `json:"is_mandatory"`
	CandidateLevel *uint8 `json:"candidate_level,omitempty"`
	Matched        bool   `json:"matched"`
}

type ExplainLanguageItem struct {
	LanguageID         uint64 `json:"language_id"`
	LanguageName       string `json:"language_name"`
	RequiredLevel      string `json:"required_level"`
	RequiredLevelRank  uint8  `json:"required_level_rank"`
	CandidateLevel     string `json:"candidate_level,omitempty"`
	CandidateLevelRank uint8  `json:"candidate_level_rank"`
	MeetsRequirement   bool   `json:"meets_requirement"`
}

type ExplainSkillsSummary struct {
	MatchedMandatory       []ExplainSkillItem `json:"matched_mandatory"`
	MissingMandatory       []ExplainSkillItem `json:"missing_mandatory"`
	MatchedNiceToHave      []ExplainSkillItem `json:"matched_nice_to_have"`
	MissingNiceToHave      []ExplainSkillItem `json:"missing_nice_to_have"`
	MandatoryMatchedCount  int                `json:"mandatory_matched_count"`
	MandatoryTotalCount    int                `json:"mandatory_total_count"`
	NiceToHaveMatchedCount int                `json:"nice_to_have_matched_count"`
	NiceToHaveTotalCount   int                `json:"nice_to_have_total_count"`
}

type ExplainPreferencesSummary struct {
	ModalityMatch  *bool    `json:"modality_match"`
	JobTypeMatch   *bool    `json:"job_type_match"`
	SalaryMatch    *bool    `json:"salary_match"`
	ExpectedSalary *float64 `json:"expected_salary,omitempty"`
	OfferSalaryMin *float64 `json:"offer_salary_min,omitempty"`
	OfferSalaryMax *float64 `json:"offer_salary_max,omitempty"`
}

type MatchExplanationRaw struct {
	JobOfferID          uint64
	JobOfferTitle       string
	CompanyName         string
	ForStudents         bool
	ForGraduates        bool
	ForExternals        bool
	OfferModalityID     uint64
	OfferJobTypeID      uint64
	OfferSalaryMin      *float64
	OfferSalaryMax      *float64
	ShowSalary          bool
	PreferredModalityID *uint64
	PreferredJobTypeID  *uint64
	ExpectedSalary      *float64
	VectorScore         float64
	SkillsScore         float64
	LanguageScore       float64
	PreferenceScore     float64
	MatchScore          float64
	SkillsRaw           []byte
	LanguagesRaw        []byte
}

type MatchExplanationResponse struct {
	JobOfferID       uint64                    `json:"job_offer_id"`
	JobOfferTitle    string                    `json:"job_offer_title"`
	CompanyName      string                    `json:"company_name"`
	AudienceEligible bool                      `json:"audience_eligible"`
	VectorScore      float64                   `json:"vector_score"`
	SkillsScore      float64                   `json:"skills_score"`
	LanguageScore    float64                   `json:"language_score"`
	PreferenceScore  float64                   `json:"preference_score"`
	MatchScore       float64                   `json:"match_score"`
	Skills           ExplainSkillsSummary      `json:"skills"`
	Languages        []ExplainLanguageItem     `json:"languages"`
	Preferences      ExplainPreferencesSummary `json:"preferences"`
	Highlights       []string                  `json:"highlights"`
	Gaps             []string                  `json:"gaps"`
}

type SkillRecommendationItem struct {
	SkillID             uint64  `json:"skill_id"`
	SkillName           string  `json:"skill_name"`
	Category            string  `json:"category"`
	OffersUnlocked      int64   `json:"offers_unlocked"`
	MandatoryInOffers   int64   `json:"mandatory_in_offers"`
	NiceToHaveInOffers  int64   `json:"nice_to_have_in_offers"`
	ImpactScore         float64 `json:"impact_score"`
}

type SkillRecommendationsResponse struct {
	AnalyzedOffers  int                       `json:"analyzed_offers"`
	Recommendations []SkillRecommendationItem `json:"recommendations"`
}

type DigestOfferItem struct {
	JobOfferID     uint64   `json:"job_offer_id"`
	Title          string   `json:"title"`
	CompanyName    string   `json:"company_name"`
	ModalityName   string   `json:"modality_name"`
	JobTypeName    string   `json:"job_type_name"`
	SalaryMin      *float64 `json:"salary_min,omitempty"`
	SalaryMax      *float64 `json:"salary_max,omitempty"`
	SalaryCurrency string   `json:"salary_currency"`
	ShowSalary     bool     `json:"show_salary"`
	MatchScore     float64  `json:"match_score"`
}

type CandidateDigestPayload struct {
	AuthID        uint64            `json:"auth_id" gorm:"column:auth_id"`
	Email         string            `json:"email" gorm:"column:email"`
	CandidateName string            `json:"candidate_name" gorm:"column:candidate_name"`
	OffersRaw     []byte            `json:"-" gorm:"column:offers_raw"`
	Offers        []DigestOfferItem `json:"offers" gorm:"-"`
}

type CandidateVectorPair struct {
	InterestVector *pgvector.Vector `gorm:"column:interest_vector"`
	BaseVector     *pgvector.Vector `gorm:"column:base_vector"`
}

type JobOfferEmbeddingRow struct {
	Embedding *pgvector.Vector `gorm:"column:embedding"`
}

type Repository interface {
	GetCandidateTypeByAuthID(ctx context.Context, authID uint64) (string, error)
	JobOfferExists(ctx context.Context, jobOfferID uint64) (bool, error)
	UpsertInteraction(ctx context.Context, interaction *models.JobInteraction) (bool, error)
	GetCandidateInterestVector(ctx context.Context, authID uint64) (*pgvector.Vector, error)
	GetJobOfferEmbedding(ctx context.Context, jobOfferID uint64) (*pgvector.Vector, error)
	UpsertCandidateInterestVector(ctx context.Context, authID uint64, vec pgvector.Vector) error
	GetFeed(ctx context.Context, authID uint64, candidateType string, filter FeedFilter, offset int, limit int) ([]FeedJobOfferItem, int64, error)
	ListSavedOffers(ctx context.Context, authID uint64, offset int, limit int) ([]SavedJobOfferItem, int64, error)
	GetCompanyIDByMemberAuthID(ctx context.Context, authID uint64) (uint64, error)
	GetOfferAudienceByID(ctx context.Context, jobOfferID uint64) (*OfferAudienceSnapshot, error)
	GetSuggestedCandidates(ctx context.Context, offer OfferAudienceSnapshot, offset int, limit int) ([]SuggestedCandidateItem, int64, error)
	GetMatchExplanationRaw(ctx context.Context, authID uint64, jobOfferID uint64) (*MatchExplanationRaw, error)
	GetSkillRecommendations(ctx context.Context, authID uint64, candidateType string, sampleSize int, limit int) ([]SkillRecommendationItem, int, error)
	CountPublishedActiveOffers(ctx context.Context) (int64, error)
	GetDigestCandidatesBatch(ctx context.Context, lastAuthID uint64, batchSize int, topN int, minScore float64) ([]CandidateDigestPayload, uint64, int, error)
	RecordSentRecommendations(ctx context.Context, logs []models.JobRecommendationLog) error
}

type Service interface {
	RecordInteraction(ctx context.Context, authID uint64, input RecordInteractionInput) error
	GetFeed(ctx context.Context, authID uint64, filter FeedFilter) (*PaginatedFeed, error)
	GetSavedOffers(ctx context.Context, authID uint64, page int, pageSize int) (*PaginatedSavedOffers, error)
	GetSuggestedCandidates(ctx context.Context, recruiterAuthID uint64, jobOfferID uint64, page int, pageSize int) (*PaginatedSuggestedCandidates, error)
	ExplainMatch(ctx context.Context, authID uint64, jobOfferID uint64) (*MatchExplanationResponse, error)
	GetSkillRecommendations(ctx context.Context, authID uint64, sampleSize int, limit int) (*SkillRecommendationsResponse, error)
	DispatchMatchDigest(ctx context.Context, enqueueFn func(payload CandidateDigestPayload) error) error
	SendMatchDigestEmail(ctx context.Context, payload CandidateDigestPayload, frontendURL string) error
}

func NewJobRecommendationLogs(authID uint64, offerIDs []uint64) ([]models.JobRecommendationLog, error) {
	if authID == 0 || len(offerIDs) == 0 {
		return nil, errorsx.BadRequest("Datos de registro de recomendaciones inválidos")
	}
	logs := make([]models.JobRecommendationLog, 0, len(offerIDs))
	seen := make(map[uint64]struct{}, len(offerIDs))
	for _, offerID := range offerIDs {
		if offerID == 0 {
			continue
		}
		if _, exists := seen[offerID]; exists {
			continue
		}
		seen[offerID] = struct{}{}
		logs = append(logs, models.JobRecommendationLog{
			AuthID:     authID,
			JobOfferID: offerID,
		})
	}
	if len(logs) == 0 {
		return nil, errorsx.BadRequest("No hay vacantes válidas para registrar")
	}
	return logs, nil
}

func NormalizeAction(raw string) (string, error) {
	action := strings.ToLower(strings.TrimSpace(raw))
	switch action {
	case ActionView, ActionSave, ActionDismiss, ActionApply:
		return action, nil
	default:
		return "", errorsx.BadRequest("Acción inválida; permitidas: view, save, dismiss, apply")
	}
}

func ActionWeight(action string) float32 {
	switch action {
	case ActionApply:
		return weightApply
	case ActionSave:
		return weightSave
	case ActionView:
		return weightView
	case ActionDismiss:
		return weightDismiss
	default:
		return 0
	}
}

func NewJobInteraction(authID uint64, input RecordInteractionInput) (*models.JobInteraction, error) {
	if authID == 0 || input.JobOfferID == 0 {
		return nil, errorsx.BadRequest("Parámetros de interacción inválidos")
	}
	action, err := NormalizeAction(input.Action)
	if err != nil {
		return nil, err
	}
	return &models.JobInteraction{
		AuthID:     authID,
		JobOfferID: input.JobOfferID,
		Action:     action,
	}, nil
}

func normalizeL2(v []float32) ([]float32, bool) {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	norm := math.Sqrt(sum)
	if norm == 0 || math.IsNaN(norm) || math.IsInf(norm, 0) {
		return nil, false
	}
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(float64(x) / norm)
	}
	return out, true
}

func ComputeUpdatedInterestVector(current []float32, offer []float32, action string) ([]float32, bool) {
	weight := ActionWeight(action)
	if weight == 0 || len(offer) == 0 {
		return nil, false
	}

	if len(current) == 0 {
		if weight <= 0 {
			return nil, false
		}
		return normalizeL2(offer)
	}

	if len(current) != len(offer) {
		return nil, false
	}

	updated := make([]float32, len(current))
	for i := range current {
		updated[i] = current[i] + weight*offer[i]
	}

	return normalizeL2(updated)
}

func ClampInt(raw int, defaultVal int, maxVal int) int {
	if raw <= 0 {
		return defaultVal
	}
	if raw > maxVal {
		return maxVal
	}
	return raw
}

func IsAudienceEligible(candidateType string, forStudents bool, forGraduates bool, forExternals bool) bool {
	switch strings.ToLower(strings.TrimSpace(candidateType)) {
	case "student":
		return forStudents
	case "graduate":
		return forGraduates
	case "external":
		return forExternals
	default:
		return false
	}
}

func BuildMatchExplanation(raw *MatchExplanationRaw, candidateType string, skills []ExplainSkillItem, languages []ExplainLanguageItem) *MatchExplanationResponse {
	summary := ExplainSkillsSummary{
		MatchedMandatory:  make([]ExplainSkillItem, 0),
		MissingMandatory:  make([]ExplainSkillItem, 0),
		MatchedNiceToHave: make([]ExplainSkillItem, 0),
		MissingNiceToHave: make([]ExplainSkillItem, 0),
	}

	for _, s := range skills {
		if s.IsMandatory {
			summary.MandatoryTotalCount++
			if s.Matched {
				summary.MandatoryMatchedCount++
				summary.MatchedMandatory = append(summary.MatchedMandatory, s)
			} else {
				summary.MissingMandatory = append(summary.MissingMandatory, s)
			}
		} else {
			summary.NiceToHaveTotalCount++
			if s.Matched {
				summary.NiceToHaveMatchedCount++
				summary.MatchedNiceToHave = append(summary.MatchedNiceToHave, s)
			} else {
				summary.MissingNiceToHave = append(summary.MissingNiceToHave, s)
			}
		}
	}

	prefs := ExplainPreferencesSummary{
		ExpectedSalary: raw.ExpectedSalary,
	}
	if raw.ShowSalary {
		prefs.OfferSalaryMin = raw.OfferSalaryMin
		prefs.OfferSalaryMax = raw.OfferSalaryMax
	}

	if raw.PreferredModalityID != nil {
		m := *raw.PreferredModalityID == raw.OfferModalityID
		prefs.ModalityMatch = &m
	}
	if raw.PreferredJobTypeID != nil {
		jt := *raw.PreferredJobTypeID == raw.OfferJobTypeID
		prefs.JobTypeMatch = &jt
	}
	if raw.ExpectedSalary != nil {
		offerSalary := raw.OfferSalaryMax
		if offerSalary == nil {
			offerSalary = raw.OfferSalaryMin
		}
		if offerSalary != nil {
			sm := *offerSalary >= *raw.ExpectedSalary
			prefs.SalaryMatch = &sm
		}
	}

	eligible := IsAudienceEligible(candidateType, raw.ForStudents, raw.ForGraduates, raw.ForExternals)
	highlights := make([]string, 0)
	gaps := make([]string, 0)

	if !eligible {
		gaps = append(gaps, "Esta vacante está dirigida a otro tipo de candidato")
	}

	if summary.MandatoryTotalCount > 0 {
		if summary.MandatoryMatchedCount == summary.MandatoryTotalCount {
			highlights = append(highlights, fmt.Sprintf("Cumples las %d habilidades indispensables", summary.MandatoryTotalCount))
		} else if summary.MandatoryMatchedCount > 0 {
			highlights = append(highlights, fmt.Sprintf("Cumples %d de %d habilidades indispensables", summary.MandatoryMatchedCount, summary.MandatoryTotalCount))
		}
		for _, m := range summary.MissingMandatory {
			gaps = append(gaps, fmt.Sprintf("Te falta %s (indispensable)", m.SkillName))
		}
	}

	if summary.NiceToHaveMatchedCount > 0 {
		highlights = append(highlights, fmt.Sprintf("Cumples %d de %d habilidades deseables", summary.NiceToHaveMatchedCount, summary.NiceToHaveTotalCount))
	}

	for _, l := range languages {
		if l.MeetsRequirement {
			highlights = append(highlights, fmt.Sprintf("Cumples el nivel requerido de %s (%s)", l.LanguageName, l.RequiredLevel))
		} else if l.CandidateLevel != "" {
			gaps = append(gaps, fmt.Sprintf("Requiere %s %s (tienes %s)", l.LanguageName, l.RequiredLevel, l.CandidateLevel))
		} else {
			gaps = append(gaps, fmt.Sprintf("Requiere %s %s (no registrado en tu perfil)", l.LanguageName, l.RequiredLevel))
		}
	}

	if prefs.ModalityMatch != nil {
		if *prefs.ModalityMatch {
			highlights = append(highlights, "Coincide con tu modalidad preferida")
		} else {
			gaps = append(gaps, "La modalidad no coincide con tu preferencia")
		}
	}
	if prefs.JobTypeMatch != nil {
		if *prefs.JobTypeMatch {
			highlights = append(highlights, "Coincide con tu tipo de empleo preferido")
		} else {
			gaps = append(gaps, "El tipo de empleo no coincide con tu preferencia")
		}
	}
	if prefs.SalaryMatch != nil {
		if *prefs.SalaryMatch {
			highlights = append(highlights, "El salario ofrecido cumple tu expectativa")
		} else {
			gaps = append(gaps, "El salario ofrecido está por debajo de tu expectativa")
		}
	}

	if languages == nil {
		languages = []ExplainLanguageItem{}
	}

	return &MatchExplanationResponse{
		JobOfferID:       raw.JobOfferID,
		JobOfferTitle:    raw.JobOfferTitle,
		CompanyName:      raw.CompanyName,
		AudienceEligible: eligible,
		VectorScore:      raw.VectorScore,
		SkillsScore:      raw.SkillsScore,
		LanguageScore:    raw.LanguageScore,
		PreferenceScore:  raw.PreferenceScore,
		MatchScore:       raw.MatchScore,
		Skills:           summary,
		Languages:        languages,
		Preferences:      prefs,
		Highlights:       highlights,
		Gaps:             gaps,
	}
}
