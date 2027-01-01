package joboffer

import (
	"context"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	StatusJobOfferPending   = "pendiente"
	StatusJobOfferInReview  = "en_revision"
	StatusJobOfferPublished = "publicada"
	StatusJobOfferRejected  = "rechazada"
	StatusJobOfferClosed    = "cerrada"

	StatusCompanyApproved = "aprobada"

	ModalityRemote = "remoto"

	RoleAdmin       = "admin"
	RoleManager     = "manager"
	RoleCoordinator = "coordinator"

	DefaultSimilarThreshold = 0.92
	DefaultSimilarLimit     = 5

	DefaultAutoRejectMinScore   = 40.0
	ViabilityStatusApprovable   = "aprobable"
	ViabilityStatusNeedsWork    = "requiere_mejoras"
	ViabilityStatusRejectable   = "rechazable"
	MinBenchmarkOffersPerGroup  = 5
	MinReviewsPerBenchmarkOffer = 3
)

var timeHHMMRegex = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

type EmbeddingEnqueuer interface {
	EnqueueJobOfferEmbedding(ctx context.Context, jobOfferID uint64) error
}

type OfferSkillInput struct {
	SkillID     uint64 `json:"skill_id" binding:"required"`
	IsMandatory *bool  `json:"is_mandatory,omitempty"`
}

type OfferLanguageInput struct {
	LanguageID uint64 `json:"language_id" binding:"required"`
	MinLevel   string `json:"min_level" binding:"required"`
}

type CreateJobOfferInput struct {
	JobModalityID    uint64               `json:"job_modality_id" binding:"required"`
	JobTypeID        uint64               `json:"job_type_id" binding:"required"`
	Title            string               `json:"title" binding:"required,min=3,max=150"`
	Description      string               `json:"description" binding:"required,min=10"`
	SalaryMin        *float64             `json:"salary_min,omitempty"`
	SalaryMax        *float64             `json:"salary_max,omitempty"`
	SalaryCurrency   string               `json:"salary_currency" binding:"omitempty,max=10"`
	SalaryPeriod     string               `json:"salary_period" binding:"omitempty,max=20"`
	ShowSalary       *bool                `json:"show_salary,omitempty"`
	StartTime        *string              `json:"start_time,omitempty"`
	EndTime          *string              `json:"end_time,omitempty"`
	Vacancies        uint                 `json:"vacancies"`
	ForStudents      bool                 `json:"for_students"`
	ForGraduates     bool                 `json:"for_graduates"`
	ForExternals     bool                 `json:"for_externals"`
	Latitude         *float64             `json:"latitude,omitempty"`
	Longitude        *float64             `json:"longitude,omitempty"`
	Responsibilities string               `json:"responsibilities"`
	SkillsRequired   string               `json:"skills_required"`
	Benefits         string               `json:"benefits"`
	PublicationDate  string               `json:"publication_date" binding:"required"`
	ExpirationDate   string               `json:"expiration_date" binding:"required"`
	Skills           []OfferSkillInput    `json:"skills,omitempty"`
	Languages        []OfferLanguageInput `json:"languages,omitempty"`
}

type UpdateJobOfferInput struct {
	JobModalityID    *uint64  `json:"job_modality_id,omitempty"`
	JobTypeID        *uint64  `json:"job_type_id,omitempty"`
	Title            *string  `json:"title,omitempty" binding:"omitempty,min=3,max=150"`
	Description      *string  `json:"description,omitempty" binding:"omitempty,min=10"`
	SalaryMin        *float64 `json:"salary_min,omitempty"`
	SalaryMax        *float64 `json:"salary_max,omitempty"`
	SalaryCurrency   *string  `json:"salary_currency,omitempty" binding:"omitempty,max=10"`
	SalaryPeriod     *string  `json:"salary_period,omitempty" binding:"omitempty,max=20"`
	ShowSalary       *bool    `json:"show_salary,omitempty"`
	StartTime        *string  `json:"start_time,omitempty"`
	EndTime          *string  `json:"end_time,omitempty"`
	Vacancies        *uint    `json:"vacancies,omitempty"`
	ForStudents      *bool    `json:"for_students,omitempty"`
	ForGraduates     *bool    `json:"for_graduates,omitempty"`
	ForExternals     *bool    `json:"for_externals,omitempty"`
	Latitude         *float64 `json:"latitude,omitempty"`
	Longitude        *float64 `json:"longitude,omitempty"`
	Responsibilities *string  `json:"responsibilities,omitempty"`
	SkillsRequired   *string  `json:"skills_required,omitempty"`
	Benefits         *string  `json:"benefits,omitempty"`
	PublicationDate  *string  `json:"publication_date,omitempty"`
	ExpirationDate   *string  `json:"expiration_date,omitempty"`
}

type ReviewJobOfferInput struct {
	StatusName string `json:"status_name" binding:"required"`
	Comment    string `json:"comment"`
}

type ResubmitJobOfferInput struct {
	Comment string `json:"comment"`
}

type CloseJobOfferInput struct {
	Comment string `json:"comment"`
}

type PublicFilter struct {
	ViewerAuthID uint64
	Audience     string
	ModalityID   uint64
	TypeID       uint64
	MinSalary    *float64
	Search       string
	Latitude     *float64
	Longitude    *float64
	RadiusKM     *float64
	Page         int
	PageSize     int
}

type NamedItem struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type CompanySummary struct {
	ID             uint64 `json:"id"`
	CommercialName string `json:"commercial_name"`
	LogoSlug       string `json:"logo_slug,omitempty"`
	LogoURL        string `json:"logo_url,omitempty"`
}

type JobOfferDetailResponse struct {
	ID               uint64          `json:"id"`
	AuthID           uint64          `json:"auth_id"`
	CompanyID        uint64          `json:"company_id"`
	CompanyRaw       []byte          `json:"-"`
	Company          *CompanySummary `json:"company,omitempty" gorm:"-"`
	StatusRaw        []byte          `json:"-"`
	Status           *NamedItem      `json:"status,omitempty" gorm:"-"`
	ModalityRaw      []byte          `json:"-"`
	Modality         *NamedItem      `json:"modality,omitempty" gorm:"-"`
	JobTypeRaw       []byte          `json:"-"`
	JobType          *NamedItem      `json:"job_type,omitempty" gorm:"-"`
	ReviewedAt       *time.Time      `json:"reviewed_at,omitempty"`
	ReviewNotes      string          `json:"review_notes,omitempty"`
	Title            string          `json:"title"`
	Description      string          `json:"description"`
	SalaryMin        *float64        `json:"salary_min,omitempty"`
	SalaryMax        *float64        `json:"salary_max,omitempty"`
	SalaryCurrency   string          `json:"salary_currency"`
	SalaryPeriod     string          `json:"salary_period"`
	ShowSalary       bool            `json:"show_salary"`
	StartTime        *string         `json:"start_time,omitempty"`
	EndTime          *string         `json:"end_time,omitempty"`
	Vacancies        uint            `json:"vacancies"`
	ForStudents      bool            `json:"for_students"`
	ForGraduates     bool            `json:"for_graduates"`
	ForExternals     bool            `json:"for_externals"`
	Latitude         *float64        `json:"latitude,omitempty"`
	Longitude        *float64        `json:"longitude,omitempty"`
	Responsibilities string          `json:"responsibilities,omitempty"`
	SkillsRequired   string          `json:"skills_required,omitempty"`
	Benefits         string          `json:"benefits,omitempty"`
	PublicationDate   time.Time `json:"publication_date"`
	ExpirationDate    time.Time `json:"expiration_date"`
	IsSaved           bool      `json:"is_saved"`
	HasApplied        bool      `json:"has_applied"`
	PostulationStatus string    `json:"postulation_status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type JobOfferListItem struct {
	ID              uint64    `json:"id"`
	CompanyID       uint64    `json:"company_id"`
	CompanyName     string    `json:"company_name"`
	CompanyLogoSlug string    `json:"-"`
	CompanyLogoURL  string    `json:"company_logo_url,omitempty" gorm:"-"`
	StatusID        uint64    `json:"status_id"`
	StatusName      string    `json:"status_name"`
	ModalityID      uint64    `json:"modality_id"`
	ModalityName    string    `json:"modality_name"`
	JobTypeID       uint64    `json:"job_type_id"`
	JobTypeName     string    `json:"job_type_name"`
	Title           string    `json:"title"`
	SalaryMin       *float64  `json:"salary_min,omitempty"`
	SalaryMax       *float64  `json:"salary_max,omitempty"`
	SalaryCurrency  string    `json:"salary_currency"`
	SalaryPeriod    string    `json:"salary_period"`
	ShowSalary      bool      `json:"show_salary"`
	Vacancies       uint      `json:"vacancies"`
	ForStudents     bool      `json:"for_students"`
	ForGraduates    bool      `json:"for_graduates"`
	ForExternals    bool      `json:"for_externals"`
	Latitude        *float64  `json:"latitude,omitempty"`
	Longitude       *float64  `json:"longitude,omitempty"`
	PublicationDate   time.Time `json:"publication_date"`
	ExpirationDate    time.Time `json:"expiration_date"`
	IsSaved           bool      `json:"is_saved"`
	HasApplied        bool      `json:"has_applied"`
	PostulationStatus string    `json:"postulation_status"`
	CreatedAt         time.Time `json:"created_at"`
}

type PaginatedJobOffers struct {
	Data     []JobOfferListItem `json:"data"`
	Paginate models.Pagination  `json:"paginate"`
}

type JobOfferSkillDetail struct {
	ID          uint64 `json:"id"`
	SkillID     uint64 `json:"skill_id"`
	SkillName   string `json:"skill_name"`
	Category    string `json:"category"`
	IsMandatory bool   `json:"is_mandatory"`
}

type JobOfferLanguageDetail struct {
	ID           uint64 `json:"id"`
	LanguageID   uint64 `json:"language_id"`
	LanguageName string `json:"language_name"`
	MinLevel     string `json:"min_level"`
	MinLevelRank uint8  `json:"min_level_rank"`
}

type ApprovalLogItem struct {
	ID              uint64    `json:"id"`
	JobOfferID      uint64    `json:"job_offer_id"`
	FromStatusName  string    `json:"from_status_name,omitempty"`
	ToStatusName    string    `json:"to_status_name"`
	ReviewedByEmail string    `json:"reviewed_by_email"`
	ReviewedByName  string    `json:"reviewed_by_name,omitempty"`
	Comment         string    `json:"comment,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type PaginatedApprovalLogs struct {
	Data     []ApprovalLogItem `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type SuggestSkillsInput struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	SkillsRequired string `json:"skills_required"`
}

type ActiveSkillItem struct {
	ID       uint64
	Name     string
	Category string
}

type SuggestedSkillItem struct {
	SkillID     uint64 `json:"skill_id"`
	SkillName   string `json:"skill_name"`
	Category    string `json:"category"`
	IsMandatory bool   `json:"is_mandatory"`
	MatchedIn   string `json:"matched_in"`
}

type SimilarJobOfferItem struct {
	ID              uint64    `json:"id"`
	Title           string    `json:"title"`
	StatusName      string    `json:"status_name"`
	Similarity      float64   `json:"similarity"`
	PublicationDate time.Time `json:"publication_date"`
	ExpirationDate  time.Time `json:"expiration_date"`
	CreatedAt       time.Time `json:"created_at"`
}

type EvaluateJobOfferInput struct {
	JobModalityID    uint64            `json:"job_modality_id"`
	Title            string            `json:"title"`
	Description      string            `json:"description"`
	SalaryMin        *float64          `json:"salary_min,omitempty"`
	SalaryMax        *float64          `json:"salary_max,omitempty"`
	ShowSalary       *bool             `json:"show_salary,omitempty"`
	StartTime        *string           `json:"start_time,omitempty"`
	EndTime          *string           `json:"end_time,omitempty"`
	Responsibilities string            `json:"responsibilities"`
	SkillsRequired   string            `json:"skills_required"`
	Benefits         string            `json:"benefits"`
	Skills           []OfferSkillInput `json:"skills,omitempty"`
}

type ViabilityCheckItem struct {
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Passed    bool    `json:"passed"`
	Points    float64 `json:"points"`
	MaxPoints float64 `json:"max_points"`
}

type VectorBenchmarkResult struct {
	BenchmarkActive   bool     `json:"benchmark_active" gorm:"-"`
	GoodSampleCount   int64    `json:"good_sample_count" gorm:"column:good_count"`
	BadSampleCount    int64    `json:"bad_sample_count" gorm:"column:bad_count"`
	SimilarityToBest  *float64 `json:"similarity_to_best,omitempty" gorm:"column:sim_good"`
	SimilarityToWorst *float64 `json:"similarity_to_worst,omitempty" gorm:"column:sim_bad"`
	VectorScore       *float64 `json:"vector_score,omitempty" gorm:"-"`
}

type JobOfferViabilityResponse struct {
	ObjectiveScore      float64                `json:"objective_score"`
	FinalScore          float64                `json:"final_score"`
	Status              string                 `json:"status"`
	AutoRejectThreshold float64                `json:"auto_reject_threshold"`
	WouldAutoReject     bool                   `json:"would_auto_reject"`
	Checks              []ViabilityCheckItem   `json:"checks"`
	Feedback            []string               `json:"feedback"`
	VectorBenchmark     *VectorBenchmarkResult `json:"vector_benchmark,omitempty"`
}

type CompanyMembership struct {
	CompanyID         uint64 `gorm:"column:company_id"`
	CompanyStatusName string `gorm:"column:status_name"`
}

type OfferStateSnapshot struct {
	ID            uint64   `gorm:"column:id"`
	CompanyID     uint64   `gorm:"column:company_id"`
	StatusID      uint64   `gorm:"column:status_job_offer_id"`
	StatusName    string   `gorm:"column:status_name"`
	JobModalityID uint64   `gorm:"column:job_modality_id"`
	ForStudents   bool     `gorm:"column:for_students"`
	ForGraduates  bool     `gorm:"column:for_graduates"`
	ForExternals  bool     `gorm:"column:for_externals"`
	Latitude      *float64 `gorm:"column:latitude"`
	Longitude     *float64 `gorm:"column:longitude"`
}

type OfferNotificationContact struct {
	Email string `gorm:"column:email"`
	Title string `gorm:"column:title"`
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAuthRoleByID(ctx context.Context, authID uint64) (string, error)
	GetCompanyMembershipByAuthID(ctx context.Context, authID uint64) (*CompanyMembership, error)
	GetStatusIDByName(ctx context.Context, name string) (uint64, error)
	GetModalityNameByID(ctx context.Context, modalityID uint64) (string, error)
	GetOfferStateByID(ctx context.Context, offerID uint64) (*OfferStateSnapshot, error)
	GetOfferNotificationContact(ctx context.Context, offerID uint64) (string, string, error)
	GetByID(ctx context.Context, offerID uint64, viewerAuthID uint64) (*JobOfferDetailResponse, error)
	ListPublic(ctx context.Context, filter PublicFilter, offset int, limit int) ([]JobOfferListItem, int64, error)
	ListByCompanyID(ctx context.Context, companyID uint64, statusID uint64, search string, offset int, limit int) ([]JobOfferListItem, int64, error)
	ListForStaff(ctx context.Context, statusID uint64, companyID uint64, search string, offset int, limit int) ([]JobOfferListItem, int64, error)
	Create(ctx context.Context, offer *models.JobOffer) error
	Update(ctx context.Context, offerID uint64, data map[string]any) error
	UpdateReview(ctx context.Context, offerID uint64, statusID uint64, reviewedByID uint64, notes string) error
	CreateApprovalLog(ctx context.Context, entry *models.JobOfferApprovalLog) error
	ListApprovalLogs(ctx context.Context, offerID uint64, offset int, limit int) ([]ApprovalLogItem, int64, error)
	GetSkillsByOfferID(ctx context.Context, offerID uint64) ([]JobOfferSkillDetail, error)
	AddSkill(ctx context.Context, skill *models.JobOfferSkill) error
	DeleteSkill(ctx context.Context, offerID uint64, skillID uint64) error
	GetLanguagesByOfferID(ctx context.Context, offerID uint64) ([]JobOfferLanguageDetail, error)
	AddLanguage(ctx context.Context, lang *models.JobOfferLanguage) error
	DeleteLanguage(ctx context.Context, offerID uint64, languageID uint64) error
	ListActiveSkills(ctx context.Context) ([]ActiveSkillItem, error)
	FindSimilarOffersByCompany(ctx context.Context, offerID uint64, companyID uint64, threshold float64, limit int) ([]SimilarJobOfferItem, error)
	EvaluateOfferVectorBenchmark(ctx context.Context, offerID uint64) (VectorBenchmarkResult, error)
}

type Service interface {
	Create(ctx context.Context, authID uint64, input CreateJobOfferInput) (*JobOfferDetailResponse, error)
	Update(ctx context.Context, authID uint64, offerID uint64, input UpdateJobOfferInput) error
	Resubmit(ctx context.Context, authID uint64, offerID uint64, input ResubmitJobOfferInput) error
	Close(ctx context.Context, authID uint64, offerID uint64, input CloseJobOfferInput) error
	GetByID(ctx context.Context, offerID uint64, viewerAuthID uint64) (*JobOfferDetailResponse, error)
	ListPublic(ctx context.Context, filter PublicFilter) (*PaginatedJobOffers, error)
	ListMine(ctx context.Context, authID uint64, statusID uint64, search string, page int, pageSize int) (*PaginatedJobOffers, error)
	ListForStaff(ctx context.Context, actorAuthID uint64, statusID uint64, companyID uint64, search string, page int, pageSize int) (*PaginatedJobOffers, error)
	Review(ctx context.Context, actorAuthID uint64, offerID uint64, input ReviewJobOfferInput) error
	ListApprovalLogsForStaff(ctx context.Context, actorAuthID uint64, offerID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error)
	ListApprovalLogsForCompany(ctx context.Context, authID uint64, offerID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error)
	GetSkills(ctx context.Context, offerID uint64, viewerAuthID uint64) ([]JobOfferSkillDetail, error)
	AddSkill(ctx context.Context, authID uint64, offerID uint64, input OfferSkillInput) error
	RemoveSkill(ctx context.Context, authID uint64, offerID uint64, skillID uint64) error
	GetLanguages(ctx context.Context, offerID uint64, viewerAuthID uint64) ([]JobOfferLanguageDetail, error)
	AddLanguage(ctx context.Context, authID uint64, offerID uint64, input OfferLanguageInput) error
	RemoveLanguage(ctx context.Context, authID uint64, offerID uint64, languageID uint64) error
	SuggestSkills(ctx context.Context, input SuggestSkillsInput) ([]SuggestedSkillItem, error)
	GetSimilarForStaff(ctx context.Context, actorAuthID uint64, offerID uint64, threshold float64) ([]SimilarJobOfferItem, error)
	EvaluateDraft(ctx context.Context, input EvaluateJobOfferInput) (*JobOfferViabilityResponse, error)
	GetViabilityForStaff(ctx context.Context, actorAuthID uint64, offerID uint64) (*JobOfferViabilityResponse, error)
}

func IsStaffRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleAdmin, RoleManager, RoleCoordinator:
		return true
	default:
		return false
	}
}

func IsReviewableStatus(statusName string) bool {
	switch strings.ToLower(strings.TrimSpace(statusName)) {
	case StatusJobOfferInReview, StatusJobOfferPublished, StatusJobOfferRejected, StatusJobOfferClosed:
		return true
	default:
		return false
	}
}

func RequiresReviewComment(statusName string) bool {
	switch strings.ToLower(strings.TrimSpace(statusName)) {
	case StatusJobOfferRejected, StatusJobOfferClosed:
		return true
	default:
		return false
	}
}

func RequiresCoordinates(modalityName string) bool {
	return strings.ToLower(strings.TrimSpace(modalityName)) != ModalityRemote
}

func ValidateCoordinates(modalityName string, lat *float64, lng *float64) error {
	if (lat == nil) != (lng == nil) {
		return errorsx.BadRequest("Debes proporcionar latitud y longitud juntas")
	}
	if RequiresCoordinates(modalityName) && (lat == nil || lng == nil) {
		return errorsx.BadRequest("La latitud y longitud son obligatorias para modalidades presenciales o híbridas")
	}
	if lat != nil && (*lat < -90 || *lat > 90) {
		return errorsx.BadRequest("La latitud debe estar entre -90 y 90")
	}
	if lng != nil && (*lng < -180 || *lng > 180) {
		return errorsx.BadRequest("La longitud debe estar entre -180 y 180")
	}
	return nil
}

func ValidateTimeSlot(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if !timeHHMMRegex.MatchString(trimmed) {
		return nil, errorsx.BadRequest("El horario debe tener formato HH:MM")
	}
	return &trimmed, nil
}

func ResolveLanguageLevel(raw string) (string, uint8, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "A1":
		return "A1", 1, nil
	case "A2":
		return "A2", 2, nil
	case "B1":
		return "B1", 3, nil
	case "B2":
		return "B2", 4, nil
	case "C1":
		return "C1", 5, nil
	case "C2":
		return "C2", 6, nil
	case "NATIVO", "NATIVE":
		return "Nativo", 7, nil
	default:
		return "", 0, errorsx.BadRequest("Nivel mínimo de idioma inválido; permitidos: A1, A2, B1, B2, C1, C2, Nativo")
	}
}

func ParseDate(raw string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, errorsx.BadRequest("Formato de fecha inválido, usa YYYY-MM-DD")
	}
	return parsed, nil
}

func NewJobOffer(authID uint64, companyID uint64, statusID uint64, modalityName string, input CreateJobOfferInput) (*models.JobOffer, error) {
	if authID == 0 || companyID == 0 || statusID == 0 {
		return nil, errorsx.BadRequest("Referencias de vacante inválidas")
	}
	if !input.ForStudents && !input.ForGraduates && !input.ForExternals {
		return nil, errorsx.BadRequest("Debes seleccionar al menos una audiencia objetivo (estudiantes, egresados o externos)")
	}
	if input.SalaryMin != nil && *input.SalaryMin < 0 {
		return nil, errorsx.BadRequest("El salario mínimo no puede ser negativo")
	}
	if input.SalaryMax != nil && *input.SalaryMax < 0 {
		return nil, errorsx.BadRequest("El salario máximo no puede ser negativo")
	}
	if input.SalaryMin != nil && input.SalaryMax != nil && *input.SalaryMax < *input.SalaryMin {
		return nil, errorsx.BadRequest("El salario máximo no puede ser menor al salario mínimo")
	}

	if err := ValidateCoordinates(modalityName, input.Latitude, input.Longitude); err != nil {
		return nil, err
	}

	startTime, err := ValidateTimeSlot(input.StartTime)
	if err != nil {
		return nil, err
	}
	endTime, err := ValidateTimeSlot(input.EndTime)
	if err != nil {
		return nil, err
	}

	pubDate, err := ParseDate(input.PublicationDate)
	if err != nil {
		return nil, err
	}
	expDate, err := ParseDate(input.ExpirationDate)
	if err != nil {
		return nil, err
	}
	if expDate.Before(pubDate) {
		return nil, errorsx.BadRequest("La fecha de expiración no puede ser anterior a la fecha de publicación")
	}

	currency := strings.ToUpper(strings.TrimSpace(input.SalaryCurrency))
	if currency == "" {
		currency = "MXN"
	}
	period := strings.ToLower(strings.TrimSpace(input.SalaryPeriod))
	if period == "" {
		period = "monthly"
	}
	showSalary := true
	if input.ShowSalary != nil {
		showSalary = *input.ShowSalary
	}
	vacancies := input.Vacancies
	if vacancies == 0 {
		vacancies = 1
	}

	return &models.JobOffer{
		AuthID:           authID,
		CompanyID:        companyID,
		StatusJobOfferID: statusID,
		JobModalityID:    input.JobModalityID,
		JobTypeID:        input.JobTypeID,
		Title:            strings.TrimSpace(input.Title),
		Description:      strings.TrimSpace(input.Description),
		SalaryMin:        input.SalaryMin,
		SalaryMax:        input.SalaryMax,
		SalaryCurrency:   currency,
		SalaryPeriod:     period,
		ShowSalary:       showSalary,
		StartTime:        startTime,
		EndTime:          endTime,
		Vacancies:        vacancies,
		ForStudents:      input.ForStudents,
		ForGraduates:     input.ForGraduates,
		ForExternals:     input.ForExternals,
		Latitude:         input.Latitude,
		Longitude:        input.Longitude,
		Responsibilities: strings.TrimSpace(input.Responsibilities),
		SkillsRequired:   strings.TrimSpace(input.SkillsRequired),
		Benefits:         strings.TrimSpace(input.Benefits),
		PublicationDate:  pubDate,
		ExpirationDate:   expDate,
	}, nil
}

func NewJobOfferSkill(jobOfferID uint64, input OfferSkillInput) (*models.JobOfferSkill, error) {
	if jobOfferID == 0 || input.SkillID == 0 {
		return nil, errorsx.BadRequest("Vacante y habilidad son obligatorias")
	}
	mandatory := true
	if input.IsMandatory != nil {
		mandatory = *input.IsMandatory
	}
	return &models.JobOfferSkill{
		JobOfferID:  jobOfferID,
		SkillID:     input.SkillID,
		IsMandatory: mandatory,
	}, nil
}

func NewJobOfferLanguage(jobOfferID uint64, input OfferLanguageInput) (*models.JobOfferLanguage, error) {
	if jobOfferID == 0 || input.LanguageID == 0 {
		return nil, errorsx.BadRequest("Vacante e idioma son obligatorios")
	}
	level, rank, err := ResolveLanguageLevel(input.MinLevel)
	if err != nil {
		return nil, err
	}
	return &models.JobOfferLanguage{
		JobOfferID:   jobOfferID,
		LanguageID:   input.LanguageID,
		MinLevel:     level,
		MinLevelRank: rank,
	}, nil
}

func NewJobOfferApprovalLog(jobOfferID uint64, fromStatusID *uint64, toStatusID uint64, reviewedByID uint64, comment string) (*models.JobOfferApprovalLog, error) {
	if jobOfferID == 0 || toStatusID == 0 || reviewedByID == 0 {
		return nil, errorsx.BadRequest("Datos de bitácora de aprobación inválidos")
	}
	return &models.JobOfferApprovalLog{
		JobOfferID:   jobOfferID,
		FromStatusID: fromStatusID,
		ToStatusID:   toStatusID,
		ReviewedByID: reviewedByID,
		Comment:      strings.TrimSpace(comment),
	}, nil
}

func BuildJobOfferUpdateData(input UpdateJobOfferInput) (map[string]any, error) {
	data := make(map[string]any)

	if input.JobModalityID != nil && *input.JobModalityID != 0 {
		data["job_modality_id"] = *input.JobModalityID
	}
	if input.JobTypeID != nil && *input.JobTypeID != 0 {
		data["job_type_id"] = *input.JobTypeID
	}
	if input.Title != nil && strings.TrimSpace(*input.Title) != "" {
		data["title"] = strings.TrimSpace(*input.Title)
	}
	if input.Description != nil && strings.TrimSpace(*input.Description) != "" {
		data["description"] = strings.TrimSpace(*input.Description)
	}
	if input.SalaryMin != nil {
		if *input.SalaryMin < 0 {
			return nil, errorsx.BadRequest("El salario mínimo no puede ser negativo")
		}
		data["salary_min"] = *input.SalaryMin
	}
	if input.SalaryMax != nil {
		if *input.SalaryMax < 0 {
			return nil, errorsx.BadRequest("El salario máximo no puede ser negativo")
		}
		data["salary_max"] = *input.SalaryMax
	}
	if input.SalaryMin != nil && input.SalaryMax != nil && *input.SalaryMax < *input.SalaryMin {
		return nil, errorsx.BadRequest("El salario máximo no puede ser menor al salario mínimo")
	}
	if input.SalaryCurrency != nil && strings.TrimSpace(*input.SalaryCurrency) != "" {
		data["salary_currency"] = strings.ToUpper(strings.TrimSpace(*input.SalaryCurrency))
	}
	if input.SalaryPeriod != nil && strings.TrimSpace(*input.SalaryPeriod) != "" {
		data["salary_period"] = strings.ToLower(strings.TrimSpace(*input.SalaryPeriod))
	}
	if input.ShowSalary != nil {
		data["show_salary"] = *input.ShowSalary
	}
	if input.StartTime != nil {
		v, err := ValidateTimeSlot(input.StartTime)
		if err != nil {
			return nil, err
		}
		data["start_time"] = v
	}
	if input.EndTime != nil {
		v, err := ValidateTimeSlot(input.EndTime)
		if err != nil {
			return nil, err
		}
		data["end_time"] = v
	}
	if input.Vacancies != nil && *input.Vacancies > 0 {
		data["vacancies"] = *input.Vacancies
	}
	if input.ForStudents != nil {
		data["for_students"] = *input.ForStudents
	}
	if input.ForGraduates != nil {
		data["for_graduates"] = *input.ForGraduates
	}
	if input.ForExternals != nil {
		data["for_externals"] = *input.ForExternals
	}
	if input.Latitude != nil {
		data["latitude"] = *input.Latitude
	}
	if input.Longitude != nil {
		data["longitude"] = *input.Longitude
	}
	if input.Responsibilities != nil {
		data["responsibilities"] = strings.TrimSpace(*input.Responsibilities)
	}
	if input.SkillsRequired != nil {
		data["skills_required"] = strings.TrimSpace(*input.SkillsRequired)
	}
	if input.Benefits != nil {
		data["benefits"] = strings.TrimSpace(*input.Benefits)
	}
	if input.PublicationDate != nil {
		d, err := ParseDate(*input.PublicationDate)
		if err != nil {
			return nil, err
		}
		data["publication_date"] = d
	}
	if input.ExpirationDate != nil {
		d, err := ParseDate(*input.ExpirationDate)
		if err != nil {
			return nil, err
		}
		data["expiration_date"] = d
	}

	return data, nil
}

var diacriticsReplacer = strings.NewReplacer(
	"á", "a",
	"é", "e",
	"í", "i",
	"ó", "o",
	"ú", "u",
	"ü", "u",
	"ñ", "n",
)

func NormalizeSkillText(raw string) string {
	return diacriticsReplacer.Replace(strings.ToLower(strings.TrimSpace(raw)))
}

func isWordTokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func isSkillBoundaryAfter(r rune) bool {
	return !isWordTokenRune(r) && r != '+' && r != '#'
}

func containsSkillTerm(normalizedText string, normalizedSkill string) bool {
	if normalizedText == "" || normalizedSkill == "" {
		return false
	}

	offset := 0
	for {
		idx := strings.Index(normalizedText[offset:], normalizedSkill)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(normalizedSkill)

		leftOK := true
		if start > 0 {
			prev, _ := utf8.DecodeLastRuneInString(normalizedText[:start])
			if isWordTokenRune(prev) {
				leftOK = false
			}
		}

		rightOK := true
		if end < len(normalizedText) {
			next, _ := utf8.DecodeRuneInString(normalizedText[end:])
			if !isSkillBoundaryAfter(next) {
				rightOK = false
			}
		}

		if leftOK && rightOK {
			return true
		}

		offset = start + 1
		if offset >= len(normalizedText) {
			return false
		}
	}
}

func SuggestSkillsFromCatalog(input SuggestSkillsInput, catalog []ActiveSkillItem) []SuggestedSkillItem {
	normTitle := NormalizeSkillText(input.Title)
	normRequired := NormalizeSkillText(input.SkillsRequired)
	normDesc := NormalizeSkillText(input.Description)

	if normTitle == "" && normRequired == "" && normDesc == "" {
		return []SuggestedSkillItem{}
	}

	results := make([]SuggestedSkillItem, 0)
	seen := make(map[uint64]struct{})

	for _, skill := range catalog {
		if _, exists := seen[skill.ID]; exists {
			continue
		}
		normSkill := NormalizeSkillText(skill.Name)
		if normSkill == "" {
			continue
		}

		matchedIn := ""
		isMandatory := false

		switch {
		case containsSkillTerm(normRequired, normSkill):
			matchedIn = "skills_required"
			isMandatory = true
		case containsSkillTerm(normTitle, normSkill):
			matchedIn = "title"
			isMandatory = true
		case containsSkillTerm(normDesc, normSkill):
			matchedIn = "description"
			isMandatory = false
		}

		if matchedIn != "" {
			seen[skill.ID] = struct{}{}
			results = append(results, SuggestedSkillItem{
				SkillID:     skill.ID,
				SkillName:   skill.Name,
				Category:    skill.Category,
				IsMandatory: isMandatory,
				MatchedIn:   matchedIn,
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].IsMandatory != results[j].IsMandatory {
			return results[i].IsMandatory
		}
		return strings.ToLower(results[i].SkillName) < strings.ToLower(results[j].SkillName)
	})

	return results
}

func AutoRejectMinScore() float64 {
	raw := strings.TrimSpace(os.Getenv("OFFER_AUTO_REJECT_MIN_SCORE"))
	if raw == "" {
		return DefaultAutoRejectMinScore
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return DefaultAutoRejectMinScore
	}
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func classifyViabilityStatus(score float64, threshold float64) (string, bool) {
	wouldReject := threshold > 0 && score < threshold
	if wouldReject || score < 40 {
		return ViabilityStatusRejectable, wouldReject
	}
	if score < 70 {
		return ViabilityStatusNeedsWork, false
	}
	return ViabilityStatusApprovable, false
}

func EvaluateJobOfferObjective(input EvaluateJobOfferInput, modalityName string) *JobOfferViabilityResponse {
	checks := make([]ViabilityCheckItem, 0, 6)
	feedback := make([]string, 0)
	var total float64

	showSalary := true
	if input.ShowSalary != nil {
		showSalary = *input.ShowSalary
	}
	hasSalary := showSalary && ((input.SalaryMin != nil && *input.SalaryMin > 0) || (input.SalaryMax != nil && *input.SalaryMax > 0))
	if hasSalary {
		total += 20
		checks = append(checks, ViabilityCheckItem{Key: "salary", Label: "Salario transparente", Passed: true, Points: 20, MaxPoints: 20})
	} else {
		checks = append(checks, ViabilityCheckItem{Key: "salary", Label: "Salario transparente", Passed: false, Points: 0, MaxPoints: 20})
		feedback = append(feedback, "Incluye y muestra un rango salarial claro para aumentar las postulaciones y la transparencia")
	}

	descLen := utf8.RuneCountInString(strings.TrimSpace(input.Description))
	switch {
	case descLen >= 120:
		total += 20
		checks = append(checks, ViabilityCheckItem{Key: "description", Label: "Descripción detallada", Passed: true, Points: 20, MaxPoints: 20})
	case descLen >= 50:
		total += 10
		checks = append(checks, ViabilityCheckItem{Key: "description", Label: "Descripción detallada", Passed: false, Points: 10, MaxPoints: 20})
		feedback = append(feedback, "Amplía la descripción del puesto (mínimo 120 caracteres) explicando objetivos y contexto del rol")
	default:
		checks = append(checks, ViabilityCheckItem{Key: "description", Label: "Descripción detallada", Passed: false, Points: 0, MaxPoints: 20})
		feedback = append(feedback, "La descripción es demasiado breve; detalla el propósito del puesto en al menos 120 caracteres")
	}

	respLen := utf8.RuneCountInString(strings.TrimSpace(input.Responsibilities))
	if respLen >= 40 {
		total += 20
		checks = append(checks, ViabilityCheckItem{Key: "responsibilities", Label: "Responsabilidades claras", Passed: true, Points: 20, MaxPoints: 20})
	} else {
		checks = append(checks, ViabilityCheckItem{Key: "responsibilities", Label: "Responsabilidades claras", Passed: false, Points: 0, MaxPoints: 20})
		feedback = append(feedback, "Especifica las responsabilidades y actividades principales del puesto")
	}

	benefitsLen := utf8.RuneCountInString(strings.TrimSpace(input.Benefits))
	if benefitsLen >= 20 {
		total += 15
		checks = append(checks, ViabilityCheckItem{Key: "benefits", Label: "Beneficios y prestaciones", Passed: true, Points: 15, MaxPoints: 15})
	} else {
		checks = append(checks, ViabilityCheckItem{Key: "benefits", Label: "Beneficios y prestaciones", Passed: false, Points: 0, MaxPoints: 15})
		feedback = append(feedback, "Indica los beneficios, prestaciones o aprendizajes que ofrece la empresa")
	}

	hasSkills := len(input.Skills) >= 2 || utf8.RuneCountInString(strings.TrimSpace(input.SkillsRequired)) >= 15
	if hasSkills {
		total += 15
		checks = append(checks, ViabilityCheckItem{Key: "skills", Label: "Habilidades requeridas", Passed: true, Points: 15, MaxPoints: 15})
	} else {
		checks = append(checks, ViabilityCheckItem{Key: "skills", Label: "Habilidades requeridas", Passed: false, Points: 0, MaxPoints: 15})
		feedback = append(feedback, "Agrega al menos 2 habilidades requeridas para mejorar el match con candidatos")
	}

	hasSchedule := (input.StartTime != nil && strings.TrimSpace(*input.StartTime) != "" && input.EndTime != nil && strings.TrimSpace(*input.EndTime) != "") ||
		strings.EqualFold(strings.TrimSpace(modalityName), ModalityRemote)
	if hasSchedule {
		total += 10
		checks = append(checks, ViabilityCheckItem{Key: "schedule", Label: "Horario o modalidad remota", Passed: true, Points: 10, MaxPoints: 10})
	} else {
		checks = append(checks, ViabilityCheckItem{Key: "schedule", Label: "Horario o modalidad remota", Passed: false, Points: 0, MaxPoints: 10})
		feedback = append(feedback, "Especifica el horario laboral esperado (hora de entrada y salida)")
	}

	threshold := AutoRejectMinScore()
	score := math.Round(total*100) / 100
	status, wouldReject := classifyViabilityStatus(score, threshold)

	return &JobOfferViabilityResponse{
		ObjectiveScore:      score,
		FinalScore:          score,
		Status:              status,
		AutoRejectThreshold: threshold,
		WouldAutoReject:     wouldReject,
		Checks:              checks,
		Feedback:            feedback,
	}
}

func ApplyVectorBenchmark(eval *JobOfferViabilityResponse, bench VectorBenchmarkResult) {
	if eval == nil {
		return
	}
	eval.VectorBenchmark = &bench
	if !bench.BenchmarkActive || bench.VectorScore == nil {
		return
	}

	blended := math.Round((0.60*eval.ObjectiveScore+0.40*(*bench.VectorScore))*100) / 100
	eval.FinalScore = blended
	eval.Status, eval.WouldAutoReject = classifyViabilityStatus(blended, eval.AutoRejectThreshold)
	if *bench.VectorScore < 40 {
		eval.Feedback = append(eval.Feedback, "La redacción de la vacante se asemeja a ofertas con baja evaluación histórica; revisa claridad y expectativas del puesto")
	}
}
