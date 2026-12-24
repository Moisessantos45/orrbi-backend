package postulation

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"strings"
	"time"
)

const (
	StatusPending   = "pendiente"
	StatusInReview  = "en_revision"
	StatusInterview = "entrevista"
	StatusAccepted  = "aceptada"
	StatusRejected  = "rechazada"
	StatusWithdrawn = "retirada"

	StatusJobOfferPublished = "publicada"
	InteractionActionApply  = "apply"
)

type ApplyInput struct {
	JobOfferID  uint64 `json:"job_offer_id" binding:"required"`
	CoverLetter string `json:"cover_letter"`
}

type ReviewPostulationInput struct {
	StatusName   string `json:"status_name" binding:"required"`
	RejectReason string `json:"reject_reason"`
	Rating       *int   `json:"rating,omitempty"`
}

type NamedItem struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type CandidateSummary struct {
	AuthID        uint64 `json:"auth_id"`
	Email         string `json:"email"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	CandidateType string `json:"candidate_type"`
	AvatarSlug    string `json:"avatar_slug,omitempty"`
	AvatarURL     string `json:"avatar_url,omitempty"`
}

type OfferSummary struct {
	ID             uint64 `json:"id"`
	Title          string `json:"title"`
	CompanyID      uint64 `json:"company_id"`
	CommercialName string `json:"commercial_name"`
	LogoSlug       string `json:"logo_slug,omitempty"`
	LogoURL        string `json:"logo_url,omitempty"`
}

type PostulationDetailResponse struct {
	ID                 uint64            `json:"id" gorm:"column:id"`
	AuthID             uint64            `json:"auth_id" gorm:"column:auth_id"`
	JobOfferID         uint64            `json:"job_offer_id" gorm:"column:job_offer_id"`
	StatusRaw          []byte            `json:"-" gorm:"column:status_raw"`
	Status             *NamedItem        `json:"status,omitempty" gorm:"-"`
	OfferRaw           []byte            `json:"-" gorm:"column:offer_raw"`
	Offer              *OfferSummary     `json:"job_offer,omitempty" gorm:"-"`
	CandidateRaw       []byte            `json:"-" gorm:"column:candidate_raw"`
	Candidate          *CandidateSummary `json:"candidate,omitempty" gorm:"-"`
	CurriculumVitaeSlug string           `json:"-" gorm:"column:cv_slug"`
	CurriculumVitaeURL  string           `json:"curriculum_vitae_url,omitempty" gorm:"-"`
	CoverLetter        string            `json:"cover_letter,omitempty" gorm:"column:cover_letter"`
	RejectReason       string            `json:"reject_reason,omitempty" gorm:"column:reject_reason"`
	Rating             *int              `json:"rating,omitempty" gorm:"column:rating"`
	AcceptedAt         *time.Time        `json:"accepted_at,omitempty" gorm:"column:accepted_at"`
	RejectedAt         *time.Time        `json:"rejected_at,omitempty" gorm:"column:rejected_at"`
	CreatedAt          time.Time         `json:"created_at" gorm:"column:created_at"`
	UpdatedAt          time.Time         `json:"updated_at" gorm:"column:updated_at"`
}

type MyPostulationItem struct {
	ID              uint64     `json:"id" gorm:"column:id"`
	JobOfferID      uint64     `json:"job_offer_id" gorm:"column:job_offer_id"`
	JobOfferTitle   string     `json:"job_offer_title" gorm:"column:job_offer_title"`
	CompanyID       uint64     `json:"company_id" gorm:"column:company_id"`
	CompanyName     string     `json:"company_name" gorm:"column:company_name"`
	CompanyLogoSlug string     `json:"-" gorm:"column:company_logo_slug"`
	CompanyLogoURL  string     `json:"company_logo_url,omitempty" gorm:"-"`
	StatusID        uint64     `json:"status_id" gorm:"column:status_id"`
	StatusName      string     `json:"status_name" gorm:"column:status_name"`
	RejectReason    string     `json:"reject_reason,omitempty" gorm:"column:reject_reason"`
	Rating          *int       `json:"rating,omitempty" gorm:"column:rating"`
	AcceptedAt      *time.Time `json:"accepted_at,omitempty" gorm:"column:accepted_at"`
	RejectedAt      *time.Time `json:"rejected_at,omitempty" gorm:"column:rejected_at"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at"`
}

type PaginatedMyPostulations struct {
	Data     []MyPostulationItem `json:"data"`
	Paginate models.Pagination   `json:"paginate"`
}

type OfferApplicantItem struct {
	ID                 uint64     `json:"id" gorm:"column:id"`
	AuthID             uint64     `json:"auth_id" gorm:"column:auth_id"`
	Email              string     `json:"email" gorm:"column:email"`
	FirstName          string     `json:"first_name" gorm:"column:first_name"`
	LastName           string     `json:"last_name" gorm:"column:last_name"`
	CandidateType      string     `json:"candidate_type" gorm:"column:candidate_type"`
	AvatarSlug         string     `json:"-" gorm:"column:avatar_slug"`
	AvatarURL          string     `json:"avatar_url,omitempty" gorm:"-"`
	CurriculumVitaeSlug string    `json:"-" gorm:"column:cv_slug"`
	CurriculumVitaeURL  string    `json:"curriculum_vitae_url,omitempty" gorm:"-"`
	StatusID           uint64     `json:"status_id" gorm:"column:status_id"`
	StatusName         string     `json:"status_name" gorm:"column:status_name"`
	CoverLetter        string     `json:"cover_letter,omitempty" gorm:"column:cover_letter"`
	RejectReason       string     `json:"reject_reason,omitempty" gorm:"column:reject_reason"`
	Rating             *int       `json:"rating,omitempty" gorm:"column:rating"`
	AcceptedAt         *time.Time `json:"accepted_at,omitempty" gorm:"column:accepted_at"`
	RejectedAt         *time.Time `json:"rejected_at,omitempty" gorm:"column:rejected_at"`
	CreatedAt          time.Time  `json:"created_at" gorm:"column:created_at"`
}

type PaginatedOfferApplicants struct {
	Data     []OfferApplicantItem `json:"data"`
	Paginate models.Pagination    `json:"paginate"`
}

type CandidateEligibility struct {
	ProfileID         uint64
	CandidateType     string
	CurriculumVitaeID *uint64
}

type OfferApplySnapshot struct {
	ID             uint64
	CompanyID      uint64
	StatusName     string
	ForStudents    bool
	ForGraduates   bool
	ForExternals   bool
	ExpirationDate time.Time
}

type PostulationStateSnapshot struct {
	ID         uint64
	AuthID     uint64
	JobOfferID uint64
	CompanyID  uint64
	StatusID   uint64
	StatusName string
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetCandidateEligibility(ctx context.Context, authID uint64) (*CandidateEligibility, error)
	GetOfferForApply(ctx context.Context, offerID uint64) (*OfferApplySnapshot, error)
	GetCompanyIDByMemberAuthID(ctx context.Context, authID uint64) (uint64, error)
	GetOfferCompanyID(ctx context.Context, offerID uint64) (uint64, error)
	GetStatusIDByName(ctx context.Context, name string) (uint64, error)
	ExistsByAuthAndOffer(ctx context.Context, authID uint64, offerID uint64) (bool, error)
	GetStateByID(ctx context.Context, postulationID uint64) (*PostulationStateSnapshot, error)
	GetNotificationContact(ctx context.Context, postulationID uint64) (string, string, string, error)
	GetByID(ctx context.Context, postulationID uint64) (*PostulationDetailResponse, error)
	Create(ctx context.Context, postulation *models.Postulation) error
	UpsertApplyInteraction(ctx context.Context, interaction *models.JobInteraction) error
	UpdateStatus(ctx context.Context, postulationID uint64, data map[string]any) error
	ListByAuthID(ctx context.Context, authID uint64, statusID uint64, offset int, limit int) ([]MyPostulationItem, int64, error)
	ListByOfferID(ctx context.Context, offerID uint64, statusID uint64, search string, offset int, limit int) ([]OfferApplicantItem, int64, error)
}

type Service interface {
	Apply(ctx context.Context, authID uint64, input ApplyInput) (*PostulationDetailResponse, error)
	GetMyPostulations(ctx context.Context, authID uint64, statusID uint64, page int, pageSize int) (*PaginatedMyPostulations, error)
	Withdraw(ctx context.Context, authID uint64, postulationID uint64) error
	GetOfferPostulations(ctx context.Context, recruiterAuthID uint64, offerID uint64, statusID uint64, search string, page int, pageSize int) (*PaginatedOfferApplicants, error)
	ReviewPostulation(ctx context.Context, recruiterAuthID uint64, postulationID uint64, input ReviewPostulationInput) error
}

func IsCandidateEligibleForOffer(candidateType string, offer OfferApplySnapshot) bool {
	switch strings.ToLower(strings.TrimSpace(candidateType)) {
	case "student":
		return offer.ForStudents
	case "graduate":
		return offer.ForGraduates
	case "external":
		return offer.ForExternals
	default:
		return false
	}
}

func IsWithdrawableStatus(statusName string) bool {
	switch strings.ToLower(strings.TrimSpace(statusName)) {
	case StatusPending, StatusInReview, StatusInterview:
		return true
	default:
		return false
	}
}

func IsRecruiterReviewStatus(statusName string) bool {
	switch strings.ToLower(strings.TrimSpace(statusName)) {
	case StatusInReview, StatusInterview, StatusAccepted, StatusRejected:
		return true
	default:
		return false
	}
}

func ValidateRating(rating *int) error {
	if rating == nil {
		return nil
	}
	if *rating < 1 || *rating > 5 {
		return errorsx.BadRequest("La calificación debe estar entre 1 y 5")
	}
	return nil
}

func NewPostulation(authID uint64, jobOfferID uint64, statusID uint64, cvID *uint64, coverLetter string) (*models.Postulation, error) {
	if authID == 0 || jobOfferID == 0 || statusID == 0 {
		return nil, errorsx.BadRequest("Datos de postulación inválidos")
	}
	if cvID == nil || *cvID == 0 {
		return nil, errorsx.BadRequest("Debes subir tu Curriculum Vitae antes de postularte")
	}

	return &models.Postulation{
		AuthID:              authID,
		JobOfferID:          jobOfferID,
		StatusPostulationID: statusID,
		CurriculumVitaeID:   cvID,
		CoverLetter:         strings.TrimSpace(coverLetter),
	}, nil
}

func NewApplyInteraction(authID uint64, jobOfferID uint64) (*models.JobInteraction, error) {
	if authID == 0 || jobOfferID == 0 {
		return nil, errorsx.BadRequest("Datos de interacción inválidos")
	}
	return &models.JobInteraction{
		AuthID:     authID,
		JobOfferID: jobOfferID,
		Action:     InteractionActionApply,
	}, nil
}
