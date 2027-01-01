package staff

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/utils"
	"strings"
	"time"
)

const (
	RoleAdmin       = "admin"
	RoleManager     = "manager"
	RoleCoordinator = "coordinator"
	RoleCompany     = "company"
	RoleStudent     = "student"
	RoleGraduate    = "graduate"
	RoleExternal    = "external"

	StatusUserEnabled        = "habilitado"
	StatusCompanyPending     = "pendiente"
	StatusCompanyInReview    = "en_revision"
	StatusCompanyCorrections = "correcciones"
	StatusCompanyApproved    = "aprobada"
	StatusCompanyRejected    = "rechazada"
	StatusCompanySuspended   = "suspendida"
	StatusFormActive         = "activo"
	FormTypeGraduation       = "graduation"
	FormContextGraduation    = "graduation"
	MemberRoleOwner          = "owner"

	minPasswordLen    = 6
	maxPasswordLen    = 72
	minGraduationYear = 1950
	maxGraduationYear = 2100
	minSemester       = 1
	maxSemester       = 20

	confirmEmailTokenTTL = 24 * time.Hour

	cacheKeyStaffProfilePrefix = "staff_profile_"
)

type EmbeddingEnqueuer interface {
	EnqueueCandidateEmbedding(ctx context.Context, authID uint64) error
}

type RegisterStaffInput struct {
	Email      string  `json:"email" binding:"required,email,max=150"`
	Password   string  `json:"password" binding:"required,min=6,max=72"`
	Role       string  `json:"role" binding:"required"`
	FirstName  string  `json:"first_name" binding:"required,min=2,max=100"`
	LastName   string  `json:"last_name" binding:"required,min=2,max=100"`
	PositionID uint64  `json:"position_id" binding:"required"`
	CampusID   *uint64 `json:"campus_id,omitempty"`
	Phone      string  `json:"phone" binding:"omitempty,max=20"`
}

type UpdateStaffProfileInput struct {
	FirstName  *string `json:"first_name,omitempty" binding:"omitempty,min=2,max=100"`
	LastName   *string `json:"last_name,omitempty" binding:"omitempty,min=2,max=100"`
	PositionID *uint64 `json:"position_id,omitempty"`
	CampusID   *uint64 `json:"campus_id,omitempty"`
	Phone      *string `json:"phone,omitempty" binding:"omitempty,max=20"`
}

type UpdateUserStatusInput struct {
	StatusName string `json:"status_name" binding:"required"`
}

type AdminUpdatePasswordInput struct {
	NewPassword string `json:"new_password" binding:"required,min=6,max=72"`
}

type AdminUpdateEmailInput struct {
	NewEmail string `json:"new_email" binding:"required,email,max=150"`
}

type RegisterCompanyByStaffInput struct {
	Email                string  `json:"email" binding:"required,email,max=150"`
	Password             string  `json:"password" binding:"required,min=6,max=72"`
	CommercialName       string  `json:"commercial_name" binding:"required,min=2,max=100"`
	LegalName            string  `json:"legal_name" binding:"required,min=2,max=100"`
	TaxID                *string `json:"tax_id,omitempty" binding:"omitempty,max=30"`
	Description          string  `json:"description"`
	Phone                string  `json:"phone" binding:"omitempty,max=20"`
	CompanyEmail         string  `json:"company_email" binding:"omitempty,email,max=100"`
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
	ApprovalComment      string  `json:"approval_comment,omitempty"`
}

type UpdateCompanyByStaffInput struct {
	CommercialName       *string `json:"commercial_name,omitempty" binding:"omitempty,min=2,max=100"`
	LegalName            *string `json:"legal_name,omitempty" binding:"omitempty,min=2,max=100"`
	TaxID                *string `json:"tax_id,omitempty" binding:"omitempty,max=30"`
	Description          *string `json:"description,omitempty"`
	Phone                *string `json:"phone,omitempty" binding:"omitempty,max=20"`
	CompanyEmail         *string `json:"company_email,omitempty" binding:"omitempty,email,max=100"`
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

type NamedItem struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type StaffDetailResponse struct {
	ID          uint64     `json:"id"`
	AuthID      uint64     `json:"auth_id"`
	Email       string     `json:"email"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	Phone       string     `json:"phone,omitempty"`
	AvatarSlug  string     `json:"-"`
	AvatarURL   string     `json:"avatar_url" gorm:"-"`
	RoleRaw     []byte     `json:"-"`
	Role        *NamedItem `json:"role" gorm:"-"`
	StatusRaw   []byte     `json:"-"`
	Status      *NamedItem `json:"status" gorm:"-"`
	PositionRaw []byte     `json:"-"`
	Position    *NamedItem `json:"position" gorm:"-"`
	CampusRaw   []byte     `json:"-"`
	Campus      *NamedItem `json:"campus" gorm:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type RegisteredCompanyResponse struct {
	CompanyID      uint64 `json:"company_id"`
	AuthID         uint64 `json:"auth_id"`
	Email          string `json:"email"`
	CommercialName string `json:"commercial_name"`
	LegalName      string `json:"legal_name"`
	Status         string `json:"status"`
}

type CompanyListItem struct {
	ID             uint64     `json:"id"`
	CommercialName string     `json:"commercial_name"`
	LegalName      string     `json:"legal_name"`
	TaxID          *string    `json:"tax_id,omitempty"`
	Email          string     `json:"email,omitempty"`
	Sector         string     `json:"sector,omitempty"`
	StatusID       uint64     `json:"status_id"`
	StatusName     string     `json:"status_name"`
	LogoSlug       string     `json:"-"`
	LogoURL        string     `json:"logo_url,omitempty" gorm:"-"`
	ReviewedAt     *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type PaginatedCompanies struct {
	Data     []CompanyListItem `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type CompanyDetailResponse struct {
	ID                   uint64     `json:"id"`
	CreatedByID          uint64     `json:"created_by_id"`
	CreatedByEmail       string     `json:"created_by_email,omitempty"`
	StatusRaw            []byte     `json:"-"`
	Status               *NamedItem `json:"status,omitempty" gorm:"-"`
	ReviewedByID         *uint64    `json:"reviewed_by_id,omitempty"`
	ReviewedByName       string     `json:"reviewed_by_name,omitempty"`
	ReviewedAt           *time.Time `json:"reviewed_at,omitempty"`
	ReviewNotes          string     `json:"review_notes,omitempty"`
	CommercialName       string     `json:"commercial_name"`
	LegalName            string     `json:"legal_name"`
	TaxID                *string    `json:"tax_id,omitempty"`
	Description          string     `json:"description,omitempty"`
	Phone                string     `json:"phone,omitempty"`
	Email                string     `json:"email,omitempty"`
	Website              string     `json:"website,omitempty"`
	LogoSlug             string     `json:"-"`
	LogoURL              string     `json:"logo_url,omitempty" gorm:"-"`
	CountryID            *uint64    `json:"country_id,omitempty"`
	CountryName          string     `json:"country_name,omitempty"`
	StateID              *uint64    `json:"state_id,omitempty"`
	StateName            string     `json:"state_name,omitempty"`
	CityID               *uint64    `json:"city_id,omitempty"`
	CityName             string     `json:"city_name,omitempty"`
	Street               string     `json:"street,omitempty"`
	ExternalNumber       string     `json:"external_number,omitempty"`
	Sector               string     `json:"sector,omitempty"`
	TypeOrganization     string     `json:"type_organization,omitempty"`
	Mission              string     `json:"mission,omitempty"`
	Vision               string     `json:"vision,omitempty"`
	LinkedinURL          string     `json:"linkedin_url,omitempty"`
	ResponsibleFirstName string     `json:"responsible_first_name,omitempty"`
	ResponsibleLastName  string     `json:"responsible_last_name,omitempty"`
	ResponsiblePhone     string     `json:"responsible_phone,omitempty"`
	ResponsibleEmail     string     `json:"responsible_email,omitempty"`
	ResponsiblePosition  string     `json:"responsible_position,omitempty"`
	ResponsibleLinkedin  string     `json:"responsible_linkedin,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type ReviewCompanyInput struct {
	StatusName string `json:"status_name" binding:"required"`
	Comment    string `json:"comment"`
}

type CompanyApprovalLogItem struct {
	ID              uint64    `json:"id"`
	CompanyID       uint64    `json:"company_id"`
	FromStatusName  string    `json:"from_status_name,omitempty"`
	ToStatusName    string    `json:"to_status_name"`
	ReviewedByEmail string    `json:"reviewed_by_email"`
	ReviewedByName  string    `json:"reviewed_by_name,omitempty"`
	Comment         string    `json:"comment,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type PaginatedApprovalLogs struct {
	Data     []CompanyApprovalLogItem `json:"data"`
	Paginate models.Pagination        `json:"paginate"`
}

type CandidateAcademicInput struct {
	CampusID       uint64  `json:"campus_id" binding:"required"`
	FacultyID      uint64  `json:"faculty_id" binding:"required"`
	CareerID       uint64  `json:"career_id" binding:"required"`
	KeyUnique      string  `json:"key_unique" binding:"required,max=20"`
	Semester       *uint8  `json:"semester,omitempty"`
	GraduationYear *uint16 `json:"graduation_year,omitempty"`
}

type ChangeCandidateTypeInput struct {
	TargetType     string                  `json:"target_type" binding:"required"`
	GraduationYear *uint16                 `json:"graduation_year,omitempty"`
	Semester       *uint8                  `json:"semester,omitempty"`
	Notes          string                  `json:"notes" binding:"omitempty,max=1000"`
	Academic       *CandidateAcademicInput `json:"academic,omitempty"`
}

type CandidateAcademicDetail struct {
	ID             uint64  `json:"id"`
	CampusID       uint64  `json:"campus_id"`
	CampusName     string  `json:"campus_name"`
	FacultyID      uint64  `json:"faculty_id"`
	FacultyName    string  `json:"faculty_name"`
	CareerID       uint64  `json:"career_id"`
	CareerName     string  `json:"career_name"`
	KeyUnique      string  `json:"key_unique"`
	Semester       *uint8  `json:"semester,omitempty"`
	GraduationYear *uint16 `json:"graduation_year,omitempty"`
}

type CandidateListItem struct {
	AuthID             uint64    `json:"auth_id"`
	CandidateProfileID uint64    `json:"candidate_profile_id"`
	Email              string    `json:"email"`
	FullProfile        bool      `json:"full_profile"`
	CandidateType      string    `json:"candidate_type"`
	FirstName          string    `json:"first_name,omitempty"`
	LastName           string    `json:"last_name,omitempty"`
	KeyUnique          string    `json:"key_unique,omitempty"`
	CareerName         string    `json:"career_name,omitempty"`
	Semester           *uint8    `json:"semester,omitempty"`
	GraduationYear     *uint16   `json:"graduation_year,omitempty"`
	StatusID           uint64    `json:"status_id"`
	StatusName         string    `json:"status_name"`
	AvatarSlug         string    `json:"-"`
	AvatarURL          string    `json:"avatar_url,omitempty" gorm:"-"`
	CreatedAt          time.Time `json:"created_at"`
}

type PaginatedCandidates struct {
	Data     []CandidateListItem `json:"data"`
	Paginate models.Pagination   `json:"paginate"`
}

type CandidateDetailResponse struct {
	AuthID              uint64                   `json:"auth_id"`
	CandidateProfileID  uint64                   `json:"candidate_profile_id"`
	Email               string                   `json:"email"`
	FullProfile         bool                     `json:"full_profile"`
	EmailConfirmed      bool                     `json:"email_confirmed"`
	CandidateType       string                   `json:"candidate_type"`
	FirstName           string                   `json:"first_name,omitempty"`
	LastName            string                   `json:"last_name,omitempty"`
	Curp                *string                  `json:"curp,omitempty"`
	ImmigrationNumber   *string                  `json:"immigration_number,omitempty"`
	Phone               string                   `json:"phone,omitempty"`
	CellPhone           string                   `json:"cell_phone,omitempty"`
	Sex                 string                   `json:"sex,omitempty"`
	BirthDate           *time.Time               `json:"birth_date,omitempty"`
	Description         string                   `json:"description,omitempty"`
	LinkedinURL         string                   `json:"linkedin_url,omitempty"`
	CountryID           *uint64                  `json:"country_id,omitempty"`
	CountryName         string                   `json:"country_name,omitempty"`
	StateID             *uint64                  `json:"state_id,omitempty"`
	StateName           string                   `json:"state_name,omitempty"`
	CityID              *uint64                  `json:"city_id,omitempty"`
	CityName            string                   `json:"city_name,omitempty"`
	AvatarSlug          string                   `json:"-"`
	AvatarURL           string                   `json:"avatar_url,omitempty" gorm:"-"`
	CurriculumVitaeSlug string                   `json:"-" gorm:"column:cv_slug"`
	CurriculumVitaeURL  string                   `json:"curriculum_vitae_url,omitempty" gorm:"-"`
	StatusRaw           []byte                   `json:"-"`
	Status              *NamedItem               `json:"status,omitempty" gorm:"-"`
	AcademicRaw         []byte                   `json:"-"`
	AcademicProfile     *CandidateAcademicDetail `json:"academic_profile,omitempty" gorm:"-"`
	CreatedAt           time.Time                `json:"created_at"`
	UpdatedAt           time.Time                `json:"updated_at"`
}

type CompanyNotificationContact struct {
	Email          string `gorm:"column:email"`
	CommercialName string `gorm:"column:commercial_name"`
}

type CandidateTypeTargetInfo struct {
	AuthID             uint64 `gorm:"column:auth_id"`
	Email              string `gorm:"column:email"`
	RoleName           string `gorm:"column:role_name"`
	FullProfile        bool   `gorm:"column:full_profile"`
	CandidateProfileID uint64 `gorm:"column:candidate_profile_id"`
	CandidateType      string `gorm:"column:candidate_type"`
	FirstName          string `gorm:"column:first_name"`
	LastName           string `gorm:"column:last_name"`
	HasAcademicProfile bool   `gorm:"column:has_academic_profile"`
}

type CandidateTypeLogItem struct {
	ID             uint64    `json:"id"`
	AuthID         uint64    `json:"auth_id"`
	FromType       string    `json:"from_type"`
	ToType         string    `json:"to_type"`
	ChangedByID    uint64    `json:"changed_by_id"`
	ChangedByEmail string    `json:"changed_by_email"`
	ChangedByName  string    `json:"changed_by_name,omitempty"`
	GraduationYear *uint16   `json:"graduation_year,omitempty"`
	Semester       *uint8    `json:"semester,omitempty"`
	Notes          string    `json:"notes,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaginatedCandidateTypeLogs struct {
	Data     []CandidateTypeLogItem `json:"data"`
	Paginate models.Pagination      `json:"paginate"`
}

type LoginLogFilter struct {
	Role     string
	Platform string
	Success  *bool
	AuthID   uint64
	Search   string
	From     *time.Time
	To       *time.Time
}

type LoginLogItem struct {
	ID            uint64    `json:"id" gorm:"column:id"`
	AuthID        *uint64   `json:"auth_id,omitempty" gorm:"column:auth_id"`
	Email         string    `json:"email" gorm:"column:email"`
	RoleName      string    `json:"role_name,omitempty" gorm:"column:role_name"`
	Platform      string    `json:"platform" gorm:"column:platform"`
	IPAddress     string    `json:"ip_address,omitempty" gorm:"column:ip_address"`
	UserAgent     string    `json:"user_agent,omitempty" gorm:"column:user_agent"`
	Success       bool      `json:"success" gorm:"column:success"`
	FailureReason string    `json:"failure_reason,omitempty" gorm:"column:failure_reason"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at"`
}

type PaginatedLoginLogs struct {
	Data     []LoginLogItem    `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAuthRoleByID(ctx context.Context, authID uint64) (string, error)
	GetAuthEmailByID(ctx context.Context, authID uint64) (string, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	GetRoleIDByName(ctx context.Context, name string) (uint64, error)
	GetStatusUserIDByName(ctx context.Context, name string) (uint64, error)
	GetStatusCompanyIDByName(ctx context.Context, name string) (uint64, error)
	GetByAuthID(ctx context.Context, authID uint64) (*StaffDetailResponse, error)
	ListStaff(ctx context.Context) ([]StaffDetailResponse, error)
	CreateAuth(ctx context.Context, auth *models.Auth) error
	CreateStaffProfile(ctx context.Context, profile *models.StaffProfile) error
	UpdateStaffProfile(ctx context.Context, authID uint64, data map[string]any) error
	UpdateUserStatus(ctx context.Context, targetAuthID uint64, statusUserID uint64) error
	UpdateUserPassword(ctx context.Context, targetAuthID uint64, passwordHash string) error
	UpdateUserEmailUnconfirmed(ctx context.Context, targetAuthID uint64, newEmail string) error
	CreateFile(ctx context.Context, file *models.File) error
	UpdateAvatarID(ctx context.Context, authID uint64, fileID uint64) error
	CreateCompany(ctx context.Context, company *models.Company) error
	UpdateCompany(ctx context.Context, companyID uint64, data map[string]any) error
	CreateCompanyMember(ctx context.Context, member *models.CompanyMember) error
	CreateCompanyApprovalLog(ctx context.Context, logEntry *models.CompanyApprovalLog) error
	ListCompanies(ctx context.Context, statusID uint64, search string, offset int, limit int) ([]CompanyListItem, int64, error)
	GetCompanyByID(ctx context.Context, companyID uint64) (*CompanyDetailResponse, error)
	GetCompanyCurrentStatus(ctx context.Context, companyID uint64) (uint64, error)
	UpdateCompanyReview(ctx context.Context, companyID uint64, statusCompanyID uint64, reviewedByID uint64, reviewNotes string) error
	GetCompanyMemberAuthIDs(ctx context.Context, companyID uint64) ([]uint64, error)
	GetCompanyMemberEmails(ctx context.Context, companyID uint64) ([]string, error)
	GetCompanyNotificationContact(ctx context.Context, companyID uint64) (string, string, error)
	ListCompanyApprovalLogs(ctx context.Context, companyID uint64, offset int, limit int) ([]CompanyApprovalLogItem, int64, error)
	ListCandidates(ctx context.Context, candidateType string, statusID uint64, search string, offset int, limit int) ([]CandidateListItem, int64, error)
	GetCandidateByAuthID(ctx context.Context, targetAuthID uint64) (*CandidateDetailResponse, error)
	GetCandidateTypeTargetInfo(ctx context.Context, targetAuthID uint64) (*CandidateTypeTargetInfo, error)
	UpdateUserRole(ctx context.Context, targetAuthID uint64, roleID uint64) error
	UpdateCandidateType(ctx context.Context, candidateProfileID uint64, candidateType string) error
	CreateAcademicProfile(ctx context.Context, academic *models.AcademicProfile) error
	UpdateAcademicProfileByCandidateID(ctx context.Context, candidateProfileID uint64, data map[string]any) error
	CreateCandidateTypeLog(ctx context.Context, logEntry *models.CandidateTypeLog) error
	ListCandidateTypeLogs(ctx context.Context, targetAuthID uint64, offset int, limit int) ([]CandidateTypeLogItem, int64, error)
	GetActiveGraduationFormIDs(ctx context.Context) ([]uint64, error)
	ExistsFormAssignment(ctx context.Context, formID uint64, authID uint64) (bool, error)
	CreateFormAssignment(ctx context.Context, assignment *models.FormAssignment) error
	ListLoginLogs(ctx context.Context, filter LoginLogFilter, offset int, limit int) ([]LoginLogItem, int64, error)
}

type Service interface {
	RegisterStaff(ctx context.Context, actorAuthID uint64, input RegisterStaffInput) (*StaffDetailResponse, error)
	ListStaff(ctx context.Context, actorAuthID uint64) ([]StaffDetailResponse, error)
	GetByAuthID(ctx context.Context, authID uint64) (*StaffDetailResponse, error)
	UpdateMyProfile(ctx context.Context, authID uint64, input UpdateStaffProfileInput) error
	UploadAvatar(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error
	UpdateUserStatus(ctx context.Context, actorAuthID uint64, targetAuthID uint64, statusName string) error
	UpdateUserPassword(ctx context.Context, actorAuthID uint64, targetAuthID uint64, input AdminUpdatePasswordInput) error
	UpdateUserEmail(ctx context.Context, actorAuthID uint64, targetAuthID uint64, input AdminUpdateEmailInput) error
	RegisterCompany(ctx context.Context, actorAuthID uint64, input RegisterCompanyByStaffInput) (*RegisteredCompanyResponse, error)
	UpdateCompany(ctx context.Context, actorAuthID uint64, companyID uint64, input UpdateCompanyByStaffInput) error
	ListCompanies(ctx context.Context, actorAuthID uint64, statusID uint64, search string, page int, pageSize int) (*PaginatedCompanies, error)
	GetCompanyByID(ctx context.Context, actorAuthID uint64, companyID uint64) (*CompanyDetailResponse, error)
	ReviewCompany(ctx context.Context, actorAuthID uint64, companyID uint64, input ReviewCompanyInput) error
	ListCompanyApprovalLogs(ctx context.Context, actorAuthID uint64, companyID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error)
	ListCandidates(ctx context.Context, actorAuthID uint64, candidateType string, statusID uint64, search string, page int, pageSize int) (*PaginatedCandidates, error)
	GetCandidateByAuthID(ctx context.Context, actorAuthID uint64, targetAuthID uint64) (*CandidateDetailResponse, error)
	ChangeCandidateType(ctx context.Context, actorAuthID uint64, targetAuthID uint64, input ChangeCandidateTypeInput) (*CandidateDetailResponse, error)
	ListCandidateTypeLogs(ctx context.Context, actorAuthID uint64, targetAuthID uint64, page int, pageSize int) (*PaginatedCandidateTypeLogs, error)
	ListLoginLogs(ctx context.Context, actorAuthID uint64, filter LoginLogFilter, page int, pageSize int) (*PaginatedLoginLogs, error)
}

func IsStaffManagerRole(role string) bool {
	normalized := strings.ToLower(strings.TrimSpace(role))
	return normalized == RoleAdmin || normalized == RoleManager
}

func IsAnyStaffRole(role string) bool {
	normalized := strings.ToLower(strings.TrimSpace(role))
	return normalized == RoleAdmin || normalized == RoleManager || normalized == RoleCoordinator
}

func IsInternalAssignableRole(role string) bool {
	return IsAnyStaffRole(role)
}

func CanAssignInternalRole(actorRole string, targetRole string) bool {
	if !IsInternalAssignableRole(targetRole) {
		return false
	}
	return CanManageUserAccount(actorRole, targetRole)
}

func RoleHierarchyRank(role string) int {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleAdmin:
		return 4
	case RoleManager:
		return 3
	case RoleCoordinator:
		return 2
	case RoleCompany, "student", "graduate", "external":
		return 1
	default:
		return 0
	}
}

func CanManageUserAccount(actorRole string, targetRole string) bool {
	actor := strings.ToLower(strings.TrimSpace(actorRole))
	target := strings.ToLower(strings.TrimSpace(targetRole))
	if target == "" {
		return false
	}
	if actor == RoleAdmin {
		return true
	}
	actorRank := RoleHierarchyRank(actor)
	targetRank := RoleHierarchyRank(target)
	return actorRank >= 2 && targetRank > 0 && actorRank > targetRank
}

func ValidateEmail(email string) (string, error) {
	normalized := NormalizeEmail(email)
	if normalized == "" || !utils.EmailRegex.MatchString(normalized) {
		return "", errorsx.BadRequest("Correo electrónico inválido")
	}
	return normalized, nil
}

func ValidatePassword(password string) error {
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return errorsx.BadRequest("La contraseña debe tener entre 6 y 72 caracteres")
	}
	return nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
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

func ValidateEmailAndPassword(email string, password string) (string, error) {
	normalized := NormalizeEmail(email)
	if normalized == "" || !utils.EmailRegex.MatchString(normalized) {
		return "", errorsx.BadRequest("Correo electrónico inválido")
	}
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return "", errorsx.BadRequest("La contraseña debe tener entre 6 y 72 caracteres")
	}
	return normalized, nil
}

func NewStaffAuth(email string, passwordHash string, roleID uint64, statusUserID uint64) (*models.Auth, error) {
	normalized := NormalizeEmail(email)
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

func NewStaffProfile(authID uint64, input RegisterStaffInput) (*models.StaffProfile, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	firstName := strings.TrimSpace(input.FirstName)
	if len(firstName) < 2 || len(firstName) > 100 {
		return nil, errorsx.BadRequest("El nombre debe tener entre 2 y 100 caracteres")
	}

	lastName := strings.TrimSpace(input.LastName)
	if len(lastName) < 2 || len(lastName) > 100 {
		return nil, errorsx.BadRequest("El apellido debe tener entre 2 y 100 caracteres")
	}

	if input.PositionID == 0 {
		return nil, errorsx.BadRequest("El puesto es obligatorio")
	}

	return &models.StaffProfile{
		AuthID:     authID,
		FirstName:  firstName,
		LastName:   lastName,
		PositionID: input.PositionID,
		CampusID:   input.CampusID,
		Phone:      strings.TrimSpace(input.Phone),
	}, nil
}

func NewCompanyAuth(email string, passwordHash string, roleID uint64, statusUserID uint64) (*models.Auth, error) {
	entity, err := NewStaffAuth(email, passwordHash, roleID, statusUserID)
	if err != nil {
		return nil, err
	}
	entity.EmailConfirmed = false
	return entity, nil
}

func BuildCompanyUpdateData(input UpdateCompanyByStaffInput) map[string]any {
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
	if input.CompanyEmail != nil {
		data["email"] = NormalizeEmail(*input.CompanyEmail)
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
		data["responsible_email"] = NormalizeEmail(*input.ResponsibleEmail)
	}
	if input.ResponsiblePosition != nil {
		data["responsible_position"] = strings.TrimSpace(*input.ResponsiblePosition)
	}
	if input.ResponsibleLinkedin != nil {
		data["responsible_linkedin"] = strings.TrimSpace(*input.ResponsibleLinkedin)
	}
	return data
}

func NewAdminCompany(companyOwnerAuthID uint64, reviewedByID uint64, statusCompanyID uint64, input RegisterCompanyByStaffInput) (*models.Company, error) {
	if companyOwnerAuthID == 0 || reviewedByID == 0 || statusCompanyID == 0 {
		return nil, errorsx.BadRequest("Datos de referencia de empresa inválidos")
	}

	commercialName := strings.TrimSpace(input.CommercialName)
	if len(commercialName) < 2 || len(commercialName) > 100 {
		return nil, errorsx.BadRequest("El nombre comercial debe tener entre 2 y 100 caracteres")
	}

	legalName := strings.TrimSpace(input.LegalName)
	if len(legalName) < 2 || len(legalName) > 100 {
		return nil, errorsx.BadRequest("La razón social debe tener entre 2 y 100 caracteres")
	}

	now := time.Now()
	companyEmail := NormalizeEmail(input.CompanyEmail)
	if companyEmail == "" {
		companyEmail = NormalizeEmail(input.Email)
	}

	return &models.Company{
		CreatedByID:          companyOwnerAuthID,
		StatusCompanyID:      statusCompanyID,
		ReviewedByID:         &reviewedByID,
		ReviewedAt:           &now,
		ReviewNotes:          strings.TrimSpace(input.ApprovalComment),
		CommercialName:       commercialName,
		LegalName:            legalName,
		TaxID:                NormalizeOptionalString(input.TaxID),
		Description:          strings.TrimSpace(input.Description),
		Phone:                strings.TrimSpace(input.Phone),
		Email:                companyEmail,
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
		ResponsibleEmail:     NormalizeEmail(input.ResponsibleEmail),
		ResponsiblePosition:  strings.TrimSpace(input.ResponsiblePosition),
		ResponsibleLinkedin:  strings.TrimSpace(input.ResponsibleLinkedin),
	}, nil
}

func NewCompanyMember(companyID uint64, authID uint64, role string) (*models.CompanyMember, error) {
	if companyID == 0 || authID == 0 {
		return nil, errorsx.BadRequest("Empresa y usuario son obligatorios")
	}

	return &models.CompanyMember{
		CompanyID: companyID,
		AuthID:    authID,
		Role:      strings.ToLower(strings.TrimSpace(role)),
		Active:    true,
	}, nil
}

func NewCompanyApprovalLog(companyID uint64, toStatusID uint64, reviewedByID uint64, comment string) (*models.CompanyApprovalLog, error) {
	return NewCompanyApprovalLogWithFrom(companyID, nil, toStatusID, reviewedByID, comment)
}

func NewCompanyApprovalLogWithFrom(companyID uint64, fromStatusID *uint64, toStatusID uint64, reviewedByID uint64, comment string) (*models.CompanyApprovalLog, error) {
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

func IsReviewableCompanyStatus(statusName string) bool {
	switch strings.ToLower(strings.TrimSpace(statusName)) {
	case StatusCompanyInReview, StatusCompanyCorrections, StatusCompanyApproved, StatusCompanyRejected, StatusCompanySuspended:
		return true
	default:
		return false
	}
}

func RequiresReviewComment(statusName string) bool {
	switch strings.ToLower(strings.TrimSpace(statusName)) {
	case StatusCompanyCorrections, StatusCompanyRejected, StatusCompanySuspended:
		return true
	default:
		return false
	}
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
		IsPublic: true,
	}, nil
}

func BuildStaffUpdateData(input UpdateStaffProfileInput) map[string]any {
	data := make(map[string]any)

	if input.FirstName != nil && strings.TrimSpace(*input.FirstName) != "" {
		data["first_name"] = strings.TrimSpace(*input.FirstName)
	}
	if input.LastName != nil && strings.TrimSpace(*input.LastName) != "" {
		data["last_name"] = strings.TrimSpace(*input.LastName)
	}
	if input.PositionID != nil && *input.PositionID != 0 {
		data["position_id"] = *input.PositionID
	}
	if input.CampusID != nil {
		data["campus_id"] = *input.CampusID
	}
	if input.Phone != nil {
		data["phone"] = strings.TrimSpace(*input.Phone)
	}

	return data
}

func IsCandidateRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleStudent, RoleGraduate, RoleExternal:
		return true
	default:
		return false
	}
}

func RequiresAcademicProfile(candidateType string) bool {
	normalized := strings.ToLower(strings.TrimSpace(candidateType))
	return normalized == RoleStudent || normalized == RoleGraduate
}

func CandidateTypeLabel(candidateType string) string {
	switch strings.ToLower(strings.TrimSpace(candidateType)) {
	case RoleStudent:
		return "Estudiante"
	case RoleGraduate:
		return "Egresado"
	case RoleExternal:
		return "Externo"
	default:
		return candidateType
	}
}

func CanModifyCandidateType(actorRole string, targetRole string, targetEmail string) error {
	normalizedActor := strings.ToLower(strings.TrimSpace(actorRole))
	normalizedTarget := strings.ToLower(strings.TrimSpace(targetRole))

	if !IsAnyStaffRole(normalizedActor) {
		return errorsx.Forbidden("No tienes permisos para administrar el tipo de candidato")
	}
	if !IsCandidateRole(normalizedTarget) {
		return errorsx.BadRequest("La cuenta objetivo no corresponde a un candidato")
	}
	if !CanManageUserAccount(normalizedActor, normalizedTarget) {
		return errorsx.Forbidden("No tienes nivel de acceso suficiente para modificar esta cuenta")
	}
	if utils.IsDemoEmail(targetEmail) && normalizedActor != RoleAdmin {
		return errorsx.Forbidden("Las cuentas de demostración solo pueden ser modificadas por un administrador")
	}

	return nil
}

func ValidateCandidateTypeTransition(currentType string, hasAcademicProfile bool, input ChangeCandidateTypeInput) (string, *uint16, *uint8, error) {
	normalizedCurrent := strings.ToLower(strings.TrimSpace(currentType))
	targetType := strings.ToLower(strings.TrimSpace(input.TargetType))

	if !IsCandidateRole(targetType) {
		return "", nil, nil, errorsx.BadRequest("Tipo de candidato inválido; permitidos: student, graduate, external")
	}
	if normalizedCurrent == targetType {
		return "", nil, nil, errorsx.BadRequest("El candidato ya tiene el tipo indicado")
	}

	effectiveGraduationYear := input.GraduationYear
	if effectiveGraduationYear == nil && input.Academic != nil {
		effectiveGraduationYear = input.Academic.GraduationYear
	}

	effectiveSemester := input.Semester
	if effectiveSemester == nil && input.Academic != nil {
		effectiveSemester = input.Academic.Semester
	}

	if targetType == RoleGraduate {
		if effectiveGraduationYear == nil {
			return "", nil, nil, errorsx.BadRequest("El año de egreso (graduation_year) es obligatorio al cambiar a egresado")
		}
		if *effectiveGraduationYear < minGraduationYear || *effectiveGraduationYear > maxGraduationYear {
			return "", nil, nil, errorsx.BadRequest("El año de egreso está fuera de rango permitido")
		}
		if !hasAcademicProfile && input.Academic == nil {
			return "", nil, nil, errorsx.BadRequest("Se requieren datos académicos para cambiar a egresado cuando el candidato no tiene perfil académico")
		}
		return targetType, effectiveGraduationYear, nil, nil
	}

	if targetType == RoleStudent {
		if effectiveSemester != nil && (*effectiveSemester < minSemester || *effectiveSemester > maxSemester) {
			return "", nil, nil, errorsx.BadRequest("El semestre debe estar entre 1 y 20")
		}
		if !hasAcademicProfile && input.Academic == nil {
			return "", nil, nil, errorsx.BadRequest("Se requieren datos académicos para cambiar a estudiante cuando el candidato no tiene perfil académico")
		}
		return targetType, nil, effectiveSemester, nil
	}

	return targetType, nil, nil, nil
}

func NewCandidateAcademicProfile(candidateProfileID uint64, input *CandidateAcademicInput, graduationYear *uint16, semester *uint8) (*models.AcademicProfile, error) {
	if candidateProfileID == 0 {
		return nil, errorsx.BadRequest("ID de perfil de candidato inválido")
	}
	if input == nil {
		return nil, errorsx.BadRequest("Los datos académicos son obligatorios")
	}
	if input.CampusID == 0 || input.FacultyID == 0 || input.CareerID == 0 {
		return nil, errorsx.BadRequest("Campus, facultad y carrera son obligatorios")
	}

	keyUnique := strings.TrimSpace(input.KeyUnique)
	if keyUnique == "" || len(keyUnique) > 20 {
		return nil, errorsx.BadRequest("La clave única académica es obligatoria y debe tener máximo 20 caracteres")
	}

	return &models.AcademicProfile{
		CandidateProfileID: candidateProfileID,
		CampusID:           input.CampusID,
		FacultyID:          input.FacultyID,
		CareerID:           input.CareerID,
		KeyUnique:          keyUnique,
		Semester:           semester,
		GraduationYear:     graduationYear,
	}, nil
}

func NewCandidateTypeLog(authID uint64, fromType string, toType string, changedByID uint64, graduationYear *uint16, semester *uint8, notes string) (*models.CandidateTypeLog, error) {
	if authID == 0 || changedByID == 0 {
		return nil, errorsx.BadRequest("Datos de bitácora de cambio de tipo inválidos")
	}

	normalizedFrom := strings.ToLower(strings.TrimSpace(fromType))
	normalizedTo := strings.ToLower(strings.TrimSpace(toType))
	if !IsCandidateRole(normalizedFrom) || !IsCandidateRole(normalizedTo) {
		return nil, errorsx.BadRequest("Tipos de candidato inválidos para la bitácora")
	}

	return &models.CandidateTypeLog{
		AuthID:         authID,
		FromType:       normalizedFrom,
		ToType:         normalizedTo,
		ChangedByID:    changedByID,
		GraduationYear: graduationYear,
		Semester:       semester,
		Notes:          strings.TrimSpace(notes),
	}, nil
}

func NewGraduationFormAssignment(formID uint64, authID uint64, assignedByID uint64, contextID uint64) (*models.FormAssignment, error) {
	if formID == 0 || authID == 0 || assignedByID == 0 {
		return nil, errorsx.BadRequest("Datos de asignación de formulario inválidos")
	}

	var ctxID *uint64
	if contextID > 0 {
		idCopy := contextID
		ctxID = &idCopy
	}
	actorCopy := assignedByID

	return &models.FormAssignment{
		FormID:       formID,
		AuthID:       authID,
		AssignedByID: &actorCopy,
		ContextType:  FormContextGraduation,
		ContextID:    ctxID,
	}, nil
}

func IsKnownRoleName(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleAdmin, RoleManager, RoleCoordinator, RoleCompany, RoleStudent, RoleGraduate, RoleExternal:
		return true
	default:
		return false
	}
}

func ParseLoginDateBound(raw string, endOfDay bool) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return &parsed, nil
	}
	if parsed, err := time.ParseInLocation("2006-01-02", trimmed, time.Local); err == nil {
		if endOfDay {
			end := parsed.Add(24*time.Hour - time.Nanosecond)
			return &end, nil
		}
		return &parsed, nil
	}
	return nil, errorsx.BadRequest("Formato de fecha inválido; usa YYYY-MM-DD o RFC3339")
}

func ValidateLoginLogFilter(filter LoginLogFilter) (LoginLogFilter, error) {
	normalized := filter
	normalized.Role = strings.ToLower(strings.TrimSpace(filter.Role))
	normalized.Platform = strings.ToLower(strings.TrimSpace(filter.Platform))
	normalized.Search = strings.TrimSpace(filter.Search)

	if normalized.Role != "" && !IsKnownRoleName(normalized.Role) {
		return LoginLogFilter{}, errorsx.BadRequest("Rol inválido para filtro de inicios de sesión")
	}
	if normalized.Platform != "" && normalized.Platform != "web" && normalized.Platform != "mobile" {
		return LoginLogFilter{}, errorsx.BadRequest("Plataforma inválida; permitidas: web, mobile")
	}
	if normalized.From != nil && normalized.To != nil && normalized.To.Before(*normalized.From) {
		return LoginLogFilter{}, errorsx.BadRequest("La fecha final no puede ser anterior a la fecha inicial")
	}

	return normalized, nil
}
