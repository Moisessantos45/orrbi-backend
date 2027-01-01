package models

import (
	"mime/multipart"
	"time"

	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

type Role struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:100;unique;not null"` // ej. admin, manager, coordinator, company, student, graduate, external

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type StatusUser struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:100;unique;not null"` // ej. habilitado, inhabilitado, pausado, pendiente, en_proceso

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Auth struct {
	ID               uint64         `json:"id" gorm:"primaryKey"`
	RoleID           uint64         `json:"role_id" gorm:"not null;index"`
	StatusUserID     uint64         `json:"status_user_id" gorm:"not null;index"`
	Email            string         `json:"email" gorm:"size:150;uniqueIndex;not null"`
	PasswordHash     string         `json:"-" gorm:"size:255;not null"`
	TwoFactorSecret  string         `json:"-" gorm:"size:255"`
	TwoFactorEnabled bool           `json:"two_factor_enabled" gorm:"default:false"`
	FirstSession     bool           `json:"first_session" gorm:"default:true"`
	FullProfile      bool           `json:"full_profile" gorm:"default:false"`
	EmailConfirmed   bool           `json:"email_confirmed" gorm:"default:false"`
	Token            string         `json:"token,omitempty" gorm:"-"`
	IsDemo           bool           `json:"is_demo" gorm:"-"`
	Agreed           bool           `json:"agreed" gorm:"default:false"`
	CreatedAt        time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`

	Role       Role       `json:"role" gorm:"foreignKey:RoleID"`
	StatusUser StatusUser `json:"status_user" gorm:"foreignKey:StatusUserID"`
}

type File struct {
	ID       uint64 `json:"id" gorm:"primaryKey"`
	Slug     string `json:"slug" gorm:"size:100;uniqueIndex;not null"`
	Path     string `json:"-" gorm:"type:text;not null"`
	MimeType string `json:"mime_type" gorm:"size:100;not null"` // ej. "image/jpeg"
	Size     int64  `json:"size" gorm:"not null"`               // en bytes
	AuthorID uint64 `json:"author_id" gorm:"not null;index"`
	IsPublic bool   `json:"is_public" gorm:"default:false;not null;index"`

	Url string `json:"url" gorm:"-"`

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Author Auth `json:"-" gorm:"foreignKey:AuthorID"`
}

// UploadedFile es un auxiliar para archivos recibidos vía multipart/form-data.
type UploadedFile struct {
	File     *multipart.FileHeader
	Size     int64
	MimeType string
}

type Campus struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Name   string `json:"name" gorm:"size:150;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Faculty struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Name   string `json:"name" gorm:"size:150;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Career struct {
	ID        uint64 `json:"id" gorm:"primaryKey"`
	FacultyID uint64 `json:"faculty_id" gorm:"not null;index;uniqueIndex:idx_career_faculty_name"`
	Name      string `json:"name" gorm:"size:150;not null;uniqueIndex:idx_career_faculty_name"`
	Active    bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Faculty Faculty `json:"-" gorm:"foreignKey:FacultyID"`
}

type Position struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Name   string `json:"name" gorm:"size:150;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Country struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Name   string `json:"name" gorm:"size:100;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type State struct {
	ID        uint64 `json:"id" gorm:"primaryKey"`
	CountryID uint64 `json:"country_id" gorm:"not null;index;uniqueIndex:idx_state_country_name"`
	Name      string `json:"name" gorm:"size:100;not null;uniqueIndex:idx_state_country_name"`
	Active    bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Country Country `json:"-" gorm:"foreignKey:CountryID"`
}

type City struct {
	ID      uint64 `json:"id" gorm:"primaryKey"`
	StateID uint64 `json:"state_id" gorm:"not null;index;uniqueIndex:idx_city_state_name"`
	Name    string `json:"name" gorm:"size:100;not null;uniqueIndex:idx_city_state_name"`
	Active  bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	State State `json:"-" gorm:"foreignKey:StateID"`
}

// StaffProfile unifica el perfil de personal interno de la universidad
// (admin, manager, coordinator, etc.), diferenciado mediante Auth.RoleID.
type StaffProfile struct {
	ID         uint64  `json:"id" gorm:"primaryKey"`
	AuthID     uint64  `json:"auth_id" gorm:"not null;uniqueIndex"`
	FirstName  string  `json:"first_name" gorm:"size:100;not null"`
	LastName   string  `json:"last_name" gorm:"size:100;not null"`
	PositionID uint64  `json:"position_id" gorm:"not null;index"`
	CampusID   *uint64 `json:"campus_id,omitempty" gorm:"index"` // nil si tiene alcance global (ej. admin/manager)
	AvatarID   *uint64 `json:"avatar_id,omitempty" gorm:"index"`
	Phone      string  `json:"phone" gorm:"size:20"`

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Auth     Auth     `json:"-" gorm:"foreignKey:AuthID"`
	Position Position `json:"-" gorm:"foreignKey:PositionID"`
	Campus   *Campus  `json:"-" gorm:"foreignKey:CampusID"`
	Avatar   *File    `json:"-" gorm:"foreignKey:AvatarID"`
}

// CandidateProfile unifica el perfil de estudiantes, egresados y externos.
// CandidateType puede ser: "student", "graduate" o "external".
type CandidateProfile struct {
	ID                uint64     `json:"id" gorm:"primaryKey"`
	AuthID            uint64     `json:"auth_id" gorm:"not null;uniqueIndex"`
	CandidateType     string     `json:"candidate_type" gorm:"size:20;not null;index"`
	AvatarID          *uint64    `json:"avatar_id,omitempty" gorm:"index"`
	CountryID         *uint64    `json:"country_id,omitempty" gorm:"index"`
	StateID           *uint64    `json:"state_id,omitempty" gorm:"index"`
	CityID            *uint64    `json:"city_id,omitempty" gorm:"index"`
	Curp              *string    `json:"curp,omitempty" gorm:"size:18;uniqueIndex"`
	ImmigrationNumber *string    `json:"immigration_number,omitempty" gorm:"size:20;uniqueIndex"`
	FirstName         string     `json:"first_name" gorm:"size:100;not null"`
	LastName          string     `json:"last_name" gorm:"size:100;not null"`
	Phone             string     `json:"phone" gorm:"size:20"`
	CellPhone         string     `json:"cell_phone" gorm:"size:20"`
	Sex               string     `json:"sex" gorm:"size:10"`
	BirthDate         *time.Time `json:"birth_date" gorm:"type:date"`
	Street            string     `json:"street" gorm:"size:255"`
	ExternalNumber    string     `json:"external_number" gorm:"size:20"`
	InternalNumber    string     `json:"internal_number" gorm:"size:20"`
	Description       string     `json:"description" gorm:"type:text"`
	CurriculumVitaeID *uint64    `json:"curriculum_vitae_id,omitempty" gorm:"index"`
	LinkedinURL       string     `json:"linkedin_url" gorm:"size:255"`

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Auth            Auth             `json:"-" gorm:"foreignKey:AuthID"`
	Avatar          *File            `json:"-" gorm:"foreignKey:AvatarID"`
	Country         *Country         `json:"-" gorm:"foreignKey:CountryID"`
	State           *State           `json:"-" gorm:"foreignKey:StateID"`
	City            *City            `json:"-" gorm:"foreignKey:CityID"`
	CurriculumVitae *File            `json:"-" gorm:"foreignKey:CurriculumVitaeID"`
	AcademicProfile *AcademicProfile `json:"-" gorm:"foreignKey:CandidateProfileID"`
}

// AcademicProfile almacena los datos universitarios de estudiantes y egresados.
type AcademicProfile struct {
	ID                 uint64  `json:"id" gorm:"primaryKey"`
	CandidateProfileID uint64  `json:"candidate_profile_id" gorm:"not null;uniqueIndex"`
	CampusID           uint64  `json:"campus_id" gorm:"not null;index"`
	FacultyID          uint64  `json:"faculty_id" gorm:"not null;index"`
	CareerID           uint64  `json:"career_id" gorm:"not null;index"`
	KeyUnique          string  `json:"key_unique" gorm:"size:20;not null;uniqueIndex"`
	Semester           *uint8  `json:"semester,omitempty"`
	GraduationYear     *uint16 `json:"graduation_year,omitempty"`

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Campus  Campus  `json:"-" gorm:"foreignKey:CampusID"`
	Faculty Faculty `json:"-" gorm:"foreignKey:FacultyID"`
	Career  Career  `json:"-" gorm:"foreignKey:CareerID"`
}

type CandidateTypeLog struct {
	ID             uint64    `json:"id" gorm:"primaryKey"`
	AuthID         uint64    `json:"auth_id" gorm:"not null;index"`
	FromType       string    `json:"from_type" gorm:"size:20;not null"`
	ToType         string    `json:"to_type" gorm:"size:20;not null"`
	ChangedByID    uint64    `json:"changed_by_id" gorm:"not null;index"`
	GraduationYear *uint16   `json:"graduation_year,omitempty"`
	Semester       *uint8    `json:"semester,omitempty"`
	Notes          string    `json:"notes" gorm:"type:text"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`

	Auth      Auth `json:"-" gorm:"foreignKey:AuthID"`
	ChangedBy Auth `json:"-" gorm:"foreignKey:ChangedByID"`
}

type Language struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Name   string `json:"name" gorm:"size:100;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserLanguage struct {
	ID         uint64 `json:"id" gorm:"primaryKey"`
	AuthID     uint64 `json:"auth_id" gorm:"not null;index;uniqueIndex:idx_user_language"`
	LanguageID uint64 `json:"language_id" gorm:"not null;index;uniqueIndex:idx_user_language"`
	Level      string `json:"level" gorm:"size:20;not null"`   // ej. A1, B2, C1, Nativo
	LevelRank  uint8  `json:"level_rank" gorm:"not null;index"` // 1=A1, 2=A2, 3=B1, 4=B2, 5=C1, 6=C2, 7=Nativo

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Auth     Auth     `json:"-" gorm:"foreignKey:AuthID"`
	Language Language `json:"-" gorm:"foreignKey:LanguageID"`
}

type Trajectory struct {
	ID          uint64     `json:"id" gorm:"primaryKey"`
	AuthID      uint64     `json:"auth_id" gorm:"not null;index"`
	Title       string     `json:"title" gorm:"size:100;not null"`
	CompanyName string     `json:"company_name" gorm:"size:100;not null"`
	Position    string     `json:"position" gorm:"size:100;not null"`
	Description string     `json:"description" gorm:"type:text"`
	StartDate   time.Time  `json:"start_date" gorm:"type:date;not null"`
	EndDate     *time.Time `json:"end_date" gorm:"type:date"` // nil indica empleo actual

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Auth Auth `json:"-" gorm:"foreignKey:AuthID"`
}

type StatusCompany struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:100;unique;not null"` // ej. pendiente, en_revision, correcciones, aprobada, rechazada, suspendida

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Company struct {
	ID               uint64     `json:"id" gorm:"primaryKey"`
	CreatedByID      uint64     `json:"created_by_id" gorm:"not null;index"`
	StatusCompanyID  uint64     `json:"status_company_id" gorm:"not null;index"`
	ReviewedByID     *uint64    `json:"reviewed_by_id,omitempty" gorm:"index"`
	ReviewedAt       *time.Time `json:"reviewed_at,omitempty" gorm:"type:timestamp"`
	ReviewNotes      string     `json:"review_notes,omitempty" gorm:"type:text"`
	CommercialName   string     `json:"commercial_name" gorm:"size:100;not null"`
	LegalName        string     `json:"legal_name" gorm:"size:100;not null"`
	TaxID            *string    `json:"tax_id,omitempty" gorm:"size:30;uniqueIndex"` // RFC / clave fiscal
	Description      string     `json:"description" gorm:"type:text"`
	Phone            string     `json:"phone" gorm:"size:20"`
	Email            string     `json:"email" gorm:"size:100"`
	Website          string     `json:"website" gorm:"size:100"`
	LogoID           *uint64    `json:"logo_id,omitempty" gorm:"index"`
	CountryID        *uint64    `json:"country_id,omitempty" gorm:"index"`
	StateID          *uint64    `json:"state_id,omitempty" gorm:"index"`
	CityID           *uint64    `json:"city_id,omitempty" gorm:"index"`
	Street           string     `json:"street" gorm:"size:255"`
	ExternalNumber   string     `json:"external_number" gorm:"size:20"`
	Sector           string     `json:"sector" gorm:"size:100"`
	TypeOrganization string     `json:"type_organization" gorm:"size:100"`
	Mission          string     `json:"mission" gorm:"type:text"`
	Vision           string     `json:"vision" gorm:"type:text"`
	LinkedinURL      string     `json:"linkedin_url" gorm:"size:255"`

	ResponsibleFirstName string `json:"responsible_first_name" gorm:"size:100"`
	ResponsibleLastName  string `json:"responsible_last_name" gorm:"size:100"`
	ResponsiblePhone     string `json:"responsible_phone" gorm:"size:20"`
	ResponsibleEmail     string `json:"responsible_email" gorm:"size:100"`
	ResponsiblePosition  string `json:"responsible_position" gorm:"size:100"`
	ResponsibleLinkedin  string `json:"responsible_linkedin" gorm:"size:255"`

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	CreatedBy     Auth                 `json:"-" gorm:"foreignKey:CreatedByID"`
	ReviewedBy    *Auth                `json:"-" gorm:"foreignKey:ReviewedByID"`
	StatusCompany StatusCompany        `json:"-" gorm:"foreignKey:StatusCompanyID"`
	Logo          *File                `json:"-" gorm:"foreignKey:LogoID"`
	Country       *Country             `json:"-" gorm:"foreignKey:CountryID"`
	State         *State               `json:"-" gorm:"foreignKey:StateID"`
	City          *City                `json:"-" gorm:"foreignKey:CityID"`
	Members       []CompanyMember      `json:"-" gorm:"foreignKey:CompanyID"`
	ApprovalLogs  []CompanyApprovalLog `json:"-" gorm:"foreignKey:CompanyID"`
}

// CompanyMember vincula usuarios (RRHH / reclutadores / administradores) con una empresa.
type CompanyMember struct {
	ID        uint64 `json:"id" gorm:"primaryKey"`
	CompanyID uint64 `json:"company_id" gorm:"not null;index;uniqueIndex:idx_company_member"`
	AuthID    uint64 `json:"auth_id" gorm:"not null;index;uniqueIndex:idx_company_member"`
	Role      string `json:"role" gorm:"size:30;not null;default:'recruiter'"` // ej. owner, recruiter
	Active    bool   `json:"active" gorm:"default:true"`

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Company Company `json:"-" gorm:"foreignKey:CompanyID"`
	Auth    Auth    `json:"-" gorm:"foreignKey:AuthID"`
}

// CompanyApprovalLog guarda el historial de seguimiento de aprobación de una empresa.
type CompanyApprovalLog struct {
	ID           uint64  `json:"id" gorm:"primaryKey"`
	CompanyID    uint64  `json:"company_id" gorm:"not null;index"`
	FromStatusID *uint64 `json:"from_status_id,omitempty" gorm:"index"`
	ToStatusID   uint64  `json:"to_status_id" gorm:"not null;index"`
	ReviewedByID uint64  `json:"reviewed_by_id" gorm:"not null;index"`
	Comment      string  `json:"comment" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`

	Company    Company        `json:"-" gorm:"foreignKey:CompanyID"`
	FromStatus *StatusCompany `json:"-" gorm:"foreignKey:FromStatusID"`
	ToStatus   StatusCompany  `json:"-" gorm:"foreignKey:ToStatusID"`
	ReviewedBy Auth           `json:"-" gorm:"foreignKey:ReviewedByID"`
}

type StatusJobOffer struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:100;unique;not null"` // ej. pendiente, en_revision, publicada, rechazada, cerrada

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type JobModality struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Name   string `json:"name" gorm:"size:100;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type JobType struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Name   string `json:"name" gorm:"size:100;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type JobOffer struct {
	ID               uint64     `json:"id" gorm:"primaryKey"`
	AuthID           uint64     `json:"auth_id" gorm:"not null;index"` // reclutador que creó la vacante
	CompanyID        uint64     `json:"company_id" gorm:"not null;index"`
	StatusJobOfferID uint64     `json:"status_job_offer_id" gorm:"not null;index"`
	ReviewedByID     *uint64    `json:"reviewed_by_id,omitempty" gorm:"index"` // staff que aprobó/rechazó la vacante
	ReviewedAt       *time.Time `json:"reviewed_at,omitempty" gorm:"type:timestamp"`
	ReviewNotes      string     `json:"review_notes,omitempty" gorm:"type:text"`
	JobModalityID    uint64     `json:"job_modality_id" gorm:"not null;index"`
	JobTypeID        uint64     `json:"job_type_id" gorm:"not null;index"`
	Title            string     `json:"title" gorm:"size:150;not null"`
	Description      string     `json:"description" gorm:"type:text;not null"`
	SalaryMin        *float64   `json:"salary_min,omitempty" gorm:"type:decimal(10,2)"`
	SalaryMax        *float64   `json:"salary_max,omitempty" gorm:"type:decimal(10,2)"`
	SalaryCurrency   string     `json:"salary_currency" gorm:"size:10;default:'MXN'"`
	SalaryPeriod     string     `json:"salary_period" gorm:"size:20;default:'monthly'"`
	ShowSalary       bool       `json:"show_salary" gorm:"default:true"`
	StartTime        *string    `json:"start_time,omitempty" gorm:"size:5"` // formato "HH:MM", nil si es horario flexible
	EndTime          *string    `json:"end_time,omitempty" gorm:"size:5"`   // formato "HH:MM", nil si es horario flexible
	Vacancies        uint       `json:"vacancies" gorm:"default:1;not null"`
	ForStudents      bool       `json:"for_students" gorm:"default:false;index"`
	ForGraduates     bool       `json:"for_graduates" gorm:"default:false;index"`
	ForExternals     bool       `json:"for_externals" gorm:"default:false;index"`
	Latitude         *float64   `json:"latitude,omitempty" gorm:"type:numeric(9,6)"`
	Longitude        *float64   `json:"longitude,omitempty" gorm:"type:numeric(9,6)"`
	Location         string     `json:"-" gorm:"->:false;<-:false;column:location;type:geography(Point,4326)"`
	Responsibilities string     `json:"responsibilities" gorm:"type:text"`
	SkillsRequired   string     `json:"skills_required" gorm:"type:text"`
	Benefits         string     `json:"benefits" gorm:"type:text"`
	PublicationDate  time.Time  `json:"publication_date" gorm:"type:date;not null"`
	ExpirationDate   time.Time  `json:"expiration_date" gorm:"type:date;not null"`

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Company        Company               `json:"-" gorm:"foreignKey:CompanyID"`
	Auth           Auth                  `json:"-" gorm:"foreignKey:AuthID"`
	ReviewedBy     *Auth                 `json:"-" gorm:"foreignKey:ReviewedByID"`
	StatusJobOffer StatusJobOffer        `json:"-" gorm:"foreignKey:StatusJobOfferID"`
	JobModality    JobModality           `json:"-" gorm:"foreignKey:JobModalityID"`
	JobType        JobType               `json:"-" gorm:"foreignKey:JobTypeID"`
	Languages      []JobOfferLanguage    `json:"-" gorm:"foreignKey:JobOfferID"`
	Skills         []JobOfferSkill       `json:"-" gorm:"foreignKey:JobOfferID"`
	ApprovalLogs   []JobOfferApprovalLog `json:"-" gorm:"foreignKey:JobOfferID"`
}

// JobOfferApprovalLog guarda el historial de seguimiento de aprobación de una vacante.
type JobOfferApprovalLog struct {
	ID           uint64  `json:"id" gorm:"primaryKey"`
	JobOfferID   uint64  `json:"job_offer_id" gorm:"not null;index"`
	FromStatusID *uint64 `json:"from_status_id,omitempty" gorm:"index"`
	ToStatusID   uint64  `json:"to_status_id" gorm:"not null;index"`
	ReviewedByID uint64  `json:"reviewed_by_id" gorm:"not null;index"`
	Comment      string  `json:"comment" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`

	JobOffer   JobOffer        `json:"-" gorm:"foreignKey:JobOfferID"`
	FromStatus *StatusJobOffer `json:"-" gorm:"foreignKey:FromStatusID"`
	ToStatus   StatusJobOffer  `json:"-" gorm:"foreignKey:ToStatusID"`
	ReviewedBy Auth            `json:"-" gorm:"foreignKey:ReviewedByID"`
}

type JobOfferLanguage struct {
	ID           uint64 `json:"id" gorm:"primaryKey"`
	JobOfferID   uint64 `json:"job_offer_id" gorm:"not null;index;uniqueIndex:idx_job_offer_language"`
	LanguageID   uint64 `json:"language_id" gorm:"not null;index;uniqueIndex:idx_job_offer_language"`
	MinLevel     string `json:"min_level" gorm:"size:20;not null"`     // ej. A2, B1, B2, C1
	MinLevelRank uint8  `json:"min_level_rank" gorm:"not null;index"` // 1=A1, 2=A2, 3=B1, 4=B2, 5=C1, 6=C2, 7=Nativo

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	JobOffer JobOffer `json:"-" gorm:"foreignKey:JobOfferID"`
	Language Language `json:"-" gorm:"foreignKey:LanguageID"`
}

type StatusPostulation struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:100;unique;not null"` // ej. pendiente, en_revision, entrevista, aceptada, rechazada

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Postulation struct {
	ID                  uint64     `json:"id" gorm:"primaryKey"`
	AuthID              uint64     `json:"auth_id" gorm:"not null;index;uniqueIndex:idx_postulation_auth_offer"`
	JobOfferID          uint64     `json:"job_offer_id" gorm:"not null;index;uniqueIndex:idx_postulation_auth_offer"`
	StatusPostulationID uint64     `json:"status_postulation_id" gorm:"not null;index"`
	ReviewedByID        *uint64    `json:"reviewed_by_id,omitempty" gorm:"index"` // reclutador de la empresa que revisó la postulación
	CurriculumVitaeID   *uint64    `json:"curriculum_vitae_id,omitempty" gorm:"index"`
	CoverLetter         string     `json:"cover_letter" gorm:"type:text"`
	ReviewNotes         string     `json:"review_notes" gorm:"type:text"`
	RejectReason        string     `json:"reject_reason" gorm:"type:text"`
	Rating              *int       `json:"rating,omitempty" gorm:"type:smallint"`
	AcceptedAt          *time.Time `json:"accepted_at" gorm:"type:timestamp"`
	RejectedAt          *time.Time `json:"rejected_at" gorm:"type:timestamp"`

	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Auth              Auth                   `json:"-" gorm:"foreignKey:AuthID"`
	ReviewedBy        *Auth                  `json:"-" gorm:"foreignKey:ReviewedByID"`
	JobOffer          JobOffer               `json:"-" gorm:"foreignKey:JobOfferID"`
	StatusPostulation StatusPostulation      `json:"-" gorm:"foreignKey:StatusPostulationID"`
	CurriculumVitae   *File                  `json:"-" gorm:"foreignKey:CurriculumVitaeID"`
	StatusLogs        []PostulationStatusLog `json:"-" gorm:"foreignKey:PostulationID"`
}

type PostulationStatusLog struct {
	ID            uint64  `json:"id" gorm:"primaryKey"`
	PostulationID uint64  `json:"postulation_id" gorm:"not null;index"`
	FromStatusID  *uint64 `json:"from_status_id,omitempty" gorm:"index"`
	ToStatusID    uint64  `json:"to_status_id" gorm:"not null;index"`
	ReviewedByID  uint64  `json:"reviewed_by_id" gorm:"not null;index"`
	Comment       string  `json:"comment" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`

	Postulation Postulation        `json:"-" gorm:"foreignKey:PostulationID"`
	FromStatus  *StatusPostulation `json:"-" gorm:"foreignKey:FromStatusID"`
	ToStatus    StatusPostulation  `json:"-" gorm:"foreignKey:ToStatusID"`
	ReviewedBy  Auth               `json:"-" gorm:"foreignKey:ReviewedByID"`
}

type PostulationReview struct {
	ID                 uint64  `json:"id" gorm:"primaryKey"`
	PostulationID      uint64  `json:"postulation_id" gorm:"not null;uniqueIndex"`
	JobOfferID         uint64  `json:"job_offer_id" gorm:"not null;index"`
	CompanyID          uint64  `json:"company_id" gorm:"not null;index"`
	AuthID             uint64  `json:"auth_id" gorm:"not null;index"`
	ClarityRating      uint8   `json:"clarity_rating" gorm:"not null"`
	TransparencyRating uint8   `json:"transparency_rating" gorm:"not null"`
	ResponseTimeRating uint8   `json:"response_time_rating" gorm:"not null"`
	FeedbackRating     uint8   `json:"feedback_rating" gorm:"not null"`
	OverallScore       float64 `json:"overall_score" gorm:"type:decimal(3,2);not null;index"`
	Comment            string  `json:"comment" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Postulation Postulation `json:"-" gorm:"foreignKey:PostulationID"`
	JobOffer    JobOffer    `json:"-" gorm:"foreignKey:JobOfferID"`
	Company     Company     `json:"-" gorm:"foreignKey:CompanyID"`
	Auth        Auth        `json:"-" gorm:"foreignKey:AuthID"`
}

type Skill struct {
	ID       uint64 `json:"id" gorm:"primaryKey"`
	Name     string `json:"name" gorm:"size:100;uniqueIndex;not null"`
	Category string `json:"category" gorm:"size:50;index"`
	Active   bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserSkill struct {
	ID      uint64 `json:"id" gorm:"primaryKey"`
	AuthID  uint64 `json:"auth_id" gorm:"not null;index;uniqueIndex:idx_user_skill"`
	SkillID uint64 `json:"skill_id" gorm:"not null;index;uniqueIndex:idx_user_skill"`
	Level   uint8  `json:"level" gorm:"not null;default:1"` // 1: Básico, 2: Intermedio, 3: Avanzado

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Auth  Auth  `json:"-" gorm:"foreignKey:AuthID"`
	Skill Skill `json:"-" gorm:"foreignKey:SkillID"`
}

type JobOfferSkill struct {
	ID          uint64 `json:"id" gorm:"primaryKey"`
	JobOfferID  uint64 `json:"job_offer_id" gorm:"not null;index;uniqueIndex:idx_job_offer_skill"`
	SkillID     uint64 `json:"skill_id" gorm:"not null;index;uniqueIndex:idx_job_offer_skill"`
	IsMandatory bool   `json:"is_mandatory" gorm:"default:true"` // true = Must-have, false = Nice-to-have

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	JobOffer JobOffer `json:"-" gorm:"foreignKey:JobOfferID"`
	Skill    Skill    `json:"-" gorm:"foreignKey:SkillID"`
}

type CandidateMatch struct {
	AuthID                 uint64           `json:"auth_id" gorm:"primaryKey"`
	PreferredModalityID    *uint64          `json:"preferred_modality_id,omitempty" gorm:"index"`
	PreferredJobTypeID     *uint64          `json:"preferred_job_type_id,omitempty" gorm:"index"`
	ExpectedSalary         *float64         `json:"expected_salary,omitempty" gorm:"type:decimal(10,2);index"`
	ReceiveRecommendations bool             `json:"receive_recommendations" gorm:"default:false;not null;index"`
	ContentHash            string           `json:"-" gorm:"size:64"`
	BaseVector             *pgvector.Vector `json:"-" gorm:"type:vector(384)"`
	InterestVector         *pgvector.Vector `json:"-" gorm:"type:vector(384)"`

	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Auth              Auth         `json:"-" gorm:"foreignKey:AuthID;constraint:OnDelete:CASCADE"`
	PreferredModality *JobModality `json:"-" gorm:"foreignKey:PreferredModalityID"`
	PreferredJobType  *JobType     `json:"-" gorm:"foreignKey:PreferredJobTypeID"`
}

type JobOfferVector struct {
	JobOfferID  uint64           `json:"job_offer_id" gorm:"primaryKey"` // 1:1 directo con JobOffer
	ContentHash string           `json:"-" gorm:"size:64"`
	Embedding   *pgvector.Vector `json:"-" gorm:"type:vector(384)"`

	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	JobOffer JobOffer `json:"-" gorm:"foreignKey:JobOfferID;constraint:OnDelete:CASCADE"`
}

type JobInteraction struct {
	ID         uint64 `json:"id" gorm:"primaryKey"`
	AuthID     uint64 `json:"auth_id" gorm:"not null;index;uniqueIndex:idx_interaction_auth_offer"`
	JobOfferID uint64 `json:"job_offer_id" gorm:"not null;index;uniqueIndex:idx_interaction_auth_offer"`
	Action     string `json:"action" gorm:"size:20;not null;index"` // 'view', 'save', 'dismiss', 'apply'

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Auth     Auth     `json:"-" gorm:"foreignKey:AuthID"`
	JobOffer JobOffer `json:"-" gorm:"foreignKey:JobOfferID"`
}

type JobRecommendationLog struct {
	ID         uint64    `json:"id" gorm:"primaryKey"`
	AuthID     uint64    `json:"auth_id" gorm:"not null;uniqueIndex:idx_rec_log_auth_offer"`
	JobOfferID uint64    `json:"job_offer_id" gorm:"not null;index;uniqueIndex:idx_rec_log_auth_offer"`
	SentAt     time.Time `json:"sent_at" gorm:"autoCreateTime;index"`

	Auth     Auth     `json:"-" gorm:"foreignKey:AuthID;constraint:OnDelete:CASCADE"`
	JobOffer JobOffer `json:"-" gorm:"foreignKey:JobOfferID;constraint:OnDelete:CASCADE"`
}

type StatusForm struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:100;unique;not null"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type FormType struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Code   string `json:"code" gorm:"size:50;uniqueIndex;not null"`
	Name   string `json:"name" gorm:"size:120;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type FormQuestionType struct {
	ID     uint64 `json:"id" gorm:"primaryKey"`
	Code   string `json:"code" gorm:"size:50;uniqueIndex;not null"`
	Name   string `json:"name" gorm:"size:120;unique;not null"`
	Active bool   `json:"active" gorm:"default:true;not null;index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Form struct {
	ID            uint64         `json:"id" gorm:"primaryKey"`
	FormTypeID    uint64         `json:"form_type_id" gorm:"not null;index"`
	StatusFormID  uint64         `json:"status_form_id" gorm:"not null;index"`
	AuthorID      uint64         `json:"author_id" gorm:"not null;index"`
	UpdatedByID   uint64         `json:"updated_by_id" gorm:"not null;index"`
	Title         string         `json:"title" gorm:"size:200;not null"`
	Description   string         `json:"description" gorm:"type:text"`
	ForStudents   bool           `json:"for_students" gorm:"default:false;index"`
	ForGraduates  bool           `json:"for_graduates" gorm:"default:false;index"`
	ForExternals  bool           `json:"for_externals" gorm:"default:false;index"`
	ForCompanies  bool           `json:"for_companies" gorm:"default:false;index"`
	AllowMultiple bool           `json:"allow_multiple" gorm:"default:false"`
	StartsAt      *time.Time     `json:"starts_at,omitempty" gorm:"index"`
	EndsAt        *time.Time     `json:"ends_at,omitempty" gorm:"index"`
	CreatedAt     time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`

	FormType   FormType       `json:"-" gorm:"foreignKey:FormTypeID"`
	StatusForm StatusForm     `json:"-" gorm:"foreignKey:StatusFormID"`
	Author     Auth           `json:"-" gorm:"foreignKey:AuthorID"`
	UpdatedBy  Auth           `json:"-" gorm:"foreignKey:UpdatedByID"`
	Questions  []FormQuestion `json:"-" gorm:"foreignKey:FormID"`
}

type FormQuestion struct {
	ID             uint64    `json:"id" gorm:"primaryKey"`
	FormID         uint64    `json:"form_id" gorm:"not null;index"`
	QuestionTypeID uint64    `json:"question_type_id" gorm:"not null;index"`
	Prompt         string    `json:"prompt" gorm:"type:text;not null"`
	HelpText       string    `json:"help_text,omitempty" gorm:"type:text"`
	IsRequired     bool      `json:"is_required" gorm:"default:true"`
	Order          int       `json:"order" gorm:"default:0"`
	Active         bool      `json:"active" gorm:"default:true;not null;index"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Form         Form                 `json:"-" gorm:"foreignKey:FormID;constraint:OnDelete:CASCADE"`
	QuestionType FormQuestionType     `json:"-" gorm:"foreignKey:QuestionTypeID"`
	Options      []FormQuestionOption `json:"-" gorm:"foreignKey:QuestionID"`
}

type FormQuestionOption struct {
	ID         uint64    `json:"id" gorm:"primaryKey"`
	QuestionID uint64    `json:"question_id" gorm:"not null;index"`
	OptionText string    `json:"option_text" gorm:"type:text;not null"`
	Order      int       `json:"order" gorm:"default:0"`
	Active     bool      `json:"active" gorm:"default:true;not null;index"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Question FormQuestion `json:"-" gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE"`
}

type FormSubmission struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	FormID      uint64    `json:"form_id" gorm:"not null;index"`
	AuthID      uint64    `json:"auth_id" gorm:"not null;index"`
	ContextType string    `json:"context_type,omitempty" gorm:"size:50;index"`
	ContextID   *uint64   `json:"context_id,omitempty" gorm:"index"`
	SubmittedAt time.Time `json:"submitted_at" gorm:"autoCreateTime;index"`

	Form    Form         `json:"-" gorm:"foreignKey:FormID"`
	Auth    Auth         `json:"-" gorm:"foreignKey:AuthID"`
	Answers []FormAnswer `json:"-" gorm:"foreignKey:SubmissionID"`
}

type FormAssignment struct {
	ID           uint64     `json:"id" gorm:"primaryKey"`
	FormID       uint64     `json:"form_id" gorm:"not null;index"`
	AuthID       uint64     `json:"auth_id" gorm:"not null;index"`
	AssignedByID *uint64    `json:"assigned_by_id,omitempty" gorm:"index"`
	ContextType  string     `json:"context_type,omitempty" gorm:"size:50;index"`
	ContextID    *uint64    `json:"context_id,omitempty" gorm:"index"`
	SubmissionID *uint64    `json:"submission_id,omitempty" gorm:"index"`
	CompletedAt  *time.Time `json:"completed_at,omitempty" gorm:"index"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	Form       Form            `json:"-" gorm:"foreignKey:FormID"`
	Auth       Auth            `json:"-" gorm:"foreignKey:AuthID"`
	AssignedBy *Auth           `json:"-" gorm:"foreignKey:AssignedByID"`
	Submission *FormSubmission `json:"-" gorm:"foreignKey:SubmissionID"`
}

type FormAnswer struct {
	ID           uint64     `json:"id" gorm:"primaryKey"`
	SubmissionID uint64     `json:"submission_id" gorm:"not null;index"`
	QuestionID   uint64     `json:"question_id" gorm:"not null;index"`
	OptionID     *uint64    `json:"option_id,omitempty" gorm:"index"`
	TextValue    *string    `json:"text_value,omitempty" gorm:"type:text"`
	NumberValue  *float64   `json:"number_value,omitempty"`
	BoolValue    *bool      `json:"bool_value,omitempty"`
	DateValue    *time.Time `json:"date_value,omitempty" gorm:"type:date"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`

	Submission FormSubmission      `json:"-" gorm:"foreignKey:SubmissionID;constraint:OnDelete:CASCADE"`
	Question   FormQuestion        `json:"-" gorm:"foreignKey:QuestionID"`
	Option     *FormQuestionOption `json:"-" gorm:"foreignKey:OptionID"`
}

type LoginLog struct {
	ID            uint64    `json:"id" gorm:"primaryKey"`
	AuthID        *uint64   `json:"auth_id,omitempty" gorm:"index:idx_login_logs_auth_created,priority:1"`
	Email         string    `json:"email" gorm:"size:150;not null;index"`
	RoleName      string    `json:"role_name,omitempty" gorm:"size:50;index"`
	Platform      string    `json:"platform" gorm:"size:20;not null;index"`
	IPAddress     string    `json:"ip_address,omitempty" gorm:"size:64"`
	UserAgent     string    `json:"user_agent,omitempty" gorm:"size:500"`
	Success       bool      `json:"success" gorm:"not null;index"`
	FailureReason string    `json:"failure_reason,omitempty" gorm:"size:100"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime;index;index:idx_login_logs_auth_created,priority:2,sort:desc"`

	Auth *Auth `json:"-" gorm:"foreignKey:AuthID"`
}

var Models = []any{
	&Role{},
	&StatusUser{},
	&Auth{},
	&File{},
	&Campus{},
	&Faculty{},
	&Career{},
	&Position{},
	&Country{},
	&State{},
	&City{},
	&StaffProfile{},
	&CandidateProfile{},
	&AcademicProfile{},
	&CandidateTypeLog{},
	&Language{},
	&UserLanguage{},
	&Skill{},
	&UserSkill{},
	&Trajectory{},
	&StatusCompany{},
	&Company{},
	&CompanyMember{},
	&CompanyApprovalLog{},
	&StatusJobOffer{},
	&JobModality{},
	&JobType{},
	&JobOffer{},
	&JobOfferLanguage{},
	&JobOfferSkill{},
	&JobOfferApprovalLog{},
	&CandidateMatch{},
	&JobOfferVector{},
	&JobInteraction{},
	&JobRecommendationLog{},
	&StatusPostulation{},
	&Postulation{},
	&PostulationStatusLog{},
	&PostulationReview{},
	&StatusForm{},
	&FormType{},
	&FormQuestionType{},
	&Form{},
	&FormQuestion{},
	&FormQuestionOption{},
	&FormSubmission{},
	&FormAssignment{},
	&FormAnswer{},
	&LoginLog{},
}
