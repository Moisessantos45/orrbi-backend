package catalog

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"strings"

	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) ListSimple(ctx context.Context, table string, includeInactive bool) ([]CatalogItem, error) {
	items := make([]CatalogItem, 0)
	query := r.db.WithContext(ctx).
		Table(table).
		Select("id, name, active")
	if !includeInactive {
		query = query.Where("active = ?", true)
	}
	if err := query.Order("name ASC").Scan(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) ListStates(ctx context.Context, countryID uint64, includeInactive bool) ([]StateItem, error) {
	items := make([]StateItem, 0)
	query := r.db.WithContext(ctx).
		Table("states").
		Select("id, country_id, name, active")
	if countryID > 0 {
		query = query.Where("country_id = ?", countryID)
	}
	if !includeInactive {
		query = query.Where("active = ?", true)
	}
	if err := query.Order("name ASC").Scan(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) ListCities(ctx context.Context, stateID uint64, includeInactive bool) ([]CityItem, error) {
	items := make([]CityItem, 0)
	query := r.db.WithContext(ctx).
		Table("cities").
		Select("id, state_id, name, active")
	if stateID > 0 {
		query = query.Where("state_id = ?", stateID)
	}
	if !includeInactive {
		query = query.Where("active = ?", true)
	}
	if err := query.Order("name ASC").Scan(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) ListCareers(ctx context.Context, facultyID uint64, includeInactive bool) ([]CareerItem, error) {
	items := make([]CareerItem, 0)
	query := r.db.WithContext(ctx).
		Table("careers").
		Select("id, faculty_id, name, active")
	if facultyID > 0 {
		query = query.Where("faculty_id = ?", facultyID)
	}
	if !includeInactive {
		query = query.Where("active = ?", true)
	}
	if err := query.Order("name ASC").Scan(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) ListSkills(ctx context.Context, category string, search string, includeInactive bool) ([]SkillItem, error) {
	items := make([]SkillItem, 0)
	query := r.db.WithContext(ctx).
		Table("skills").
		Select("id, name, category, active")

	if !includeInactive {
		query = query.Where("active = ?", true)
	}
	if cat := strings.ToLower(strings.TrimSpace(category)); cat != "" {
		query = query.Where("category = ?", cat)
	}
	if q := strings.TrimSpace(search); q != "" {
		query = query.Where("name ILIKE ?", "%"+q+"%")
	}

	if err := query.Order("name ASC").Scan(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) CreateCountry(ctx context.Context, entity *models.Country) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) CreateState(ctx context.Context, entity *models.State) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) CreateCity(ctx context.Context, entity *models.City) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) CreateCampus(ctx context.Context, entity *models.Campus) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) CreateFaculty(ctx context.Context, entity *models.Faculty) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) CreateCareer(ctx context.Context, entity *models.Career) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) CreatePosition(ctx context.Context, entity *models.Position) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) CreateLanguage(ctx context.Context, entity *models.Language) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) CreateSkill(ctx context.Context, entity *models.Skill) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(entity).Error)
}

func (r *PostgresRepository) UpdateByID(ctx context.Context, table string, id uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Table(table).
		Where("id = ?", id).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) SetActiveByID(ctx context.Context, table string, id uint64, active bool) error {
	result := r.db.WithContext(ctx).
		Table(table).
		Where("id = ?", id).
		Update("active", active)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}
