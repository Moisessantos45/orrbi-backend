package cvbuilder

import (
	"context"
	"encoding/json"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"

	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) WithTransaction(fn func(repo Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := &PostgresRepository{db: tx}
		return fn(txRepo)
	})
}

func (r *PostgresRepository) GetCandidateCVData(ctx context.Context, authID uint64) (*CandidateCVData, error) {
	var data CandidateCVData

	err := r.db.WithContext(ctx).
		Table("candidate_profiles").
		Select(`
			candidate_profiles.auth_id,
			auths.email,
			candidate_profiles.candidate_type,
			candidate_profiles.first_name,
			candidate_profiles.last_name,
			COALESCE(candidate_profiles.phone, '') AS phone,
			COALESCE(candidate_profiles.cell_phone, '') AS cell_phone,
			COALESCE(cities.name, '') AS city_name,
			COALESCE(states.name, '') AS state_name,
			COALESCE(countries.name, '') AS country_name,
			COALESCE(candidate_profiles.description, '') AS description,
			COALESCE(candidate_profiles.linkedin_url, '') AS linkedin_url,
			(
				SELECT jsonb_build_object(
					'campus_name', COALESCE(c.name, ''),
					'faculty_name', COALESCE(f.name, ''),
					'career_name', COALESCE(cr.name, ''),
					'semester', ap.semester,
					'graduation_year', ap.graduation_year
				)
				FROM academic_profiles ap
				LEFT JOIN campus c ON c.id = ap.campus_id
				LEFT JOIN faculties f ON f.id = ap.faculty_id
				LEFT JOIN careers cr ON cr.id = ap.career_id
				WHERE ap.candidate_profile_id = candidate_profiles.id
				  AND ap.deleted_at IS NULL
				LIMIT 1
			) AS academic_raw,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'name', s.name,
							'category', COALESCE(s.category, ''),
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
							'name', l.name,
							'level', ul.level
						)
						ORDER BY ul.level_rank DESC, l.name ASC
					)
					FROM user_languages ul
					JOIN languages l ON l.id = ul.language_id
					WHERE ul.auth_id = candidate_profiles.auth_id
				),
				'[]'::jsonb
			) AS languages_raw,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'title', t.title,
							'company_name', t.company_name,
							'position', t.position,
							'description', COALESCE(t.description, ''),
							'start_date', t.start_date,
							'end_date', t.end_date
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
		Joins("JOIN auths ON auths.id = candidate_profiles.auth_id AND auths.deleted_at IS NULL").
		Joins("LEFT JOIN countries ON countries.id = candidate_profiles.country_id").
		Joins("LEFT JOIN states ON states.id = candidate_profiles.state_id").
		Joins("LEFT JOIN cities ON cities.id = candidate_profiles.city_id").
		Where("candidate_profiles.deleted_at IS NULL AND candidate_profiles.auth_id = ?", authID).
		Find(&data).Error

	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if data.AuthID == 0 {
		return nil, nil
	}

	if len(data.AcademicRaw) > 0 && string(data.AcademicRaw) != "null" {
		var academic CVAcademicData
		if err := json.Unmarshal(data.AcademicRaw, &academic); err != nil {
			return nil, err
		}
		data.Academic = &academic
	}

	if len(data.SkillsRaw) > 0 && string(data.SkillsRaw) != "null" {
		if err := json.Unmarshal(data.SkillsRaw, &data.Skills); err != nil {
			return nil, err
		}
	} else {
		data.Skills = []CVSkillData{}
	}

	if len(data.LanguagesRaw) > 0 && string(data.LanguagesRaw) != "null" {
		if err := json.Unmarshal(data.LanguagesRaw, &data.Languages); err != nil {
			return nil, err
		}
	} else {
		data.Languages = []CVLanguageData{}
	}

	if len(data.TrajectoriesRaw) > 0 && string(data.TrajectoriesRaw) != "null" {
		if err := json.Unmarshal(data.TrajectoriesRaw, &data.Trajectories); err != nil {
			return nil, err
		}
	} else {
		data.Trajectories = []CVTrajectoryData{}
	}

	return &data, nil
}

func (r *PostgresRepository) GetAuthEmailByID(ctx context.Context, authID uint64) (string, error) {
	var email string
	err := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Select("email").
		Where("id = ? AND deleted_at IS NULL", authID).
		Take(&email).Error
	if err != nil {
		if helper.TranslateDBError(err) == errorsx.ErrNotFound {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return email, nil
}

func (r *PostgresRepository) CreateFile(ctx context.Context, file *models.File) error {
	if err := r.db.WithContext(ctx).Create(file).Error; err != nil {
		return helper.TranslateDBError(err)
	}
	return nil
}

func (r *PostgresRepository) UpdateCurriculumVitaeID(ctx context.Context, authID uint64, fileID uint64) error {
	res := r.db.WithContext(ctx).
		Model(&models.CandidateProfile{}).
		Where("auth_id = ? AND deleted_at IS NULL", authID).
		Update("curriculum_vitae_id", fileID)
	if res.Error != nil {
		return helper.TranslateDBError(res.Error)
	}
	if res.RowsAffected == 0 {
		return errorsx.NotFound("Perfil de candidato no encontrado")
	}
	return nil
}
