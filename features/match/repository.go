package match

import (
	"context"
	"errors"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"strings"
	"time"

	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetCandidateTypeByAuthID(ctx context.Context, authID uint64) (string, error) {
	var candidateType string
	err := r.db.WithContext(ctx).
		Table("candidate_profiles").
		Select("candidate_type").
		Where("auth_id = ? AND deleted_at IS NULL", authID).
		Take(&candidateType).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return candidateType, nil
}

func (r *PostgresRepository) JobOfferExists(ctx context.Context, jobOfferID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.JobOffer{}).
		Where("id = ?", jobOfferID).
		Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) UpsertInteraction(ctx context.Context, interaction *models.JobInteraction) error {
	now := time.Now()
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "auth_id"}, {Name: "job_offer_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"action":     interaction.Action,
			"updated_at": now,
		}),
	}).Create(interaction).Error
	return helper.TranslateDBError(err)
}

func (r *PostgresRepository) GetCandidateInterestVector(ctx context.Context, authID uint64) (*pgvector.Vector, error) {
	var row struct {
		InterestVector *pgvector.Vector `gorm:"column:interest_vector"`
		BaseVector     *pgvector.Vector `gorm:"column:base_vector"`
	}
	err := r.db.WithContext(ctx).
		Table("candidate_matches").
		Select("interest_vector, base_vector").
		Where("auth_id = ?", authID).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	if row.InterestVector != nil {
		return row.InterestVector, nil
	}
	return row.BaseVector, nil
}

func (r *PostgresRepository) GetJobOfferEmbedding(ctx context.Context, jobOfferID uint64) (*pgvector.Vector, error) {
	var row struct {
		Embedding *pgvector.Vector `gorm:"column:embedding"`
	}
	err := r.db.WithContext(ctx).
		Table("job_offer_vectors").
		Select("embedding").
		Where("job_offer_id = ?", jobOfferID).
		Take(&row).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return row.Embedding, nil
}

func (r *PostgresRepository) UpsertCandidateInterestVector(ctx context.Context, authID uint64, vec pgvector.Vector) error {
	now := time.Now()
	record := &models.CandidateMatch{
		AuthID:         authID,
		InterestVector: &vec,
		UpdatedAt:      now,
	}
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "auth_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"interest_vector": vec,
			"updated_at":      now,
		}),
	}).Create(record).Error
	return helper.TranslateDBError(err)
}

func (r *PostgresRepository) GetFeed(ctx context.Context, authID uint64, candidateType string, filter FeedFilter, offset int, limit int) ([]FeedJobOfferItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("job_offers").
		Joins("JOIN status_job_offers sjo ON sjo.id = job_offers.status_job_offer_id").
		Where("job_offers.deleted_at IS NULL").
		Where("sjo.name = ?", StatusJobOfferPublished).
		Where("job_offers.expiration_date >= CURRENT_DATE").
		Where(`NOT EXISTS (
			SELECT 1 FROM job_interactions ji
			WHERE ji.auth_id = ?
			  AND ji.job_offer_id = job_offers.id
			  AND ji.action IN ('dismiss', 'apply')
		)`, authID).
		Where(`NOT EXISTS (
			SELECT 1 FROM postulations p
			WHERE p.auth_id = ?
			  AND p.job_offer_id = job_offers.id
			  AND p.deleted_at IS NULL
		)`, authID)

	switch strings.ToLower(strings.TrimSpace(candidateType)) {
	case "student":
		baseQuery = baseQuery.Where("job_offers.for_students = ?", true)
	case "graduate":
		baseQuery = baseQuery.Where("job_offers.for_graduates = ?", true)
	case "external":
		baseQuery = baseQuery.Where("job_offers.for_externals = ?", true)
	}

	if filter.Latitude != nil && filter.Longitude != nil {
		radiusMeters := 25000.0
		if filter.RadiusKM != nil && *filter.RadiusKM > 0 {
			radiusMeters = *filter.RadiusKM * 1000.0
		}
		baseQuery = baseQuery.Where(
			"job_offers.location IS NOT NULL AND ST_DWithin(job_offers.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)",
			*filter.Longitude,
			*filter.Latitude,
			radiusMeters,
		)
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []FeedJobOfferItem{}, 0, nil
	}

	vectorExpr := `
		CASE
			WHEN cm.interest_vector IS NOT NULL AND jov.embedding IS NOT NULL
			THEN GREATEST(0.0, LEAST(1.0, 1.0 - (jov.embedding <=> cm.interest_vector)))
			ELSE 0.5
		END
	`

	skillsExpr := `
		COALESCE(
			(
				SELECT CASE
					WHEN SUM(CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END) = 0 THEN 0.5
					ELSE SUM(CASE WHEN us.id IS NOT NULL THEN (CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END) ELSE 0.0 END)
						/ SUM(CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END)
				END
				FROM job_offer_skills jos
				LEFT JOIN user_skills us ON us.skill_id = jos.skill_id AND us.auth_id = ?
				WHERE jos.job_offer_id = job_offers.id
			),
			0.5
		)
	`

	languageExpr := `
		COALESCE(
			(
				SELECT CASE
					WHEN COUNT(*) = 0 THEN 1.0
					ELSE COUNT(CASE WHEN ul.level_rank >= jol.min_level_rank THEN 1 END)::float / COUNT(*)::float
				END
				FROM job_offer_languages jol
				LEFT JOIN user_languages ul ON ul.language_id = jol.language_id AND ul.auth_id = ?
				WHERE jol.job_offer_id = job_offers.id
			),
			1.0
		)
	`

	preferenceExpr := `
		(
			(CASE WHEN cm.preferred_modality_id IS NULL THEN 0.5 WHEN cm.preferred_modality_id = job_offers.job_modality_id THEN 1.0 ELSE 0.0 END) +
			(CASE WHEN cm.preferred_job_type_id IS NULL THEN 0.5 WHEN cm.preferred_job_type_id = job_offers.job_type_id THEN 1.0 ELSE 0.0 END) +
			(CASE WHEN cm.expected_salary IS NULL OR COALESCE(job_offers.salary_max, job_offers.salary_min) IS NULL THEN 0.5 WHEN COALESCE(job_offers.salary_max, job_offers.salary_min) >= cm.expected_salary THEN 1.0 ELSE 0.25 END)
		) / 3.0
	`

	selectSQL := `
		job_offers.id,
		job_offers.company_id,
		companies.commercial_name AS company_name,
		COALESCE(logo_files.slug, '') AS company_logo_slug,
		job_offers.job_modality_id AS modality_id,
		job_modalities.name AS modality_name,
		job_offers.job_type_id AS job_type_id,
		job_types.name AS job_type_name,
		job_offers.title,
		job_offers.description,
		job_offers.salary_min,
		job_offers.salary_max,
		job_offers.salary_currency,
		job_offers.salary_period,
		job_offers.show_salary,
		job_offers.vacancies,
		job_offers.latitude,
		job_offers.longitude,
		job_offers.publication_date,
		job_offers.expiration_date,
		(` + vectorExpr + `) AS vector_score,
		(` + skillsExpr + `) AS skills_score,
		(` + languageExpr + `) AS language_score,
		(` + preferenceExpr + `) AS preference_score,
		(
			0.45 * (` + vectorExpr + `) +
			0.30 * (` + skillsExpr + `) +
			0.10 * (` + languageExpr + `) +
			0.15 * (` + preferenceExpr + `)
		) AS match_score
	`

	var items []FeedJobOfferItem
	if err := dataSession.Select(selectSQL, authID, authID, authID, authID).
		Joins("JOIN companies ON companies.id = job_offers.company_id").
		Joins("LEFT JOIN files AS logo_files ON logo_files.id = companies.logo_id").
		Joins("JOIN job_modalities ON job_modalities.id = job_offers.job_modality_id").
		Joins("JOIN job_types ON job_types.id = job_offers.job_type_id").
		Joins("LEFT JOIN job_offer_vectors jov ON jov.job_offer_id = job_offers.id").
		Joins("LEFT JOIN candidate_matches cm ON cm.auth_id = ?", authID).
		Order("match_score DESC, job_offers.publication_date DESC, job_offers.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) ListSavedOffers(ctx context.Context, authID uint64, offset int, limit int) ([]SavedJobOfferItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("job_interactions").
		Joins("JOIN job_offers ON job_offers.id = job_interactions.job_offer_id AND job_offers.deleted_at IS NULL").
		Where("job_interactions.auth_id = ? AND job_interactions.action = ?", authID, ActionSave)

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []SavedJobOfferItem{}, 0, nil
	}

	var items []SavedJobOfferItem
	if err := dataSession.Select(`
		job_offers.id,
		job_offers.company_id,
		companies.commercial_name AS company_name,
		COALESCE(logo_files.slug, '') AS company_logo_slug,
		job_modalities.name AS modality_name,
		job_types.name AS job_type_name,
		job_offers.title,
		job_offers.salary_min,
		job_offers.salary_max,
		job_offers.salary_currency,
		job_offers.salary_period,
		job_offers.show_salary,
		job_offers.expiration_date,
		job_interactions.updated_at AS saved_at
	`).
		Joins("JOIN companies ON companies.id = job_offers.company_id").
		Joins("LEFT JOIN files AS logo_files ON logo_files.id = companies.logo_id").
		Joins("JOIN job_modalities ON job_modalities.id = job_offers.job_modality_id").
		Joins("JOIN job_types ON job_types.id = job_offers.job_type_id").
		Order("job_interactions.updated_at DESC, job_offers.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}
