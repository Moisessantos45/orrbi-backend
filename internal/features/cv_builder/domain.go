package cvbuilder

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	EngineTypst = "typst"
	EngineLatex = "latex"

	TemplateHarvard = "harvard"
	TemplateModern  = "modern"
)

type EngineStatus struct {
	Typst     bool     `json:"typst"`
	Latex     bool     `json:"latex"`
	Templates []string `json:"templates"`
}

type GenerateCVInput struct {
	Engine   string `json:"engine"`
	Template string `json:"template"`
}

type CompileCVInput struct {
	Engine   string `json:"engine"`
	Content  string `json:"content" binding:"required"`
	SaveAsCV bool   `json:"save_as_cv"`
}

type GeneratedCVResponse struct {
	FileID             uint64 `json:"file_id"`
	Slug               string `json:"slug"`
	CurriculumVitaeURL string `json:"curriculum_vitae_url"`
	Engine             string `json:"engine"`
	Template           string `json:"template,omitempty"`
	Size               int64  `json:"size"`
}

type CompilePreviewResult struct {
	PDFBytes []byte
	Saved    *GeneratedCVResponse
}

type CompileError struct {
	Message string
	Log     string
}

func (e *CompileError) Error() string {
	return e.Message
}

type CVAcademicData struct {
	CampusName     string  `json:"campus_name"`
	FacultyName    string  `json:"faculty_name"`
	CareerName     string  `json:"career_name"`
	Semester       *uint8  `json:"semester"`
	GraduationYear *uint16 `json:"graduation_year"`
}

type CVSkillData struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Level    uint8  `json:"level"`
}

type CVLanguageData struct {
	Name  string `json:"name"`
	Level string `json:"level"`
}

type CVTrajectoryData struct {
	Title       string     `json:"title"`
	CompanyName string     `json:"company_name"`
	Position    string     `json:"position"`
	Description string     `json:"description"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
}

type CandidateCVData struct {
	AuthID          uint64             `json:"auth_id"`
	Email           string             `json:"email"`
	CandidateType   string             `json:"candidate_type"`
	FirstName       string             `json:"first_name"`
	LastName        string             `json:"last_name"`
	Phone           string             `json:"phone"`
	CellPhone       string             `json:"cell_phone"`
	CityName        string             `json:"city_name"`
	StateName       string             `json:"state_name"`
	CountryName     string             `json:"country_name"`
	Description     string             `json:"description"`
	LinkedinURL     string             `json:"linkedin_url"`
	AcademicRaw     []byte             `json:"-"`
	Academic        *CVAcademicData    `json:"-" gorm:"-"`
	SkillsRaw       []byte             `json:"-"`
	Skills          []CVSkillData      `json:"-" gorm:"-"`
	LanguagesRaw    []byte             `json:"-"`
	Languages       []CVLanguageData   `json:"-" gorm:"-"`
	TrajectoriesRaw []byte             `json:"-"`
	Trajectories    []CVTrajectoryData `json:"-" gorm:"-"`
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetCandidateCVData(ctx context.Context, authID uint64) (*CandidateCVData, error)
	GetAuthEmailByID(ctx context.Context, authID uint64) (string, error)
	CreateFile(ctx context.Context, file *models.File) error
	UpdateCurriculumVitaeID(ctx context.Context, authID uint64, fileID uint64) error
}

type Service interface {
	GetEngineStatus() EngineStatus
	GenerateFromProfile(ctx context.Context, authID uint64, input GenerateCVInput) (*GeneratedCVResponse, error)
	CompileCustom(ctx context.Context, authID uint64, input CompileCVInput) (*CompilePreviewResult, error)
}

func IsEnvEnabled(key string, defaultVal bool) bool {
	raw := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if raw == "" {
		return defaultVal
	}
	return raw == "true" || raw == "1" || raw == "yes"
}

func EnvInt(key string, defaultVal int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return defaultVal
	}
	return v
}

func IsEngineEnabled(engine string) bool {
	switch engine {
	case EngineTypst:
		return IsEnvEnabled("ENABLE_TYPST", true)
	case EngineLatex:
		return IsEnvEnabled("ENABLE_LATEX", false)
	default:
		return false
	}
}

func ResolveEngine(raw string) (string, error) {
	engine := strings.ToLower(strings.TrimSpace(raw))
	if engine == "" {
		engine = EngineTypst
	}
	if engine != EngineTypst && engine != EngineLatex {
		return "", errorsx.BadRequest("Motor inválido; permitidos: typst, latex")
	}
	if !IsEngineEnabled(engine) {
		return "", errorsx.Forbidden("El motor " + engine + " está deshabilitado en este servidor")
	}
	return engine, nil
}

func ResolveTemplate(raw string) (string, error) {
	tpl := strings.ToLower(strings.TrimSpace(raw))
	if tpl == "" {
		tpl = TemplateHarvard
	}
	if tpl != TemplateHarvard && tpl != TemplateModern {
		return "", errorsx.BadRequest("Plantilla inválida; permitidas: harvard, modern")
	}
	return tpl, nil
}

func NewCVFile(authorID uint64, slug string, path string, size int64) (*models.File, error) {
	if authorID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	trimmedSlug := strings.TrimSpace(slug)
	trimmedPath := strings.TrimSpace(path)
	if trimmedSlug == "" || trimmedPath == "" || size <= 0 {
		return nil, errorsx.BadRequest("Datos de archivo PDF inválidos")
	}
	return &models.File{
		AuthorID: authorID,
		Slug:     trimmedSlug,
		Path:     trimmedPath,
		MimeType: "application/pdf",
		Size:     size,
		IsPublic: false,
	}, nil
}
