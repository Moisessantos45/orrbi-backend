package embeddings

import (
	"context"
	"encoding/json"
	"orrbi/internal/models"
	"orrbi/internal/shared/helper"
	"time"

	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetCandidatePromptData(ctx context.Context, authID uint64) (*CandidatePromptData, error) {
	var data CandidatePromptData

	err := r.db.WithContext(ctx).
		Table("candidate_profiles").
		Select(`
			candidate_profiles.auth_id,
			candidate_profiles.candidate_type,
			COALESCE(careers.name, '') AS career_name,
			COALESCE(candidate_profiles.description, '') AS description,
			COALESCE(candidate_matches.content_hash, '') AS content_hash,
			(candidate_matches.base_vector IS NOT NULL) AS has_base_vector,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'name', s.name,
							'level', us.level
						)
						ORDER BY us.level DESC, s.name ASC
					)
					FROM user_skills us
					JOIN skills s ON s.id = us.skill_id
					WHERE us.auth_id = candidate_profiles.auth_id
				),
				'[]'::jsonb
			) AS skills_raw,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'title', t.title,
							'company_name', t.company_name,
							'position', t.position,
							'description', t.description
						)
						ORDER BY t.start_date DESC
					)
					FROM trajectories t
					WHERE t.auth_id = candidate_profiles.auth_id
					  AND t.deleted_at IS NULL
				),
				'[]'::jsonb
			) AS trajectories_raw
		`).
		Joins("LEFT JOIN academic_profiles ap ON ap.candidate_profile_id = candidate_profiles.id AND ap.deleted_at IS NULL").
		Joins("LEFT JOIN careers ON careers.id = ap.career_id").
		Joins("LEFT JOIN candidate_matches ON candidate_matches.auth_id = candidate_profiles.auth_id").
		Where("candidate_profiles.auth_id = ? AND candidate_profiles.deleted_at IS NULL", authID).
		Find(&data).Error

	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if data.AuthID == 0 {
		return nil, nil
	}

	if len(data.SkillsRaw) > 0 && string(data.SkillsRaw) != "null" {
		if err := json.Unmarshal(data.SkillsRaw, &data.Skills); err != nil {
			return nil, err
		}
	} else {
		data.Skills = []CandidateSkillPromptItem{}
	}

	if len(data.TrajectoriesRaw) > 0 && string(data.TrajectoriesRaw) != "null" {
		if err := json.Unmarshal(data.TrajectoriesRaw, &data.Trajectories); err != nil {
			return nil, err
		}
	} else {
		data.Trajectories = []CandidateTrajectoryPromptItem{}
	}

	return &data, nil
}

func (r *Repository) UpsertCandidateBaseVector(ctx context.Context, authID uint64, contentHash string, vec pgvector.Vector) error {
	now := time.Now()
	record := &models.CandidateMatch{
		AuthID:         authID,
		ContentHash:    contentHash,
		BaseVector:     &vec,
		InterestVector: &vec,
		UpdatedAt:      now,
	}

	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "auth_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"content_hash":    contentHash,
			"base_vector":     vec,
			"interest_vector": gorm.Expr("COALESCE(candidate_matches.interest_vector, ?)", vec),
			"updated_at":      now,
		}),
	}).Create(record).Error

	return helper.TranslateDBError(err)
}

func (r *Repository) GetJobOfferPromptData(ctx context.Context, jobOfferID uint64) (*JobOfferPromptData, error) {
	var data JobOfferPromptData

	err := r.db.WithContext(ctx).
		Table("job_offers").
		Select(`
			job_offers.id AS job_offer_id,
			job_offers.title,
			COALESCE(job_offers.description, '') AS description,
			COALESCE(job_offers.responsibilities, '') AS responsibilities,
			COALESCE(job_offers.skills_required, '') AS skills_required,
			COALESCE(job_offer_vectors.content_hash, '') AS content_hash,
			(job_offer_vectors.embedding IS NOT NULL) AS has_embedding,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'name', s.name,
							'is_mandatory', jos.is_mandatory
						)
						ORDER BY jos.is_mandatory DESC, s.name ASC
					)
					FROM job_offer_skills jos
					JOIN skills s ON s.id = jos.skill_id
					WHERE jos.job_offer_id = job_offers.id
				),
				'[]'::jsonb
			) AS skills_raw
		`).
		Joins("LEFT JOIN job_offer_vectors ON job_offer_vectors.job_offer_id = job_offers.id").
		Where("job_offers.id = ? AND job_offers.deleted_at IS NULL", jobOfferID).
		Find(&data).Error

	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if data.JobOfferID == 0 {
		return nil, nil
	}

	if len(data.SkillsRaw) > 0 && string(data.SkillsRaw) != "null" {
		if err := json.Unmarshal(data.SkillsRaw, &data.Skills); err != nil {
			return nil, err
		}
	} else {
		data.Skills = []JobOfferSkillPromptItem{}
	}

	return &data, nil
}

func (r *Repository) UpsertJobOfferVector(ctx context.Context, jobOfferID uint64, contentHash string, vec pgvector.Vector) error {
	now := time.Now()
	record := &models.JobOfferVector{
		JobOfferID:  jobOfferID,
		ContentHash: contentHash,
		Embedding:   &vec,
		UpdatedAt:   now,
	}

	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "job_offer_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"content_hash": contentHash,
			"embedding":    vec,
			"updated_at":   now,
		}),
	}).Create(record).Error

	return helper.TranslateDBError(err)
}
