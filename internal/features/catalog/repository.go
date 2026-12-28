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
	if err := query.Order("name ASC").Find(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) ListCountries(ctx context.Context, search string, includeInactive bool, offset int, limit int) ([]CatalogItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).Table("countries")
	if !includeInactive {
		baseQuery = baseQuery.Where("active = ?", true)
	}
	if q := strings.TrimSpace(search); q != "" {
		baseQuery = baseQuery.Where("name ILIKE ?", "%"+q+"%")
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []CatalogItem{}, 0, nil
	}

	var items []CatalogItem
	if err := dataSession.Select("id, name, active").
		Order("name ASC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	return items, totalCount, nil
}

func (r *PostgresRepository) ListStates(ctx context.Context, countryID uint64, search string, includeInactive bool, offset int, limit int) ([]StateItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).Table("states")
	if countryID > 0 {
		baseQuery = baseQuery.Where("country_id = ?", countryID)
	}
	if !includeInactive {
		baseQuery = baseQuery.Where("active = ?", true)
	}
	if q := strings.TrimSpace(search); q != "" {
		baseQuery = baseQuery.Where("name ILIKE ?", "%"+q+"%")
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []StateItem{}, 0, nil
	}

	var items []StateItem
	if err := dataSession.Select("id, country_id, name, active").
		Order("name ASC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	return items, totalCount, nil
}

func (r *PostgresRepository) ListCities(ctx context.Context, stateID uint64, search string, includeInactive bool, offset int, limit int) ([]CityItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).Table("cities")
	if stateID > 0 {
		baseQuery = baseQuery.Where("state_id = ?", stateID)
	}
	if !includeInactive {
		baseQuery = baseQuery.Where("active = ?", true)
	}
	if q := strings.TrimSpace(search); q != "" {
		baseQuery = baseQuery.Where("name ILIKE ?", "%"+q+"%")
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []CityItem{}, 0, nil
	}

	var items []CityItem
	if err := dataSession.Select("id, state_id, name, active").
		Order("name ASC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	return items, totalCount, nil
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
	if err := query.Order("name ASC").Find(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) ListSkills(ctx context.Context, category string, search string, includeInactive bool, offset int, limit int) ([]SkillItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).Table("skills")
	if !includeInactive {
		baseQuery = baseQuery.Where("active = ?", true)
	}
	if cat := strings.ToLower(strings.TrimSpace(category)); cat != "" {
		baseQuery = baseQuery.Where("category = ?", cat)
	}
	if q := strings.TrimSpace(search); q != "" {
		baseQuery = baseQuery.Where("name ILIKE ?", "%"+q+"%")
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []SkillItem{}, 0, nil
	}

	var items []SkillItem
	if err := dataSession.Select("id, name, category, active").
		Order("name ASC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	return items, totalCount, nil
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
