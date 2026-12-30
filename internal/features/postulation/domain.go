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
	StatusJobOfferClosed    = "cerrada"
	InteractionActionApply  = "apply"

	SortRecent = "recent"
	SortMatch  = "match"

	MinReviewsForPublicRating = 3
)

type ApplyInput struct {
	JobOfferID  uint64 `json:"job_offer_id" binding:"required"`
	CoverLetter string `json:"cover_letter"`
}

type ReviewPostulationInput struct {
	StatusName   string `json:"status_name" binding:"required"`
	ReviewNotes  string `json:"review_notes"`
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
	ID                  uint64            `json:"id"`
	AuthID              uint64            `json:"auth_id"`
	JobOfferID          uint64            `json:"job_offer_id"`
	StatusRaw           []byte            `json:"-"`
	Status              *NamedItem        `json:"status,omitempty" gorm:"-"`
	OfferRaw            []byte            `json:"-"`
	Offer               *OfferSummary     `json:"job_offer,omitempty" gorm:"-"`
	CandidateRaw        []byte            `json:"-"`
	Candidate           *CandidateSummary `json:"candidate,omitempty" gorm:"-"`
	CurriculumVitaeSlug string            `json:"-" gorm:"column:cv_slug"`
	CurriculumVitaeURL  string            `json:"curriculum_vitae_url,omitempty" gorm:"-"`
	CoverLetter         string            `json:"cover_letter,omitempty"`
	ReviewNotes         string            `json:"review_notes,omitempty"`
	RejectReason        string            `json:"reject_reason,omitempty"`
	Rating              *int              `json:"rating,omitempty"`
	AcceptedAt          *time.Time        `json:"accepted_at,omitempty"`
	RejectedAt          *time.Time        `json:"rejected_at,omitempty"`
	CreatedAt           time.Time         `json:"created_at"`
	UpdatedAt           time.Time         `json:"updated_at"`
}

type MyPostulationItem struct {
	ID              uint64     `json:"id"`
	JobOfferID      uint64     `json:"job_offer_id"`
	JobOfferTitle   string     `json:"job_offer_title"`
	CompanyID       uint64     `json:"company_id"`
	CompanyName     string     `json:"company_name"`
	CompanyLogoSlug string     `json:"-"`
	CompanyLogoURL  string     `json:"company_logo_url,omitempty" gorm:"-"`
	StatusID        uint64     `json:"status_id"`
	StatusName      string     `json:"status_name"`
	ReviewNotes     string     `json:"review_notes,omitempty"`
	RejectReason    string     `json:"reject_reason,omitempty"`
	Rating          *int       `json:"rating,omitempty"`
	AcceptedAt          *time.Time `json:"accepted_at,omitempty"`
	RejectedAt          *time.Time `json:"rejected_at,omitempty"`
	OfferStatusName     string     `json:"offer_status_name"`
	OfferExpirationDate time.Time  `json:"offer_expiration_date"`
	HasReviewed         bool       `json:"has_reviewed"`
	CanReview           bool       `json:"can_review" gorm:"-"`
	CreatedAt           time.Time  `json:"created_at"`
}

type PaginatedMyPostulations struct {
	Data     []MyPostulationItem `json:"data"`
	Paginate models.Pagination   `json:"paginate"`
}

type OfferApplicantItem struct {
	ID                  uint64     `json:"id"`
	AuthID              uint64     `json:"auth_id"`
	Email               string     `json:"email"`
	FirstName           string     `json:"first_name"`
	LastName            string     `json:"last_name"`
	CandidateType       string     `json:"candidate_type"`
	AvatarSlug          string     `json:"-"`
	AvatarURL           string     `json:"avatar_url,omitempty" gorm:"-"`
	CurriculumVitaeSlug string     `json:"-" gorm:"column:cv_slug"`
	CurriculumVitaeURL  string     `json:"curriculum_vitae_url,omitempty" gorm:"-"`
	StatusID            uint64     `json:"status_id"`
	StatusName          string     `json:"status_name"`
	CoverLetter            string     `json:"cover_letter,omitempty"`
	ReviewNotes            string     `json:"review_notes,omitempty"`
	RejectReason           string     `json:"reject_reason,omitempty"`
	Rating              *int       `json:"rating,omitempty"`
	AcceptedAt             *time.Time `json:"accepted_at,omitempty"`
	RejectedAt             *time.Time `json:"rejected_at,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	VectorScore            float64    `json:"vector_score"`
	SkillsScore            float64    `json:"skills_score"`
	LanguageScore          float64    `json:"language_score"`
	MatchScore             float64    `json:"match_score"`
	MandatorySkillsMatched int        `json:"mandatory_skills_matched"`
	MandatorySkillsTotal   int        `json:"mandatory_skills_total"`
}

type PaginatedOfferApplicants struct {
	Data     []OfferApplicantItem `json:"data"`
	Paginate models.Pagination    `json:"paginate"`
}

type PostulationStatusLogItem struct {
	ID              uint64    `json:"id"`
	PostulationID   uint64    `json:"postulation_id"`
	FromStatusName  string    `json:"from_status_name,omitempty"`
	ToStatusName    string    `json:"to_status_name"`
	ReviewedByEmail string    `json:"reviewed_by_email"`
	Comment         string    `json:"comment,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type PaginatedStatusLogs struct {
	Data     []PostulationStatusLogItem `json:"data"`
	Paginate models.Pagination          `json:"paginate"`
}

type SubmitPostulationReviewInput struct {
	ClarityRating      uint8  `json:"clarity_rating" binding:"required"`
	TransparencyRating uint8  `json:"transparency_rating" binding:"required"`
	ResponseTimeRating uint8  `json:"response_time_rating" binding:"required"`
	FeedbackRating     uint8  `json:"feedback_rating" binding:"required"`
	Comment            string `json:"comment"`
}

type PostulationReviewResponse struct {
	ID                 uint64    `json:"id"`
	PostulationID      uint64    `json:"postulation_id"`
	JobOfferID         uint64    `json:"job_offer_id"`
	CompanyID          uint64    `json:"company_id"`
	ClarityRating      uint8     `json:"clarity_rating"`
	TransparencyRating uint8     `json:"transparency_rating"`
	ResponseTimeRating uint8     `json:"response_time_rating"`
	FeedbackRating     uint8     `json:"feedback_rating"`
	OverallScore       float64   `json:"overall_score"`
	Comment            string    `json:"comment,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type CompanyTransparencyResponse struct {
	CompanyID                  uint64   `json:"company_id" gorm:"-"`
	TotalReviews               int64    `json:"total_reviews" gorm:"column:total_reviews"`
	HasEnoughReviews           bool     `json:"has_enough_reviews" gorm:"-"`
	AvgClarity                 *float64 `json:"avg_clarity,omitempty" gorm:"column:avg_clarity"`
	AvgTransparency            *float64 `json:"avg_transparency,omitempty" gorm:"column:avg_transparency"`
	AvgResponseTime            *float64 `json:"avg_response_time,omitempty" gorm:"column:avg_response_time"`
	AvgFeedback                *float64 `json:"avg_feedback,omitempty" gorm:"column:avg_feedback"`
	OverallRating              *float64 `json:"overall_rating,omitempty" gorm:"column:overall_rating"`
	TotalPostulationsEvaluated int64    `json:"total_postulations_evaluated" gorm:"-"`
	ResponseRate               float64  `json:"response_rate" gorm:"-"`
	AvgResponseHours           *float64 `json:"avg_response_hours,omitempty" gorm:"-"`
}

type CompanyResponseAggregate struct {
	TotalPostulations int64    `gorm:"column:total_postulations"`
	RespondedCount    int64    `gorm:"column:responded_count"`
	AvgResponseHours  *float64 `gorm:"column:avg_response_hours"`
}

type CandidateEligibility struct {
	ProfileID         uint64  `gorm:"column:id"`
	CandidateType     string  `gorm:"column:candidate_type"`
	CurriculumVitaeID *uint64 `gorm:"column:curriculum_vitae_id"`
}

type OfferApplySnapshot struct {
	ID             uint64    `gorm:"column:id"`
	CompanyID      uint64    `gorm:"column:company_id"`
	StatusName     string    `gorm:"column:status_name"`
	ForStudents    bool      `gorm:"column:for_students"`
	ForGraduates   bool      `gorm:"column:for_graduates"`
	ForExternals   bool      `gorm:"column:for_externals"`
	ExpirationDate time.Time `gorm:"column:expiration_date"`
}

type PostulationStateSnapshot struct {
	ID                  uint64    `gorm:"column:id"`
	AuthID              uint64    `gorm:"column:auth_id"`
	JobOfferID          uint64    `gorm:"column:job_offer_id"`
	CompanyID           uint64    `gorm:"column:company_id"`
	StatusID            uint64    `gorm:"column:status_postulation_id"`
	StatusName          string    `gorm:"column:status_name"`
	OfferStatusName     string    `gorm:"column:offer_status_name"`
	OfferExpirationDate time.Time `gorm:"column:offer_expiration_date"`
	CreatedAt           time.Time `gorm:"column:created_at"`
}

type PostulationNotificationContact struct {
	Email         string `gorm:"column:email"`
	CandidateName string `gorm:"column:candidate_name"`
	OfferTitle    string `gorm:"column:offer_title"`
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
	CreateStatusLog(ctx context.Context, entry *models.PostulationStatusLog) error
	ListStatusLogs(ctx context.Context, postulationID uint64, offset int, limit int) ([]PostulationStatusLogItem, int64, error)
	ExistsReviewByPostulationID(ctx context.Context, postulationID uint64) (bool, error)
	CreateReview(ctx context.Context, review *models.PostulationReview) error
	GetCompanyTransparency(ctx context.Context, companyID uint64) (*CompanyTransparencyResponse, error)
	ListByAuthID(ctx context.Context, authID uint64, statusID uint64, offset int, limit int) ([]MyPostulationItem, int64, error)
	ListByOfferID(ctx context.Context, offerID uint64, statusID uint64, search string, sortBy string, offset int, limit int) ([]OfferApplicantItem, int64, error)
}

type Service interface {
	Apply(ctx context.Context, authID uint64, input ApplyInput) (*PostulationDetailResponse, error)
	GetMyPostulations(ctx context.Context, authID uint64, statusID uint64, page int, pageSize int) (*PaginatedMyPostulations, error)
	Withdraw(ctx context.Context, authID uint64, postulationID uint64) error
	GetOfferPostulations(ctx context.Context, recruiterAuthID uint64, offerID uint64, statusID uint64, search string, sortBy string, page int, pageSize int) (*PaginatedOfferApplicants, error)
	ReviewPostulation(ctx context.Context, recruiterAuthID uint64, postulationID uint64, input ReviewPostulationInput) error
	GetStatusLogs(ctx context.Context, actorAuthID uint64, postulationID uint64, page int, pageSize int) (*PaginatedStatusLogs, error)
	SubmitReview(ctx context.Context, authID uint64, postulationID uint64, input SubmitPostulationReviewInput) (*PostulationReviewResponse, error)
	GetCompanyTransparency(ctx context.Context, companyID uint64) (*CompanyTransparencyResponse, error)
}

func NewPostulationReview(postulationID uint64, jobOfferID uint64, companyID uint64, authID uint64, input SubmitPostulationReviewInput) (*models.PostulationReview, error) {
	if postulationID == 0 || jobOfferID == 0 || companyID == 0 || authID == 0 {
		return nil, errorsx.BadRequest("Parámetros de evaluación inválidos")
	}
	ratings := []uint8{input.ClarityRating, input.TransparencyRating, input.ResponseTimeRating, input.FeedbackRating}
	var sum float64
	for _, r := range ratings {
		if r < 1 || r > 5 {
			return nil, errorsx.BadRequest("Cada calificación debe estar entre 1 y 5")
		}
		sum += float64(r)
	}
	overall := float64(int((sum/4.0)*100+0.5)) / 100.0
	return &models.PostulationReview{
		PostulationID:      postulationID,
		JobOfferID:         jobOfferID,
		CompanyID:          companyID,
		AuthID:             authID,
		ClarityRating:      input.ClarityRating,
		TransparencyRating: input.TransparencyRating,
		ResponseTimeRating: input.ResponseTimeRating,
		FeedbackRating:     input.FeedbackRating,
		OverallScore:       overall,
		Comment:            strings.TrimSpace(input.Comment),
	}, nil
}

func NewPostulationStatusLog(postulationID uint64, fromStatusID *uint64, toStatusID uint64, reviewedByID uint64, comment string) (*models.PostulationStatusLog, error) {
	if postulationID == 0 || toStatusID == 0 || reviewedByID == 0 {
		return nil, errorsx.BadRequest("Datos de seguimiento de postulación inválidos")
	}
	return &models.PostulationStatusLog{
		PostulationID: postulationID,
		FromStatusID:  fromStatusID,
		ToStatusID:    toStatusID,
		ReviewedByID:  reviewedByID,
		Comment:       strings.TrimSpace(comment),
	}, nil
}

func NormalizeApplicantSort(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == SortRecent {
		return SortRecent, nil
	}
	if s == SortMatch {
		return SortMatch, nil
	}
	return "", errorsx.BadRequest("Parámetro 'sort' inválido; permitidos: recent, match")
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

func CanReviewPostulation(state PostulationStateSnapshot, now time.Time) bool {
	status := strings.ToLower(strings.TrimSpace(state.StatusName))
	if status == StatusWithdrawn {
		return false
	}
	if status == StatusAccepted || status == StatusRejected {
		return true
	}
	if strings.ToLower(strings.TrimSpace(state.OfferStatusName)) == StatusJobOfferClosed {
		return true
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return !state.OfferExpirationDate.IsZero() && state.OfferExpirationDate.Before(today)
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
