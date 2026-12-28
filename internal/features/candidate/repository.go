package candidate

import (
	"context"
	"encoding/json"
	"errors"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *PostgresRepository) GetAuthRoleByID(ctx context.Context, authID uint64) (string, error) {
	var roleName string
	err := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Select("roles.name").
		Joins("JOIN roles ON roles.id = auths.role_id").
		Where("auths.id = ?", authID).
		Take(&roleName).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return roleName, nil
}

func (r *PostgresRepository) GetProfileIDByAuthID(ctx context.Context, authID uint64) (uint64, error) {
	var profileID uint64
	err := r.db.WithContext(ctx).
		Model(&models.CandidateProfile{}).
		Select("id").
		Where("auth_id = ?", authID).
		Take(&profileID).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return profileID, nil
}

func (r *PostgresRepository) getDetailsWhere(ctx context.Context, whereClause string, args ...any) (*CandidateProfileDetail, error) {
	var detail CandidateProfileDetail

	err := r.db.WithContext(ctx).
		Table("candidate_profiles").
		Select(`
			candidate_profiles.id,
			candidate_profiles.auth_id,
			auths.email,
			candidate_profiles.candidate_type,
			candidate_profiles.first_name,
			candidate_profiles.last_name,
			candidate_profiles.country_id,
			COALESCE(countries.name, '') AS country_name,
			candidate_profiles.state_id,
			COALESCE(states.name, '') AS state_name,
			candidate_profiles.city_id,
			COALESCE(cities.name, '') AS city_name,
			candidate_profiles.curp,
			candidate_profiles.immigration_number,
			candidate_profiles.phone,
			candidate_profiles.cell_phone,
			candidate_profiles.sex,
			candidate_profiles.birth_date,
			candidate_profiles.street,
			candidate_profiles.external_number,
			candidate_profiles.internal_number,
			candidate_profiles.description,
			candidate_profiles.linkedin_url,
			COALESCE(avatar_files.slug, '') AS avatar_slug,
			COALESCE(cv_files.slug, '') AS cv_slug,
			candidate_matches.preferred_modality_id,
			candidate_matches.preferred_job_type_id,
			candidate_matches.expected_salary,
			COALESCE(candidate_matches.receive_recommendations, FALSE) AS receive_recommendations,
			(
				SELECT jsonb_build_object(
					'id', ap.id,
					'campus_id', ap.campus_id,
					'campus_name', c.name,
					'faculty_id', ap.faculty_id,
					'faculty_name', f.name,
					'career_id', ap.career_id,
					'career_name', cr.name,
					'key_unique', ap.key_unique,
					'semester', ap.semester,
					'graduation_year', ap.graduation_year
				)
				FROM academic_profiles ap
				JOIN campus c ON c.id = ap.campus_id
				JOIN faculties f ON f.id = ap.faculty_id
				JOIN careers cr ON cr.id = ap.career_id
				WHERE ap.candidate_profile_id = candidate_profiles.id
				  AND ap.deleted_at IS NULL
				LIMIT 1
			) AS academic_raw
		`).
		Joins("JOIN auths ON auths.id = candidate_profiles.auth_id").
		Joins("LEFT JOIN countries ON countries.id = candidate_profiles.country_id").
		Joins("LEFT JOIN states ON states.id = candidate_profiles.state_id").
		Joins("LEFT JOIN cities ON cities.id = candidate_profiles.city_id").
		Joins("LEFT JOIN files AS avatar_files ON avatar_files.id = candidate_profiles.avatar_id").
		Joins("LEFT JOIN files AS cv_files ON cv_files.id = candidate_profiles.curriculum_vitae_id").
		Joins("LEFT JOIN candidate_matches ON candidate_matches.auth_id = candidate_profiles.auth_id").
		Where("candidate_profiles.deleted_at IS NULL").
		Where(whereClause, args...).
		Find(&detail).Error

	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	if detail.ID == 0 {
		return nil, nil
	}

	if len(detail.AcademicRaw) > 0 && string(detail.AcademicRaw) != "null" {
		var academic AcademicDetail
		if err := json.Unmarshal(detail.AcademicRaw, &academic); err != nil {
			return nil, err
		}
		detail.AcademicProfile = &academic
	}

	return &detail, nil
}

func (r *PostgresRepository) GetByAuthID(ctx context.Context, authID uint64) (*CandidateProfileDetail, error) {
	return r.getDetailsWhere(ctx, "candidate_profiles.auth_id = ?", authID)
}

func (r *PostgresRepository) GetSkillsByAuthID(ctx context.Context, authID uint64) ([]CandidateSkillDetail, error) {
	skills := make([]CandidateSkillDetail, 0)
	err := r.db.WithContext(ctx).
		Table("user_skills").
		Select(`
			user_skills.id,
			user_skills.skill_id,
			skills.name AS skill_name,
			skills.category,
			user_skills.level
		`).
		Joins("JOIN skills ON skills.id = user_skills.skill_id").
		Where("user_skills.auth_id = ?", authID).
		Order("user_skills.level DESC, skills.name ASC").
		Find(&skills).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return skills, nil
}

func (r *PostgresRepository) GetLanguagesByAuthID(ctx context.Context, authID uint64) ([]CandidateLanguageDetail, error) {
	languages := make([]CandidateLanguageDetail, 0)
	err := r.db.WithContext(ctx).
		Table("user_languages").
		Select(`
			user_languages.id,
			user_languages.language_id,
			languages.name AS language_name,
			user_languages.level,
			user_languages.level_rank
		`).
		Joins("JOIN languages ON languages.id = user_languages.language_id").
		Where("user_languages.auth_id = ?", authID).
		Order("user_languages.level_rank DESC, languages.name ASC").
		Find(&languages).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return languages, nil
}

func (r *PostgresRepository) GetTrajectoriesByAuthID(ctx context.Context, authID uint64) ([]TrajectoryDetail, error) {
	trajectories := make([]TrajectoryDetail, 0)
	err := r.db.WithContext(ctx).
		Table("trajectories").
		Select("id, title, company_name, position, description, start_date, end_date").
		Where("auth_id = ? AND deleted_at IS NULL", authID).
		Order("start_date DESC").
		Find(&trajectories).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return trajectories, nil
}

func (r *PostgresRepository) AddSkill(ctx context.Context, skill *models.UserSkill) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(skill).Error)
}

func (r *PostgresRepository) UpdateSkillLevel(ctx context.Context, authID uint64, id uint64, level uint8) error {
	result := r.db.WithContext(ctx).
		Model(&models.UserSkill{}).
		Where("id = ? AND auth_id = ?", id, authID).
		Update("level", level)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) DeleteSkill(ctx context.Context, authID uint64, id uint64) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND auth_id = ?", id, authID).
		Delete(&models.UserSkill{})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) AddLanguage(ctx context.Context, language *models.UserLanguage) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(language).Error)
}

func (r *PostgresRepository) UpdateLanguageLevel(ctx context.Context, authID uint64, id uint64, level string, levelRank uint8) error {
	result := r.db.WithContext(ctx).
		Model(&models.UserLanguage{}).
		Where("id = ? AND auth_id = ?", id, authID).
		Updates(map[string]any{
			"level":      level,
			"level_rank": levelRank,
		})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) DeleteLanguage(ctx context.Context, authID uint64, id uint64) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND auth_id = ?", id, authID).
		Delete(&models.UserLanguage{})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateTrajectory(ctx context.Context, trajectory *models.Trajectory) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(trajectory).Error)
}

func (r *PostgresRepository) UpdateTrajectory(ctx context.Context, authID uint64, id uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.Trajectory{}).
		Where("id = ? AND auth_id = ?", id, authID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) DeleteTrajectory(ctx context.Context, authID uint64, id uint64) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND auth_id = ?", id, authID).
		Delete(&models.Trajectory{})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateProfile(ctx context.Context, profile *models.CandidateProfile) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(profile).Error)
}

func (r *PostgresRepository) CreateAcademicProfile(ctx context.Context, academic *models.AcademicProfile) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(academic).Error)
}

func (r *PostgresRepository) CreateCandidateMatch(ctx context.Context, match *models.CandidateMatch) error {
	return helper.TranslateDBError(
		r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(match).Error,
	)
}

func (r *PostgresRepository) UpdateProfile(ctx context.Context, authID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.CandidateProfile{}).
		Where("auth_id = ?", authID).
		Updates(data)

	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}

	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}

	return nil
}

func (r *PostgresRepository) UpdateAcademicProfile(ctx context.Context, candidateProfileID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.AcademicProfile{}).
		Where("candidate_profile_id = ?", candidateProfileID).
		Updates(data)

	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}

	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}

	return nil
}

func (r *PostgresRepository) UpsertCandidateMatch(ctx context.Context, authID uint64, data map[string]any) error {
	match := &models.CandidateMatch{AuthID: authID}
	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(match).Error; err != nil {
		return helper.TranslateDBError(err)
	}

	return helper.TranslateDBError(
		r.db.WithContext(ctx).Model(&models.CandidateMatch{}).Where("auth_id = ?", authID).Updates(data).Error,
	)
}

func (r *PostgresRepository) SetFullProfile(ctx context.Context, authID uint64, complete bool) error {
	return helper.TranslateDBError(
		r.db.WithContext(ctx).Model(&models.Auth{}).Where("id = ?", authID).Update("full_profile", complete).Error,
	)
}

func (r *PostgresRepository) CreateFile(ctx context.Context, file *models.File) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(file).Error)
}

func (r *PostgresRepository) UpdateAvatarID(ctx context.Context, authID uint64, fileID uint64) error {
	result := r.db.WithContext(ctx).
		Model(&models.CandidateProfile{}).
		Where("auth_id = ?", authID).
		Update("avatar_id", fileID)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateCurriculumVitaeID(ctx context.Context, authID uint64, fileID uint64) error {
	result := r.db.WithContext(ctx).
		Model(&models.CandidateProfile{}).
		Where("auth_id = ?", authID).
		Update("curriculum_vitae_id", fileID)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}
