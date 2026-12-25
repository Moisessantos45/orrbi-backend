package match

import (
	"context"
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
}

type Service interface {
	RecordInteraction(ctx context.Context, authID uint64, input RecordInteractionInput) error
	GetFeed(ctx context.Context, authID uint64, filter FeedFilter) (*PaginatedFeed, error)
	GetSavedOffers(ctx context.Context, authID uint64, page int, pageSize int) (*PaginatedSavedOffers, error)
	GetSuggestedCandidates(ctx context.Context, recruiterAuthID uint64, jobOfferID uint64, page int, pageSize int) (*PaginatedSuggestedCandidates, error)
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
