package joboffer

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"regexp"
	"strings"
	"time"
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
	Audience   string
	ModalityID uint64
	TypeID     uint64
	MinSalary  *float64
	Search     string
	Latitude   *float64
	Longitude  *float64
	RadiusKM   *float64
	Page       int
	PageSize   int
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
	ID               uint64          `json:"id" gorm:"column:id"`
	AuthID           uint64          `json:"auth_id" gorm:"column:auth_id"`
	CompanyID        uint64          `json:"company_id" gorm:"column:company_id"`
	CompanyRaw       []byte          `json:"-" gorm:"column:company_raw"`
	Company          *CompanySummary `json:"company,omitempty" gorm:"-"`
	StatusRaw        []byte          `json:"-" gorm:"column:status_raw"`
	Status           *NamedItem      `json:"status,omitempty" gorm:"-"`
	ModalityRaw      []byte          `json:"-" gorm:"column:modality_raw"`
	Modality         *NamedItem      `json:"modality,omitempty" gorm:"-"`
	JobTypeRaw       []byte          `json:"-" gorm:"column:job_type_raw"`
	JobType          *NamedItem      `json:"job_type,omitempty" gorm:"-"`
	ReviewedAt       *time.Time      `json:"reviewed_at,omitempty" gorm:"column:reviewed_at"`
	ReviewNotes      string          `json:"review_notes,omitempty" gorm:"column:review_notes"`
	Title            string          `json:"title" gorm:"column:title"`
	Description      string          `json:"description" gorm:"column:description"`
	SalaryMin        *float64        `json:"salary_min,omitempty" gorm:"column:salary_min"`
	SalaryMax        *float64        `json:"salary_max,omitempty" gorm:"column:salary_max"`
	SalaryCurrency   string          `json:"salary_currency" gorm:"column:salary_currency"`
	SalaryPeriod     string          `json:"salary_period" gorm:"column:salary_period"`
	ShowSalary       bool            `json:"show_salary" gorm:"column:show_salary"`
	StartTime        *string         `json:"start_time,omitempty" gorm:"column:start_time"`
	EndTime          *string         `json:"end_time,omitempty" gorm:"column:end_time"`
	Vacancies        uint            `json:"vacancies" gorm:"column:vacancies"`
	ForStudents      bool            `json:"for_students" gorm:"column:for_students"`
	ForGraduates     bool            `json:"for_graduates" gorm:"column:for_graduates"`
	ForExternals     bool            `json:"for_externals" gorm:"column:for_externals"`
	Latitude         *float64        `json:"latitude,omitempty" gorm:"column:latitude"`
	Longitude        *float64        `json:"longitude,omitempty" gorm:"column:longitude"`
	Responsibilities string          `json:"responsibilities,omitempty" gorm:"column:responsibilities"`
	SkillsRequired   string          `json:"skills_required,omitempty" gorm:"column:skills_required"`
	Benefits         string          `json:"benefits,omitempty" gorm:"column:benefits"`
	PublicationDate  time.Time       `json:"publication_date" gorm:"column:publication_date"`
	ExpirationDate   time.Time       `json:"expiration_date" gorm:"column:expiration_date"`
	CreatedAt        time.Time       `json:"created_at" gorm:"column:created_at"`
	UpdatedAt        time.Time       `json:"updated_at" gorm:"column:updated_at"`
}

type JobOfferListItem struct {
	ID              uint64    `json:"id" gorm:"column:id"`
	CompanyID       uint64    `json:"company_id" gorm:"column:company_id"`
	CompanyName     string    `json:"company_name" gorm:"column:company_name"`
	CompanyLogoSlug string    `json:"-" gorm:"column:company_logo_slug"`
	CompanyLogoURL  string    `json:"company_logo_url,omitempty" gorm:"-"`
	StatusID        uint64    `json:"status_id" gorm:"column:status_id"`
	StatusName      string    `json:"status_name" gorm:"column:status_name"`
	ModalityID      uint64    `json:"modality_id" gorm:"column:modality_id"`
	ModalityName    string    `json:"modality_name" gorm:"column:modality_name"`
	JobTypeID       uint64    `json:"job_type_id" gorm:"column:job_type_id"`
	JobTypeName     string    `json:"job_type_name" gorm:"column:job_type_name"`
	Title           string    `json:"title" gorm:"column:title"`
	SalaryMin       *float64  `json:"salary_min,omitempty" gorm:"column:salary_min"`
	SalaryMax       *float64  `json:"salary_max,omitempty" gorm:"column:salary_max"`
	SalaryCurrency  string    `json:"salary_currency" gorm:"column:salary_currency"`
	SalaryPeriod    string    `json:"salary_period" gorm:"column:salary_period"`
	ShowSalary      bool      `json:"show_salary" gorm:"column:show_salary"`
	Vacancies       uint      `json:"vacancies" gorm:"column:vacancies"`
	ForStudents     bool      `json:"for_students" gorm:"column:for_students"`
	ForGraduates    bool      `json:"for_graduates" gorm:"column:for_graduates"`
	ForExternals    bool      `json:"for_externals" gorm:"column:for_externals"`
	Latitude        *float64  `json:"latitude,omitempty" gorm:"column:latitude"`
	Longitude       *float64  `json:"longitude,omitempty" gorm:"column:longitude"`
	PublicationDate time.Time `json:"publication_date" gorm:"column:publication_date"`
	ExpirationDate  time.Time `json:"expiration_date" gorm:"column:expiration_date"`
	CreatedAt       time.Time `json:"created_at" gorm:"column:created_at"`
}

type PaginatedJobOffers struct {
	Data     []JobOfferListItem `json:"data"`
	Paginate models.Pagination  `json:"paginate"`
}

type JobOfferSkillDetail struct {
	ID          uint64 `json:"id" gorm:"column:id"`
	SkillID     uint64 `json:"skill_id" gorm:"column:skill_id"`
	SkillName   string `json:"skill_name" gorm:"column:skill_name"`
	Category    string `json:"category" gorm:"column:category"`
	IsMandatory bool   `json:"is_mandatory" gorm:"column:is_mandatory"`
}

type JobOfferLanguageDetail struct {
	ID           uint64 `json:"id" gorm:"column:id"`
	LanguageID   uint64 `json:"language_id" gorm:"column:language_id"`
	LanguageName string `json:"language_name" gorm:"column:language_name"`
	MinLevel     string `json:"min_level" gorm:"column:min_level"`
	MinLevelRank uint8  `json:"min_level_rank" gorm:"column:min_level_rank"`
}

type ApprovalLogItem struct {
	ID              uint64    `json:"id" gorm:"column:id"`
	JobOfferID      uint64    `json:"job_offer_id" gorm:"column:job_offer_id"`
	FromStatusName  string    `json:"from_status_name,omitempty" gorm:"column:from_status_name"`
	ToStatusName    string    `json:"to_status_name" gorm:"column:to_status_name"`
	ReviewedByEmail string    `json:"reviewed_by_email" gorm:"column:reviewed_by_email"`
	ReviewedByName  string    `json:"reviewed_by_name,omitempty" gorm:"column:reviewed_by_name"`
	Comment         string    `json:"comment,omitempty" gorm:"column:comment"`
	CreatedAt       time.Time `json:"created_at" gorm:"column:created_at"`
}

type PaginatedApprovalLogs struct {
	Data     []ApprovalLogItem `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type CompanyMembership struct {
	CompanyID         uint64
	CompanyStatusName string
}

type OfferStateSnapshot struct {
	ID            uint64
	CompanyID     uint64
	StatusID      uint64
	StatusName    string
	JobModalityID uint64
	ForStudents   bool
	ForGraduates  bool
	ForExternals  bool
	Latitude      *float64
	Longitude     *float64
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAuthRoleByID(ctx context.Context, authID uint64) (string, error)
	GetCompanyMembershipByAuthID(ctx context.Context, authID uint64) (*CompanyMembership, error)
	GetStatusIDByName(ctx context.Context, name string) (uint64, error)
	GetModalityNameByID(ctx context.Context, modalityID uint64) (string, error)
	GetOfferStateByID(ctx context.Context, offerID uint64) (*OfferStateSnapshot, error)
	GetOfferNotificationContact(ctx context.Context, offerID uint64) (string, string, error)
	GetByID(ctx context.Context, offerID uint64) (*JobOfferDetailResponse, error)
	ListPublic(ctx context.Context, filter PublicFilter, offset int, limit int) ([]JobOfferListItem, int64, error)
	ListByCompanyID(ctx context.Context, companyID uint64, statusID uint64, search string, offset int, limit int) ([]JobOfferListItem, int64, error)
	ListForStaff(ctx context.Context, statusID uint64, companyID uint64, search string, offset int, limit int) ([]JobOfferListItem, int64, error)
	Create(ctx context.Context, offer *models.JobOffer) error
	Update(ctx context.Context, offerID uint64, data map[string]any) error
	UpdateLocation(ctx context.Context, offerID uint64, lat *float64, lng *float64) error
	UpdateReview(ctx context.Context, offerID uint64, statusID uint64, reviewedByID uint64, notes string) error
	CreateApprovalLog(ctx context.Context, entry *models.JobOfferApprovalLog) error
	ListApprovalLogs(ctx context.Context, offerID uint64, offset int, limit int) ([]ApprovalLogItem, int64, error)
	GetSkillsByOfferID(ctx context.Context, offerID uint64) ([]JobOfferSkillDetail, error)
	AddSkill(ctx context.Context, skill *models.JobOfferSkill) error
	DeleteSkill(ctx context.Context, offerID uint64, skillID uint64) error
	GetLanguagesByOfferID(ctx context.Context, offerID uint64) ([]JobOfferLanguageDetail, error)
	AddLanguage(ctx context.Context, lang *models.JobOfferLanguage) error
	DeleteLanguage(ctx context.Context, offerID uint64, languageID uint64) error
}

type Service interface {
	Create(ctx context.Context, authID uint64, input CreateJobOfferInput) (*JobOfferDetailResponse, error)
	Update(ctx context.Context, authID uint64, offerID uint64, input UpdateJobOfferInput) error
	Resubmit(ctx context.Context, authID uint64, offerID uint64, input ResubmitJobOfferInput) error
	Close(ctx context.Context, authID uint64, offerID uint64, input CloseJobOfferInput) error
	GetByID(ctx context.Context, offerID uint64) (*JobOfferDetailResponse, error)
	ListPublic(ctx context.Context, filter PublicFilter) (*PaginatedJobOffers, error)
	ListMine(ctx context.Context, authID uint64, statusID uint64, search string, page int, pageSize int) (*PaginatedJobOffers, error)
	ListForStaff(ctx context.Context, actorAuthID uint64, statusID uint64, companyID uint64, search string, page int, pageSize int) (*PaginatedJobOffers, error)
	Review(ctx context.Context, actorAuthID uint64, offerID uint64, input ReviewJobOfferInput) error
	ListApprovalLogsForStaff(ctx context.Context, actorAuthID uint64, offerID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error)
	ListApprovalLogsForCompany(ctx context.Context, authID uint64, offerID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error)
	GetSkills(ctx context.Context, offerID uint64) ([]JobOfferSkillDetail, error)
	AddSkill(ctx context.Context, authID uint64, offerID uint64, input OfferSkillInput) error
	RemoveSkill(ctx context.Context, authID uint64, offerID uint64, skillID uint64) error
	GetLanguages(ctx context.Context, offerID uint64) ([]JobOfferLanguageDetail, error)
	AddLanguage(ctx context.Context, authID uint64, offerID uint64, input OfferLanguageInput) error
	RemoveLanguage(ctx context.Context, authID uint64, offerID uint64, languageID uint64) error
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
