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
	ID              uint64    `json:"id" gorm:"column:id"`
	CompanyID       uint64    `json:"company_id" gorm:"column:company_id"`
	CompanyName     string    `json:"company_name" gorm:"column:company_name"`
	CompanyLogoSlug string    `json:"-" gorm:"column:company_logo_slug"`
	CompanyLogoURL  string    `json:"company_logo_url,omitempty" gorm:"-"`
	ModalityID      uint64    `json:"modality_id" gorm:"column:modality_id"`
	ModalityName    string    `json:"modality_name" gorm:"column:modality_name"`
	JobTypeID       uint64    `json:"job_type_id" gorm:"column:job_type_id"`
	JobTypeName     string    `json:"job_type_name" gorm:"column:job_type_name"`
	Title           string    `json:"title" gorm:"column:title"`
	Description     string    `json:"description" gorm:"column:description"`
	SalaryMin       *float64  `json:"salary_min,omitempty" gorm:"column:salary_min"`
	SalaryMax       *float64  `json:"salary_max,omitempty" gorm:"column:salary_max"`
	SalaryCurrency  string    `json:"salary_currency" gorm:"column:salary_currency"`
	SalaryPeriod    string    `json:"salary_period" gorm:"column:salary_period"`
	ShowSalary      bool      `json:"show_salary" gorm:"column:show_salary"`
	Vacancies       uint      `json:"vacancies" gorm:"column:vacancies"`
	Latitude        *float64  `json:"latitude,omitempty" gorm:"column:latitude"`
	Longitude       *float64  `json:"longitude,omitempty" gorm:"column:longitude"`
	PublicationDate time.Time `json:"publication_date" gorm:"column:publication_date"`
	ExpirationDate  time.Time `json:"expiration_date" gorm:"column:expiration_date"`
	VectorScore     float64   `json:"vector_score" gorm:"column:vector_score"`
	SkillsScore     float64   `json:"skills_score" gorm:"column:skills_score"`
	LanguageScore   float64   `json:"language_score" gorm:"column:language_score"`
	PreferenceScore float64   `json:"preference_score" gorm:"column:preference_score"`
	MatchScore      float64   `json:"match_score" gorm:"column:match_score"`
}

type PaginatedFeed struct {
	Data     []FeedJobOfferItem `json:"data"`
	Paginate models.Pagination  `json:"paginate"`
}

type SavedJobOfferItem struct {
	ID              uint64    `json:"id" gorm:"column:id"`
	CompanyID       uint64    `json:"company_id" gorm:"column:company_id"`
	CompanyName     string    `json:"company_name" gorm:"column:company_name"`
	CompanyLogoSlug string    `json:"-" gorm:"column:company_logo_slug"`
	CompanyLogoURL  string    `json:"company_logo_url,omitempty" gorm:"-"`
	ModalityName    string    `json:"modality_name" gorm:"column:modality_name"`
	JobTypeName     string    `json:"job_type_name" gorm:"column:job_type_name"`
	Title           string    `json:"title" gorm:"column:title"`
	SalaryMin       *float64  `json:"salary_min,omitempty" gorm:"column:salary_min"`
	SalaryMax       *float64  `json:"salary_max,omitempty" gorm:"column:salary_max"`
	SalaryCurrency  string    `json:"salary_currency" gorm:"column:salary_currency"`
	SalaryPeriod    string    `json:"salary_period" gorm:"column:salary_period"`
	ShowSalary      bool      `json:"show_salary" gorm:"column:show_salary"`
	ExpirationDate  time.Time `json:"expiration_date" gorm:"column:expiration_date"`
	SavedAt         time.Time `json:"saved_at" gorm:"column:saved_at"`
}

type PaginatedSavedOffers struct {
	Data     []SavedJobOfferItem `json:"data"`
	Paginate models.Pagination   `json:"paginate"`
}

type Repository interface {
	GetCandidateTypeByAuthID(ctx context.Context, authID uint64) (string, error)
	JobOfferExists(ctx context.Context, jobOfferID uint64) (bool, error)
	UpsertInteraction(ctx context.Context, interaction *models.JobInteraction) error
	GetCandidateInterestVector(ctx context.Context, authID uint64) (*pgvector.Vector, error)
	GetJobOfferEmbedding(ctx context.Context, jobOfferID uint64) (*pgvector.Vector, error)
	UpsertCandidateInterestVector(ctx context.Context, authID uint64, vec pgvector.Vector) error
	GetFeed(ctx context.Context, authID uint64, candidateType string, filter FeedFilter, offset int, limit int) ([]FeedJobOfferItem, int64, error)
	ListSavedOffers(ctx context.Context, authID uint64, offset int, limit int) ([]SavedJobOfferItem, int64, error)
}

type Service interface {
	RecordInteraction(ctx context.Context, authID uint64, input RecordInteractionInput) error
	GetFeed(ctx context.Context, authID uint64, filter FeedFilter) (*PaginatedFeed, error)
	GetSavedOffers(ctx context.Context, authID uint64, page int, pageSize int) (*PaginatedSavedOffers, error)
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
