package company

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/utils"
	"strings"
	"time"
)

const (
	CompanyRoleName          = "company"
	StatusUserEnabled        = "habilitado"
	StatusCompanyPending     = "pendiente"
	StatusCompanyCorrections = "correcciones"
	MemberRoleOwner          = "owner"
	MemberRoleRecruiter      = "recruiter"

	minPasswordLen = 6
	maxPasswordLen = 72

	cacheKeyCompanyProfilePrefix = "company_profile_"
)

type CompleteCompanyInput struct {
	CommercialName       string  `json:"commercial_name" binding:"required,min=2,max=100"`
	LegalName            string  `json:"legal_name" binding:"required,min=2,max=100"`
	TaxID                *string `json:"tax_id,omitempty" binding:"omitempty,max=30"`
	Description          string  `json:"description"`
	Phone                string  `json:"phone" binding:"omitempty,max=20"`
	Email                string  `json:"email" binding:"omitempty,email,max=100"`
	Website              string  `json:"website" binding:"omitempty,max=100"`
	CountryID            *uint64 `json:"country_id,omitempty"`
	StateID              *uint64 `json:"state_id,omitempty"`
	CityID               *uint64 `json:"city_id,omitempty"`
	Street               string  `json:"street" binding:"omitempty,max=255"`
	ExternalNumber       string  `json:"external_number" binding:"omitempty,max=20"`
	Sector               string  `json:"sector" binding:"omitempty,max=100"`
	TypeOrganization     string  `json:"type_organization" binding:"omitempty,max=100"`
	Mission              string  `json:"mission"`
	Vision               string  `json:"vision"`
	LinkedinURL          string  `json:"linkedin_url" binding:"omitempty,max=255"`
	ResponsibleFirstName string  `json:"responsible_first_name" binding:"omitempty,max=100"`
	ResponsibleLastName  string  `json:"responsible_last_name" binding:"omitempty,max=100"`
	ResponsiblePhone     string  `json:"responsible_phone" binding:"omitempty,max=20"`
	ResponsibleEmail     string  `json:"responsible_email" binding:"omitempty,email,max=100"`
	ResponsiblePosition  string  `json:"responsible_position" binding:"omitempty,max=100"`
	ResponsibleLinkedin  string  `json:"responsible_linkedin" binding:"omitempty,max=255"`
}

type UpdateCompanyInput struct {
	CommercialName       *string `json:"commercial_name,omitempty" binding:"omitempty,min=2,max=100"`
	LegalName            *string `json:"legal_name,omitempty" binding:"omitempty,min=2,max=100"`
	TaxID                *string `json:"tax_id,omitempty" binding:"omitempty,max=30"`
	Description          *string `json:"description,omitempty"`
	Phone                *string `json:"phone,omitempty" binding:"omitempty,max=20"`
	Email                *string `json:"email,omitempty" binding:"omitempty,email,max=100"`
	Website              *string `json:"website,omitempty" binding:"omitempty,max=100"`
	CountryID            *uint64 `json:"country_id,omitempty"`
	StateID              *uint64 `json:"state_id,omitempty"`
	CityID               *uint64 `json:"city_id,omitempty"`
	Street               *string `json:"street,omitempty" binding:"omitempty,max=255"`
	ExternalNumber       *string `json:"external_number,omitempty" binding:"omitempty,max=20"`
	Sector               *string `json:"sector,omitempty" binding:"omitempty,max=100"`
	TypeOrganization     *string `json:"type_organization,omitempty" binding:"omitempty,max=100"`
	Mission              *string `json:"mission,omitempty"`
	Vision               *string `json:"vision,omitempty"`
	LinkedinURL          *string `json:"linkedin_url,omitempty" binding:"omitempty,max=255"`
	ResponsibleFirstName *string `json:"responsible_first_name,omitempty" binding:"omitempty,max=100"`
	ResponsibleLastName  *string `json:"responsible_last_name,omitempty" binding:"omitempty,max=100"`
	ResponsiblePhone     *string `json:"responsible_phone,omitempty" binding:"omitempty,max=20"`
	ResponsibleEmail     *string `json:"responsible_email,omitempty" binding:"omitempty,email,max=100"`
	ResponsiblePosition  *string `json:"responsible_position,omitempty" binding:"omitempty,max=100"`
	ResponsibleLinkedin  *string `json:"responsible_linkedin,omitempty" binding:"omitempty,max=255"`
}

type CompanyStatusItem struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type CompanyDetailResponse struct {
	ID                   uint64             `json:"id" gorm:"column:id"`
	CreatedByID          uint64             `json:"created_by_id" gorm:"column:created_by_id"`
	MemberRole           string             `json:"member_role,omitempty" gorm:"column:member_role"`
	StatusRaw            []byte             `json:"-" gorm:"column:status_raw"`
	Status               *CompanyStatusItem `json:"status,omitempty" gorm:"-"`
	ReviewedAt           *time.Time         `json:"reviewed_at,omitempty" gorm:"column:reviewed_at"`
	ReviewNotes          string             `json:"review_notes,omitempty" gorm:"column:review_notes"`
	CommercialName       string             `json:"commercial_name" gorm:"column:commercial_name"`
	LegalName            string             `json:"legal_name" gorm:"column:legal_name"`
	TaxID                *string            `json:"tax_id,omitempty" gorm:"column:tax_id"`
	Description          string             `json:"description,omitempty" gorm:"column:description"`
	Phone                string             `json:"phone,omitempty" gorm:"column:phone"`
	Email                string             `json:"email,omitempty" gorm:"column:email"`
	Website              string             `json:"website,omitempty" gorm:"column:website"`
	LogoSlug             string             `json:"-" gorm:"column:logo_slug"`
	LogoURL              string             `json:"logo_url,omitempty" gorm:"-"`
	CountryID            *uint64            `json:"country_id,omitempty" gorm:"column:country_id"`
	CountryName          string             `json:"country_name,omitempty" gorm:"column:country_name"`
	StateID              *uint64            `json:"state_id,omitempty" gorm:"column:state_id"`
	StateName            string             `json:"state_name,omitempty" gorm:"column:state_name"`
	CityID               *uint64            `json:"city_id,omitempty" gorm:"column:city_id"`
	CityName             string             `json:"city_name,omitempty" gorm:"column:city_name"`
	Street               string             `json:"street,omitempty" gorm:"column:street"`
	ExternalNumber       string             `json:"external_number,omitempty" gorm:"column:external_number"`
	Sector               string             `json:"sector,omitempty" gorm:"column:sector"`
	TypeOrganization     string             `json:"type_organization,omitempty" gorm:"column:type_organization"`
	Mission              string             `json:"mission,omitempty" gorm:"column:mission"`
	Vision               string             `json:"vision,omitempty" gorm:"column:vision"`
	LinkedinURL          string             `json:"linkedin_url,omitempty" gorm:"column:linkedin_url"`
	ResponsibleFirstName string             `json:"responsible_first_name,omitempty" gorm:"column:responsible_first_name"`
	ResponsibleLastName  string             `json:"responsible_last_name,omitempty" gorm:"column:responsible_last_name"`
	ResponsiblePhone     string             `json:"responsible_phone,omitempty" gorm:"column:responsible_phone"`
	ResponsibleEmail     string             `json:"responsible_email,omitempty" gorm:"column:responsible_email"`
	ResponsiblePosition  string             `json:"responsible_position,omitempty" gorm:"column:responsible_position"`
	ResponsibleLinkedin  string             `json:"responsible_linkedin,omitempty" gorm:"column:responsible_linkedin"`
	CreatedAt            time.Time          `json:"created_at" gorm:"column:created_at"`
	UpdatedAt            time.Time          `json:"updated_at" gorm:"column:updated_at"`
}

type CompanyMemberDetail struct {
	ID        uint64    `json:"id" gorm:"column:id"`
	CompanyID uint64    `json:"company_id" gorm:"column:company_id"`
	AuthID    uint64    `json:"auth_id" gorm:"column:auth_id"`
	Email     string    `json:"email" gorm:"column:email"`
	Role      string    `json:"role" gorm:"column:role"`
	Active    bool      `json:"active" gorm:"column:active"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

type AddRecruiterInput struct {
	Email    string `json:"email" binding:"required,email,max=150"`
	Password string `json:"password" binding:"required,min=6,max=72"`
}

type SetMemberActiveInput struct {
	Active *bool `json:"active" binding:"required"`
}

type ResubmitCompanyInput struct {
	Comment string `json:"comment"`
}

type ApprovalLogItem struct {
	ID              uint64    `json:"id" gorm:"column:id"`
	CompanyID       uint64    `json:"company_id" gorm:"column:company_id"`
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

type MemberAccess struct {
	CompanyID uint64
	Role      string
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAuthRoleByID(ctx context.Context, authID uint64) (string, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	GetRoleIDByName(ctx context.Context, name string) (uint64, error)
	GetStatusUserIDByName(ctx context.Context, name string) (uint64, error)
	GetStatusIDByName(ctx context.Context, name string) (uint64, error)
	GetCompanyIDByMemberAuthID(ctx context.Context, authID uint64) (uint64, error)
	GetMemberAccessByAuthID(ctx context.Context, authID uint64) (*MemberAccess, error)
	GetMemberAuthIDByID(ctx context.Context, companyID uint64, memberID uint64) (uint64, error)
	GetCompanyStatusByID(ctx context.Context, companyID uint64) (uint64, string, error)
	GetCompanyMemberAuthIDs(ctx context.Context, companyID uint64) ([]uint64, error)
	GetByMemberAuthID(ctx context.Context, authID uint64) (*CompanyDetailResponse, error)
	GetMembersByCompanyID(ctx context.Context, companyID uint64) ([]CompanyMemberDetail, error)
	ListApprovalLogs(ctx context.Context, companyID uint64, offset int, limit int) ([]ApprovalLogItem, int64, error)
	CreateAuth(ctx context.Context, auth *models.Auth) error
	CreateCompany(ctx context.Context, company *models.Company) error
	CreateMember(ctx context.Context, member *models.CompanyMember) error
	CreateApprovalLog(ctx context.Context, logEntry *models.CompanyApprovalLog) error
	UpdateCompany(ctx context.Context, companyID uint64, data map[string]any) error
	SetMemberActive(ctx context.Context, companyID uint64, memberID uint64, active bool) error
	SetFullProfile(ctx context.Context, authID uint64, complete bool) error
	CreateFile(ctx context.Context, file *models.File) error
	UpdateLogoID(ctx context.Context, companyID uint64, fileID uint64) error
}

type Service interface {
	CompleteProfile(ctx context.Context, authID uint64, input CompleteCompanyInput) (*CompanyDetailResponse, error)
	GetMyCompany(ctx context.Context, authID uint64) (*CompanyDetailResponse, error)
	GetMyMembers(ctx context.Context, authID uint64) ([]CompanyMemberDetail, error)
	GetMyApprovalLogs(ctx context.Context, authID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error)
	UpdateProfile(ctx context.Context, authID uint64, input UpdateCompanyInput) error
	UploadLogo(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error
	ResubmitForReview(ctx context.Context, authID uint64, input ResubmitCompanyInput) error
	AddRecruiter(ctx context.Context, ownerAuthID uint64, input AddRecruiterInput) (*CompanyMemberDetail, error)
	SetMemberActive(ctx context.Context, ownerAuthID uint64, memberID uint64, active bool) error
}

func NormalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func NewCompany(createdByID uint64, statusCompanyID uint64, input CompleteCompanyInput) (*models.Company, error) {
	if createdByID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	if statusCompanyID == 0 {
		return nil, errorsx.BadRequest("Estatus inicial de empresa inválido")
	}

	commercialName := strings.TrimSpace(input.CommercialName)
	if len(commercialName) < 2 || len(commercialName) > 100 {
		return nil, errorsx.BadRequest("El nombre comercial debe tener entre 2 y 100 caracteres")
	}

	legalName := strings.TrimSpace(input.LegalName)
	if len(legalName) < 2 || len(legalName) > 100 {
		return nil, errorsx.BadRequest("La razón social debe tener entre 2 y 100 caracteres")
	}

	return &models.Company{
		CreatedByID:          createdByID,
		StatusCompanyID:      statusCompanyID,
		CommercialName:       commercialName,
		LegalName:            legalName,
		TaxID:                NormalizeOptionalString(input.TaxID),
		Description:          strings.TrimSpace(input.Description),
		Phone:                strings.TrimSpace(input.Phone),
		Email:                strings.ToLower(strings.TrimSpace(input.Email)),
		Website:              strings.TrimSpace(input.Website),
		CountryID:            input.CountryID,
		StateID:              input.StateID,
		CityID:               input.CityID,
		Street:               strings.TrimSpace(input.Street),
		ExternalNumber:       strings.TrimSpace(input.ExternalNumber),
		Sector:               strings.TrimSpace(input.Sector),
		TypeOrganization:     strings.TrimSpace(input.TypeOrganization),
		Mission:              strings.TrimSpace(input.Mission),
		Vision:               strings.TrimSpace(input.Vision),
		LinkedinURL:          strings.TrimSpace(input.LinkedinURL),
		ResponsibleFirstName: strings.TrimSpace(input.ResponsibleFirstName),
		ResponsibleLastName:  strings.TrimSpace(input.ResponsibleLastName),
		ResponsiblePhone:     strings.TrimSpace(input.ResponsiblePhone),
		ResponsibleEmail:     strings.ToLower(strings.TrimSpace(input.ResponsibleEmail)),
		ResponsiblePosition:  strings.TrimSpace(input.ResponsiblePosition),
		ResponsibleLinkedin:  strings.TrimSpace(input.ResponsibleLinkedin),
	}, nil
}

func NewCompanyMember(companyID uint64, authID uint64, role string) (*models.CompanyMember, error) {
	if companyID == 0 || authID == 0 {
		return nil, errorsx.BadRequest("Empresa y usuario son obligatorios")
	}

	normalizedRole := strings.ToLower(strings.TrimSpace(role))
	if normalizedRole != MemberRoleOwner && normalizedRole != MemberRoleRecruiter {
		return nil, errorsx.BadRequest("Rol de miembro de empresa inválido")
	}

	return &models.CompanyMember{
		CompanyID: companyID,
		AuthID:    authID,
		Role:      normalizedRole,
		Active:    true,
	}, nil
}

func NewRecruiterAuth(email string, passwordHash string, roleID uint64, statusUserID uint64) (*models.Auth, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" || !utils.EmailRegex.MatchString(normalized) {
		return nil, errorsx.BadRequest("Correo electrónico inválido")
	}
	if strings.TrimSpace(passwordHash) == "" {
		return nil, errorsx.BadRequest("Contraseña inválida")
	}
	if roleID == 0 || statusUserID == 0 {
		return nil, errorsx.BadRequest("Rol y estatus de usuario son obligatorios")
	}

	return &models.Auth{
		RoleID:         roleID,
		StatusUserID:   statusUserID,
		Email:          normalized,
		PasswordHash:   passwordHash,
		FirstSession:   true,
		FullProfile:    true,
		EmailConfirmed: true,
		Agreed:         true,
	}, nil
}

func ValidateRecruiterCredentials(email string, password string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" || !utils.EmailRegex.MatchString(normalized) {
		return "", errorsx.BadRequest("Correo electrónico inválido")
	}
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return "", errorsx.BadRequest("La contraseña debe tener entre 6 y 72 caracteres")
	}
	return normalized, nil
}

func NewApprovalLog(companyID uint64, fromStatusID *uint64, toStatusID uint64, reviewedByID uint64, comment string) (*models.CompanyApprovalLog, error) {
	if companyID == 0 || toStatusID == 0 || reviewedByID == 0 {
		return nil, errorsx.BadRequest("Datos de bitácora de aprobación inválidos")
	}
	return &models.CompanyApprovalLog{
		CompanyID:    companyID,
		FromStatusID: fromStatusID,
		ToStatusID:   toStatusID,
		ReviewedByID: reviewedByID,
		Comment:      strings.TrimSpace(comment),
	}, nil
}

func NewFile(authorID uint64, slug string, path string, mimeType string, size int64) (*models.File, error) {
	if authorID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	trimmedSlug := strings.TrimSpace(slug)
	trimmedPath := strings.TrimSpace(path)
	trimmedMime := strings.TrimSpace(mimeType)
	if trimmedSlug == "" || trimmedPath == "" || trimmedMime == "" || size <= 0 {
		return nil, errorsx.BadRequest("Datos de archivo inválidos")
	}

	return &models.File{
		AuthorID: authorID,
		Slug:     trimmedSlug,
		Path:     trimmedPath,
		MimeType: trimmedMime,
		Size:     size,
	}, nil
}

func BuildCompanyUpdateData(input UpdateCompanyInput) map[string]any {
	data := make(map[string]any)

	if input.CommercialName != nil && strings.TrimSpace(*input.CommercialName) != "" {
		data["commercial_name"] = strings.TrimSpace(*input.CommercialName)
	}
	if input.LegalName != nil && strings.TrimSpace(*input.LegalName) != "" {
		data["legal_name"] = strings.TrimSpace(*input.LegalName)
	}
	if input.TaxID != nil {
		data["tax_id"] = NormalizeOptionalString(input.TaxID)
	}
	if input.Description != nil {
		data["description"] = strings.TrimSpace(*input.Description)
	}
	if input.Phone != nil {
		data["phone"] = strings.TrimSpace(*input.Phone)
	}
	if input.Email != nil {
		data["email"] = strings.ToLower(strings.TrimSpace(*input.Email))
	}
	if input.Website != nil {
		data["website"] = strings.TrimSpace(*input.Website)
	}
	if input.CountryID != nil {
		data["country_id"] = *input.CountryID
	}
	if input.StateID != nil {
		data["state_id"] = *input.StateID
	}
	if input.CityID != nil {
		data["city_id"] = *input.CityID
	}
	if input.Street != nil {
		data["street"] = strings.TrimSpace(*input.Street)
	}
	if input.ExternalNumber != nil {
		data["external_number"] = strings.TrimSpace(*input.ExternalNumber)
	}
	if input.Sector != nil {
		data["sector"] = strings.TrimSpace(*input.Sector)
	}
	if input.TypeOrganization != nil {
		data["type_organization"] = strings.TrimSpace(*input.TypeOrganization)
	}
	if input.Mission != nil {
		data["mission"] = strings.TrimSpace(*input.Mission)
	}
	if input.Vision != nil {
		data["vision"] = strings.TrimSpace(*input.Vision)
	}
	if input.LinkedinURL != nil {
		data["linkedin_url"] = strings.TrimSpace(*input.LinkedinURL)
	}
	if input.ResponsibleFirstName != nil {
		data["responsible_first_name"] = strings.TrimSpace(*input.ResponsibleFirstName)
	}
	if input.ResponsibleLastName != nil {
		data["responsible_last_name"] = strings.TrimSpace(*input.ResponsibleLastName)
	}
	if input.ResponsiblePhone != nil {
		data["responsible_phone"] = strings.TrimSpace(*input.ResponsiblePhone)
	}
	if input.ResponsibleEmail != nil {
		data["responsible_email"] = strings.ToLower(strings.TrimSpace(*input.ResponsibleEmail))
	}
	if input.ResponsiblePosition != nil {
		data["responsible_position"] = strings.TrimSpace(*input.ResponsiblePosition)
	}
	if input.ResponsibleLinkedin != nil {
		data["responsible_linkedin"] = strings.TrimSpace(*input.ResponsibleLinkedin)
	}

	return data
}
