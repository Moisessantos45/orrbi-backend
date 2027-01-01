package match

import (
	"context"
	"encoding/json"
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

func (r *PostgresRepository) UpsertInteraction(ctx context.Context, interaction *models.JobInteraction) (bool, error) {
	now := time.Now()
	res := r.db.WithContext(ctx).Exec(`
		INSERT INTO job_interactions (auth_id, job_offer_id, action, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (auth_id, job_offer_id) DO UPDATE
		SET action = EXCLUDED.action, updated_at = EXCLUDED.updated_at
		WHERE (EXCLUDED.action = 'apply')
		   OR (EXCLUDED.action IN ('save', 'dismiss') AND job_interactions.action <> 'apply')
		   OR (EXCLUDED.action = 'view' AND job_interactions.action NOT IN ('save', 'apply'))
	`, interaction.AuthID, interaction.JobOfferID, interaction.Action, now, now)
	if res.Error != nil {
		return false, helper.TranslateDBError(res.Error)
	}
	return res.RowsAffected > 0, nil
}

func (r *PostgresRepository) GetCandidateInterestVector(ctx context.Context, authID uint64) (*pgvector.Vector, error) {
	var pair CandidateVectorPair
	err := r.db.WithContext(ctx).
		Table("candidate_matches").
		Select("interest_vector, base_vector").
		Where("auth_id = ?", authID).
		Take(&pair).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	if pair.InterestVector != nil {
		return pair.InterestVector, nil
	}
	return pair.BaseVector, nil
}

func (r *PostgresRepository) GetJobOfferEmbedding(ctx context.Context, jobOfferID uint64) (*pgvector.Vector, error) {
	var emb JobOfferEmbeddingRow
	err := r.db.WithContext(ctx).
		Table("job_offer_vectors").
		Select("embedding").
		Where("job_offer_id = ?", jobOfferID).
		Take(&emb).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return emb.Embedding, nil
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
		EXISTS (
			SELECT 1 FROM job_interactions ji_s
			WHERE ji_s.auth_id = ?
			  AND ji_s.job_offer_id = job_offers.id
			  AND ji_s.action = 'save'
		) AS is_saved,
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
	if err := dataSession.Select(selectSQL, authID, authID, authID, authID, authID).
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
		job_interactions.updated_at AS saved_at,
		TRUE AS is_saved,
		EXISTS (
			SELECT 1 FROM postulations p_v
			WHERE p_v.auth_id = ?
			  AND p_v.job_offer_id = job_offers.id
			  AND p_v.deleted_at IS NULL
		) AS has_applied,
		COALESCE(
			(
				SELECT sp_v.name
				FROM postulations p_v
				JOIN status_postulations sp_v ON sp_v.id = p_v.status_postulation_id
				WHERE p_v.auth_id = ?
				  AND p_v.job_offer_id = job_offers.id
				  AND p_v.deleted_at IS NULL
				LIMIT 1
			),
			''
		) AS postulation_status
	`, authID, authID).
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

func (r *PostgresRepository) GetCompanyIDByMemberAuthID(ctx context.Context, authID uint64) (uint64, error) {
	var companyID uint64
	err := r.db.WithContext(ctx).
		Table("company_members").
		Select("company_members.company_id").
		Joins("JOIN companies ON companies.id = company_members.company_id AND companies.deleted_at IS NULL").
		Joins("JOIN status_companies ON status_companies.id = companies.status_company_id AND status_companies.name = 'aprobada'").
		Where("company_members.auth_id = ? AND company_members.active = ? AND company_members.deleted_at IS NULL", authID, true).
		Take(&companyID).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return companyID, nil
}

func (r *PostgresRepository) GetOfferAudienceByID(ctx context.Context, jobOfferID uint64) (*OfferAudienceSnapshot, error) {
	var snap OfferAudienceSnapshot
	err := r.db.WithContext(ctx).
		Table("job_offers").
		Select("job_offers.id, job_offers.company_id, job_offers.for_students, job_offers.for_graduates, job_offers.for_externals").
		Joins("JOIN status_job_offers sjo ON sjo.id = job_offers.status_job_offer_id AND sjo.name = ?", StatusJobOfferPublished).
		Where("job_offers.id = ? AND job_offers.deleted_at IS NULL AND job_offers.expiration_date >= CURRENT_DATE", jobOfferID).
		Find(&snap).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if snap.ID == 0 {
		return nil, nil
	}
	return &snap, nil
}

func (r *PostgresRepository) GetSuggestedCandidates(ctx context.Context, offer OfferAudienceSnapshot, offset int, limit int) ([]SuggestedCandidateItem, int64, error) {
	allowedTypes := make([]string, 0, 3)
	if offer.ForStudents {
		allowedTypes = append(allowedTypes, "student")
	}
	if offer.ForGraduates {
		allowedTypes = append(allowedTypes, "graduate")
	}
	if offer.ForExternals {
		allowedTypes = append(allowedTypes, "external")
	}
	if len(allowedTypes) == 0 {
		return []SuggestedCandidateItem{}, 0, nil
	}

	baseQuery := r.db.WithContext(ctx).
		Table("candidate_profiles cp").
		Joins("JOIN auths a ON a.id = cp.auth_id AND a.deleted_at IS NULL").
		Joins("JOIN status_users su ON su.id = a.status_user_id AND su.name = ?", StatusUserEnabled).
		Where("cp.deleted_at IS NULL").
		Where("cp.candidate_type IN ?", allowedTypes).
		Where(`NOT EXISTS (
			SELECT 1 FROM postulations p
			WHERE p.auth_id = cp.auth_id
			  AND p.job_offer_id = ?
			  AND p.deleted_at IS NULL
		)`, offer.ID).
		Where(`NOT EXISTS (
			SELECT 1 FROM job_interactions ji
			WHERE ji.auth_id = cp.auth_id
			  AND ji.job_offer_id = ?
			  AND ji.action = 'dismiss'
		)`, offer.ID)

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []SuggestedCandidateItem{}, 0, nil
	}

	vectorExpr := `
		CASE
			WHEN COALESCE(cm.base_vector, cm.interest_vector) IS NOT NULL AND jov.embedding IS NOT NULL
			THEN GREATEST(0.0, LEAST(1.0, 1.0 - (jov.embedding <=> COALESCE(cm.base_vector, cm.interest_vector))))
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
				LEFT JOIN user_skills us ON us.skill_id = jos.skill_id AND us.auth_id = cp.auth_id
				WHERE jos.job_offer_id = ?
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
				LEFT JOIN user_languages ul ON ul.language_id = jol.language_id AND ul.auth_id = cp.auth_id
				WHERE jol.job_offer_id = ?
			),
			1.0
		)
	`

	selectSQL := `
		cp.auth_id,
		cp.first_name,
		cp.last_name,
		cp.candidate_type,
		COALESCE(cp.description, '') AS description,
		COALESCE(cp.linkedin_url, '') AS linkedin_url,
		COALESCE(avatar_files.slug, '') AS avatar_slug,
		COALESCE(cv_files.slug, '') AS cv_slug,
		COALESCE(cr.name, '') AS career_name,
		COALESCE(f.name, '') AS faculty_name,
		ap.semester,
		ap.graduation_year,
		COALESCE(
			(
				SELECT jsonb_agg(
					jsonb_build_object(
						'skill_id', s.id,
						'skill_name', s.name,
						'level', us.level
					)
					ORDER BY jos.is_mandatory DESC, us.level DESC, s.name ASC
				)
				FROM job_offer_skills jos
				JOIN user_skills us ON us.skill_id = jos.skill_id AND us.auth_id = cp.auth_id
				JOIN skills s ON s.id = us.skill_id
				WHERE jos.job_offer_id = ?
			),
			'[]'::jsonb
		) AS matched_skills_raw,
		ROUND((` + vectorExpr + `)::numeric, 4)::float8 AS vector_score,
		ROUND((` + skillsExpr + `)::numeric, 4)::float8 AS skills_score,
		ROUND((` + languageExpr + `)::numeric, 4)::float8 AS language_score,
		ROUND((0.50 * (` + vectorExpr + `) + 0.35 * (` + skillsExpr + `) + 0.15 * (` + languageExpr + `))::numeric, 4)::float8 AS match_score,
		(
			SELECT COUNT(*)
			FROM job_offer_skills jos
			JOIN user_skills us ON us.skill_id = jos.skill_id AND us.auth_id = cp.auth_id
			WHERE jos.job_offer_id = ? AND jos.is_mandatory = true
		) AS mandatory_skills_matched,
		(
			SELECT COUNT(*)
			FROM job_offer_skills jos
			WHERE jos.job_offer_id = ? AND jos.is_mandatory = true
		) AS mandatory_skills_total
	`

	var items []SuggestedCandidateItem
	if err := dataSession.Select(selectSQL, offer.ID, offer.ID, offer.ID, offer.ID, offer.ID, offer.ID, offer.ID).
		Joins("LEFT JOIN files AS avatar_files ON avatar_files.id = cp.avatar_id").
		Joins("LEFT JOIN files AS cv_files ON cv_files.id = cp.curriculum_vitae_id").
		Joins("LEFT JOIN academic_profiles ap ON ap.candidate_profile_id = cp.id AND ap.deleted_at IS NULL").
		Joins("LEFT JOIN careers cr ON cr.id = ap.career_id").
		Joins("LEFT JOIN faculties f ON f.id = ap.faculty_id").
		Joins("LEFT JOIN candidate_matches cm ON cm.auth_id = cp.auth_id").
		Joins("LEFT JOIN job_offer_vectors jov ON jov.job_offer_id = ?", offer.ID).
		Order("match_score DESC, cp.updated_at DESC, cp.auth_id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	for i := range items {
		if len(items[i].MatchedSkillsRaw) > 0 && string(items[i].MatchedSkillsRaw) != "null" {
			if err := json.Unmarshal(items[i].MatchedSkillsRaw, &items[i].MatchedSkills); err != nil {
				return nil, 0, err
			}
		} else {
			items[i].MatchedSkills = []SuggestedCandidateSkill{}
		}
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) GetMatchExplanationRaw(ctx context.Context, authID uint64, jobOfferID uint64) (*MatchExplanationRaw, error) {
	vectorExpr := `
		CASE
			WHEN COALESCE(cm.interest_vector, cm.base_vector) IS NOT NULL AND jov.embedding IS NOT NULL
			THEN GREATEST(0.0, LEAST(1.0, 1.0 - (jov.embedding <=> COALESCE(cm.interest_vector, cm.base_vector))))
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
		job_offers.id AS job_offer_id,
		job_offers.title AS job_offer_title,
		companies.commercial_name AS company_name,
		job_offers.for_students,
		job_offers.for_graduates,
		job_offers.for_externals,
		job_offers.job_modality_id AS offer_modality_id,
		job_offers.job_type_id AS offer_job_type_id,
		job_offers.salary_min AS offer_salary_min,
		job_offers.salary_max AS offer_salary_max,
		job_offers.show_salary,
		cm.preferred_modality_id,
		cm.preferred_job_type_id,
		cm.expected_salary,
		ROUND((` + vectorExpr + `)::numeric, 4)::float8 AS vector_score,
		ROUND((` + skillsExpr + `)::numeric, 4)::float8 AS skills_score,
		ROUND((` + languageExpr + `)::numeric, 4)::float8 AS language_score,
		ROUND((` + preferenceExpr + `)::numeric, 4)::float8 AS preference_score,
		ROUND((
			0.45 * (` + vectorExpr + `) +
			0.30 * (` + skillsExpr + `) +
			0.10 * (` + languageExpr + `) +
			0.15 * (` + preferenceExpr + `)
		)::numeric, 4)::float8 AS match_score,
		COALESCE(
			(
				SELECT jsonb_agg(
					jsonb_build_object(
						'skill_id', s.id,
						'skill_name', s.name,
						'category', COALESCE(s.category, ''),
						'is_mandatory', jos.is_mandatory,
						'candidate_level', us.level,
						'matched', (us.id IS NOT NULL)
					)
					ORDER BY jos.is_mandatory DESC, (us.id IS NOT NULL) DESC, s.name ASC
				)
				FROM job_offer_skills jos
				JOIN skills s ON s.id = jos.skill_id
				LEFT JOIN user_skills us ON us.skill_id = jos.skill_id AND us.auth_id = ?
				WHERE jos.job_offer_id = job_offers.id
			),
			'[]'::jsonb
		) AS skills_raw,
		COALESCE(
			(
				SELECT jsonb_agg(
					jsonb_build_object(
						'language_id', l.id,
						'language_name', l.name,
						'required_level', jol.min_level,
						'required_level_rank', jol.min_level_rank,
						'candidate_level', COALESCE(ul.level, ''),
						'candidate_level_rank', COALESCE(ul.level_rank, 0),
						'meets_requirement', (COALESCE(ul.level_rank, 0) >= jol.min_level_rank)
					)
					ORDER BY jol.min_level_rank DESC, l.name ASC
				)
				FROM job_offer_languages jol
				JOIN languages l ON l.id = jol.language_id
				LEFT JOIN user_languages ul ON ul.language_id = jol.language_id AND ul.auth_id = ?
				WHERE jol.job_offer_id = job_offers.id
			),
			'[]'::jsonb
		) AS languages_raw
	`

	var raw MatchExplanationRaw
	err := r.db.WithContext(ctx).
		Table("job_offers").
		Select(selectSQL, authID, authID, authID, authID, authID, authID).
		Joins("JOIN companies ON companies.id = job_offers.company_id").
		Joins("JOIN status_job_offers sjo ON sjo.id = job_offers.status_job_offer_id AND sjo.name = ?", StatusJobOfferPublished).
		Joins("LEFT JOIN candidate_matches cm ON cm.auth_id = ?", authID).
		Joins("LEFT JOIN job_offer_vectors jov ON jov.job_offer_id = job_offers.id").
		Where("job_offers.id = ? AND job_offers.deleted_at IS NULL", jobOfferID).
		Find(&raw).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if raw.JobOfferID == 0 {
		return nil, nil
	}

	return &raw, nil
}

func (r *PostgresRepository) GetSkillRecommendations(ctx context.Context, authID uint64, candidateType string, sampleSize int, limit int) ([]SkillRecommendationItem, int, error) {
	audienceFilter := "TRUE"
	switch strings.ToLower(strings.TrimSpace(candidateType)) {
	case "student":
		audienceFilter = "jo.for_students = true"
	case "graduate":
		audienceFilter = "jo.for_graduates = true"
	case "external":
		audienceFilter = "jo.for_externals = true"
	}

	var analyzedOffers int
	countSQL := `
		SELECT COUNT(*) FROM (
			SELECT jo.id
			FROM job_offers jo
			JOIN status_job_offers sjo ON sjo.id = jo.status_job_offer_id AND sjo.name = ?
			WHERE jo.deleted_at IS NULL
			  AND jo.expiration_date >= CURRENT_DATE
			  AND ` + audienceFilter + `
			LIMIT ?
		) sub
	`
	if err := r.db.WithContext(ctx).Raw(countSQL, StatusJobOfferPublished, sampleSize).Scan(&analyzedOffers).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if analyzedOffers == 0 {
		return []SkillRecommendationItem{}, 0, nil
	}

	items := make([]SkillRecommendationItem, 0)
	recSQL := `
		WITH target_offers AS (
			SELECT jo.id
			FROM job_offers jo
			JOIN status_job_offers sjo ON sjo.id = jo.status_job_offer_id AND sjo.name = ?
			LEFT JOIN job_offer_vectors jov ON jov.job_offer_id = jo.id
			LEFT JOIN candidate_matches cm ON cm.auth_id = ?
			WHERE jo.deleted_at IS NULL
			  AND jo.expiration_date >= CURRENT_DATE
			  AND ` + audienceFilter + `
			ORDER BY
				CASE
					WHEN COALESCE(cm.base_vector, cm.interest_vector) IS NOT NULL AND jov.embedding IS NOT NULL
					THEN (jov.embedding <=> COALESCE(cm.base_vector, cm.interest_vector))
					ELSE 1.0
				END ASC,
				jo.publication_date DESC
			LIMIT ?
		)
		SELECT
			s.id AS skill_id,
			s.name AS skill_name,
			COALESCE(s.category, '') AS category,
			COUNT(DISTINCT jos.job_offer_id) AS offers_unlocked,
			COUNT(DISTINCT CASE WHEN jos.is_mandatory THEN jos.job_offer_id END) AS mandatory_in_offers,
			COUNT(DISTINCT CASE WHEN NOT jos.is_mandatory THEN jos.job_offer_id END) AS nice_to_have_in_offers,
			ROUND(SUM(CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END)::numeric, 2)::float8 AS impact_score
		FROM target_offers t
		JOIN job_offer_skills jos ON jos.job_offer_id = t.id
		JOIN skills s ON s.id = jos.skill_id AND s.active = true
		WHERE NOT EXISTS (
			SELECT 1 FROM user_skills us
			WHERE us.auth_id = ?
			  AND us.skill_id = jos.skill_id
		)
		GROUP BY s.id, s.name, s.category
		ORDER BY impact_score DESC, offers_unlocked DESC, s.name ASC
		LIMIT ?
	`
	if err := r.db.WithContext(ctx).Raw(recSQL, StatusJobOfferPublished, authID, sampleSize, authID, limit).Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, analyzedOffers, nil
}

func (r *PostgresRepository) CountPublishedActiveOffers(ctx context.Context) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).
		Table("job_offers jo").
		Joins("JOIN status_job_offers sjo ON sjo.id = jo.status_job_offer_id").
		Where("jo.deleted_at IS NULL").
		Where("sjo.name = ?", StatusJobOfferPublished).
		Where("jo.expiration_date >= CURRENT_DATE").
		Count(&total).Error
	if err != nil {
		return 0, helper.TranslateDBError(err)
	}
	return total, nil
}

func (r *PostgresRepository) GetDigestCandidatesBatch(ctx context.Context, lastAuthID uint64, batchSize int, topN int, minScore float64) ([]CandidateDigestPayload, uint64, int, error) {
	candidates := make([]CandidateDigestPayload, 0)

	sql := `
		WITH candidate_batch AS (
			SELECT
				cm.auth_id,
				a.email,
				TRIM(CONCAT(COALESCE(cp.first_name, ''), ' ', COALESCE(cp.last_name, ''))) AS candidate_name,
				cp.candidate_type,
				COALESCE(cm.interest_vector, cm.base_vector) AS target_vec,
				cm.preferred_modality_id,
				cm.preferred_job_type_id,
				cm.expected_salary
			FROM candidate_matches cm
			JOIN candidate_profiles cp ON cp.auth_id = cm.auth_id AND cp.deleted_at IS NULL
			JOIN auths a ON a.id = cm.auth_id AND a.deleted_at IS NULL AND a.email_confirmed = true
			JOIN status_users su ON su.id = a.status_user_id AND su.name = ?
			WHERE cm.receive_recommendations = true
			  AND cm.auth_id > ?
			ORDER BY cm.auth_id ASC
			LIMIT ?
		)
		SELECT
			cb.auth_id,
			cb.email,
			cb.candidate_name,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'job_offer_id', ranked.id,
							'title', ranked.title,
							'company_name', ranked.company_name,
							'modality_name', ranked.modality_name,
							'job_type_name', ranked.job_type_name,
							'salary_min', ranked.salary_min,
							'salary_max', ranked.salary_max,
							'salary_currency', ranked.salary_currency,
							'show_salary', ranked.show_salary,
							'match_score', ranked.match_score
						)
						ORDER BY ranked.match_score DESC, ranked.id DESC
					)
					FROM (
						SELECT
							jo.id,
							jo.title,
							c.commercial_name AS company_name,
							jm.name AS modality_name,
							jt.name AS job_type_name,
							jo.salary_min,
							jo.salary_max,
							jo.salary_currency,
							jo.show_salary,
							ROUND((
								0.55 * (
									CASE
										WHEN cb.target_vec IS NOT NULL AND jov.embedding IS NOT NULL
										THEN GREATEST(0.0, LEAST(1.0, 1.0 - (jov.embedding <=> cb.target_vec)))
										ELSE 0.5
									END
								) +
								0.30 * COALESCE(
									(
										SELECT CASE
											WHEN SUM(CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END) = 0 THEN 0.5
											ELSE SUM(CASE WHEN us.id IS NOT NULL THEN (CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END) ELSE 0.0 END)
												/ SUM(CASE WHEN jos.is_mandatory THEN 2.0 ELSE 1.0 END)
										END
										FROM job_offer_skills jos
										LEFT JOIN user_skills us ON us.skill_id = jos.skill_id AND us.auth_id = cb.auth_id
										WHERE jos.job_offer_id = jo.id
									),
									0.5
								) +
								0.15 * (
									(
										(CASE WHEN cb.preferred_modality_id IS NULL THEN 0.5 WHEN cb.preferred_modality_id = jo.job_modality_id THEN 1.0 ELSE 0.0 END) +
										(CASE WHEN cb.preferred_job_type_id IS NULL THEN 0.5 WHEN cb.preferred_job_type_id = jo.job_type_id THEN 1.0 ELSE 0.0 END) +
										(CASE WHEN cb.expected_salary IS NULL OR COALESCE(jo.salary_max, jo.salary_min) IS NULL THEN 0.5 WHEN COALESCE(jo.salary_max, jo.salary_min) >= cb.expected_salary THEN 1.0 ELSE 0.25 END)
									) / 3.0
								)
							)::numeric, 4)::float8 AS match_score
						FROM job_offers jo
						JOIN status_job_offers sjo ON sjo.id = jo.status_job_offer_id AND sjo.name = ?
						JOIN companies c ON c.id = jo.company_id
						JOIN job_modalities jm ON jm.id = jo.job_modality_id
						JOIN job_types jt ON jt.id = jo.job_type_id
						LEFT JOIN job_offer_vectors jov ON jov.job_offer_id = jo.id
						WHERE jo.deleted_at IS NULL
						  AND jo.expiration_date >= CURRENT_DATE
						  AND (
							(cb.candidate_type = 'student' AND jo.for_students = true) OR
							(cb.candidate_type = 'graduate' AND jo.for_graduates = true) OR
							(cb.candidate_type = 'external' AND jo.for_externals = true)
						  )
						  AND NOT EXISTS (
							SELECT 1 FROM postulations p
							WHERE p.auth_id = cb.auth_id
							  AND p.job_offer_id = jo.id
							  AND p.deleted_at IS NULL
						  )
						  AND NOT EXISTS (
							SELECT 1 FROM job_interactions ji
							WHERE ji.auth_id = cb.auth_id
							  AND ji.job_offer_id = jo.id
							  AND ji.action IN ('dismiss', 'apply')
						  )
						  AND NOT EXISTS (
							SELECT 1 FROM job_recommendation_logs jrl
							WHERE jrl.auth_id = cb.auth_id
							  AND jrl.job_offer_id = jo.id
						  )
						ORDER BY match_score DESC, jo.publication_date DESC, jo.id DESC
						LIMIT ?
					) ranked
					WHERE ranked.match_score >= ?
				),
				'[]'::jsonb
			) AS offers_raw
		FROM candidate_batch cb
		ORDER BY cb.auth_id ASC
	`

	if err := r.db.WithContext(ctx).Raw(sql, StatusUserEnabled, lastAuthID, batchSize, StatusJobOfferPublished, topN, minScore).Find(&candidates).Error; err != nil {
		return nil, lastAuthID, 0, helper.TranslateDBError(err)
	}

	if len(candidates) == 0 {
		return []CandidateDigestPayload{}, lastAuthID, 0, nil
	}

	maxAuthID := candidates[len(candidates)-1].AuthID
	payloads := make([]CandidateDigestPayload, 0, len(candidates))

	for i := range candidates {
		if len(candidates[i].OffersRaw) > 0 && string(candidates[i].OffersRaw) != "null" {
			if err := json.Unmarshal(candidates[i].OffersRaw, &candidates[i].Offers); err != nil {
				return nil, maxAuthID, len(candidates), err
			}
		}
		if len(candidates[i].Offers) == 0 {
			continue
		}
		payloads = append(payloads, candidates[i])
	}

	return payloads, maxAuthID, len(candidates), nil
}

func (r *PostgresRepository) RecordSentRecommendations(ctx context.Context, logs []models.JobRecommendationLog) error {
	if len(logs) == 0 {
		return nil
	}
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "auth_id"}, {Name: "job_offer_id"}},
		DoNothing: true,
	}).Create(&logs).Error
	return helper.TranslateDBError(err)
}
