package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const catalogCacheTTL = 30 * time.Minute

type UseCase struct {
	repo Repository
	rd   *redis.Client
}

func NewUseCase(repo Repository, rd *redis.Client) Service {
	return &UseCase{
		repo: repo,
		rd:   rd,
	}
}

func getCached[T any](ctx context.Context, rd *redis.Client, key string) ([]T, bool) {
	if rd == nil {
		return nil, false
	}
	raw, err := rd.Get(ctx, key).Result()
	if err != nil || raw == "" {
		return nil, false
	}
	var items []T
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, false
	}
	return items, true
}

func setCached[T any](ctx context.Context, rd *redis.Client, key string, items []T) {
	if rd == nil {
		return
	}
	raw, err := json.Marshal(items)
	if err == nil {
		_ = rd.Set(ctx, key, raw, catalogCacheTTL).Err()
	}
}

func (uc *UseCase) invalidatePrefix(ctx context.Context, prefix string) {
	if uc.rd == nil {
		return
	}
	var cursor uint64
	pattern := prefix + "*"
	for {
		keys, nextCursor, err := uc.rd.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return
		}
		if len(keys) > 0 {
			_ = uc.rd.Del(ctx, keys...).Err()
		}
		if nextCursor == 0 {
			return
		}
		cursor = nextCursor
	}
}

func (uc *UseCase) listSimpleCached(ctx context.Context, table string, includeInactive bool) ([]CatalogItem, error) {
	key := fmt.Sprintf("catalog:%s:%t", table, includeInactive)
	if cached, ok := getCached[CatalogItem](ctx, uc.rd, key); ok {
		return cached, nil
	}
	items, err := uc.repo.ListSimple(ctx, table, includeInactive)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, key, items)
	return items, nil
}

func getCachedValue[T any](ctx context.Context, rd *redis.Client, key string) (*T, bool) {
	if rd == nil {
		return nil, false
	}
	raw, err := rd.Get(ctx, key).Result()
	if err != nil || raw == "" {
		return nil, false
	}
	var val T
	if err := json.Unmarshal([]byte(raw), &val); err != nil {
		return nil, false
	}
	return &val, true
}

func setCachedValue[T any](ctx context.Context, rd *redis.Client, key string, val *T) {
	if rd == nil || val == nil {
		return
	}
	raw, err := json.Marshal(val)
	if err == nil {
		_ = rd.Set(ctx, key, raw, catalogCacheTTL).Err()
	}
}

func normalizePageParams(page int, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func (uc *UseCase) ListCountries(ctx context.Context, search string, includeInactive bool, page int, pageSize int) (*PaginatedCatalogItems, error) {
	page, pageSize = normalizePageParams(page, pageSize)
	q := strings.TrimSpace(search)

	cacheKey := fmt.Sprintf("catalog:countries:%t:%d:%d", includeInactive, page, pageSize)
	if q == "" {
		if cached, ok := getCachedValue[PaginatedCatalogItems](ctx, uc.rd, cacheKey); ok {
			return cached, nil
		}
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListCountries(ctx, q, includeInactive, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	res := &PaginatedCatalogItems{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}
	if q == "" {
		setCachedValue(ctx, uc.rd, cacheKey, res)
	}
	return res, nil
}

func (uc *UseCase) CreateCountry(ctx context.Context, input CreateNameInput) (*CatalogItem, error) {
	entity, err := NewCountry(input.Name)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateCountry(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:countries:")
	return &CatalogItem{ID: entity.ID, Name: entity.Name, Active: entity.Active}, nil
}

func (uc *UseCase) UpdateCountry(ctx context.Context, id uint64, input UpdateNameInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	name, err := validateName(input.Name, 2, 100)
	if err != nil {
		return err
	}
	if err := uc.repo.UpdateByID(ctx, "countries", id, map[string]any{"name": name}); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:countries:")
	return nil
}

func (uc *UseCase) SetCountryActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "countries", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:countries:")
	return nil
}

func (uc *UseCase) ListStates(ctx context.Context, countryID uint64, search string, includeInactive bool, page int, pageSize int) (*PaginatedStates, error) {
	page, pageSize = normalizePageParams(page, pageSize)
	q := strings.TrimSpace(search)

	cacheKey := fmt.Sprintf("catalog:states:%d:%t:%d:%d", countryID, includeInactive, page, pageSize)
	if q == "" {
		if cached, ok := getCachedValue[PaginatedStates](ctx, uc.rd, cacheKey); ok {
			return cached, nil
		}
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListStates(ctx, countryID, q, includeInactive, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	res := &PaginatedStates{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}
	if q == "" {
		setCachedValue(ctx, uc.rd, cacheKey, res)
	}
	return res, nil
}

func (uc *UseCase) CreateState(ctx context.Context, input CreateStateInput) (*StateItem, error) {
	entity, err := NewState(input.CountryID, input.Name)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateState(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:states:")
	return &StateItem{ID: entity.ID, CountryID: entity.CountryID, Name: entity.Name, Active: entity.Active}, nil
}

func (uc *UseCase) UpdateState(ctx context.Context, id uint64, input UpdateStateInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	data, err := BuildStateUpdateData(input)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}
	if err := uc.repo.UpdateByID(ctx, "states", id, data); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:states:")
	return nil
}

func (uc *UseCase) SetStateActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "states", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:states:")
	return nil
}

func (uc *UseCase) ListCities(ctx context.Context, stateID uint64, search string, includeInactive bool, page int, pageSize int) (*PaginatedCities, error) {
	page, pageSize = normalizePageParams(page, pageSize)
	q := strings.TrimSpace(search)

	cacheKey := fmt.Sprintf("catalog:cities:%d:%t:%d:%d", stateID, includeInactive, page, pageSize)
	if q == "" {
		if cached, ok := getCachedValue[PaginatedCities](ctx, uc.rd, cacheKey); ok {
			return cached, nil
		}
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListCities(ctx, stateID, q, includeInactive, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	res := &PaginatedCities{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}
	if q == "" {
		setCachedValue(ctx, uc.rd, cacheKey, res)
	}
	return res, nil
}

func (uc *UseCase) CreateCity(ctx context.Context, input CreateCityInput) (*CityItem, error) {
	entity, err := NewCity(input.StateID, input.Name)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateCity(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:cities:")
	return &CityItem{ID: entity.ID, StateID: entity.StateID, Name: entity.Name, Active: entity.Active}, nil
}

func (uc *UseCase) UpdateCity(ctx context.Context, id uint64, input UpdateCityInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	data, err := BuildCityUpdateData(input)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}
	if err := uc.repo.UpdateByID(ctx, "cities", id, data); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:cities:")
	return nil
}

func (uc *UseCase) SetCityActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "cities", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:cities:")
	return nil
}

func (uc *UseCase) ListCampuses(ctx context.Context, includeInactive bool) ([]CatalogItem, error) {
	return uc.listSimpleCached(ctx, "campus", includeInactive)
}

func (uc *UseCase) CreateCampus(ctx context.Context, input CreateNameInput) (*CatalogItem, error) {
	entity, err := NewCampus(input.Name)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateCampus(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:campus:")
	return &CatalogItem{ID: entity.ID, Name: entity.Name, Active: entity.Active}, nil
}

func (uc *UseCase) UpdateCampus(ctx context.Context, id uint64, input UpdateNameInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	name, err := validateName(input.Name, 2, 150)
	if err != nil {
		return err
	}
	if err := uc.repo.UpdateByID(ctx, "campus", id, map[string]any{"name": name}); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:campus:")
	return nil
}

func (uc *UseCase) SetCampusActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "campus", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:campus:")
	return nil
}

func (uc *UseCase) ListFaculties(ctx context.Context, includeInactive bool) ([]CatalogItem, error) {
	return uc.listSimpleCached(ctx, "faculties", includeInactive)
}

func (uc *UseCase) CreateFaculty(ctx context.Context, input CreateNameInput) (*CatalogItem, error) {
	entity, err := NewFaculty(input.Name)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateFaculty(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:faculties:")
	return &CatalogItem{ID: entity.ID, Name: entity.Name, Active: entity.Active}, nil
}

func (uc *UseCase) UpdateFaculty(ctx context.Context, id uint64, input UpdateNameInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	name, err := validateName(input.Name, 2, 150)
	if err != nil {
		return err
	}
	if err := uc.repo.UpdateByID(ctx, "faculties", id, map[string]any{"name": name}); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:faculties:")
	return nil
}

func (uc *UseCase) SetFacultyActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "faculties", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:faculties:")
	return nil
}

func (uc *UseCase) ListCareers(ctx context.Context, facultyID uint64, includeInactive bool) ([]CareerItem, error) {
	key := fmt.Sprintf("catalog:careers:%d:%t", facultyID, includeInactive)
	if cached, ok := getCached[CareerItem](ctx, uc.rd, key); ok {
		return cached, nil
	}
	items, err := uc.repo.ListCareers(ctx, facultyID, includeInactive)
	if err != nil {
		return nil, err
	}
	setCached(ctx, uc.rd, key, items)
	return items, nil
}

func (uc *UseCase) CreateCareer(ctx context.Context, input CreateCareerInput) (*CareerItem, error) {
	entity, err := NewCareer(input.FacultyID, input.Name)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateCareer(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:careers:")
	return &CareerItem{ID: entity.ID, FacultyID: entity.FacultyID, Name: entity.Name, Active: entity.Active}, nil
}

func (uc *UseCase) UpdateCareer(ctx context.Context, id uint64, input UpdateCareerInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	data, err := BuildCareerUpdateData(input)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}
	if err := uc.repo.UpdateByID(ctx, "careers", id, data); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:careers:")
	return nil
}

func (uc *UseCase) SetCareerActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "careers", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:careers:")
	return nil
}

func (uc *UseCase) ListPositions(ctx context.Context, includeInactive bool) ([]CatalogItem, error) {
	return uc.listSimpleCached(ctx, "positions", includeInactive)
}

func (uc *UseCase) CreatePosition(ctx context.Context, input CreateNameInput) (*CatalogItem, error) {
	entity, err := NewPosition(input.Name)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreatePosition(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:positions:")
	return &CatalogItem{ID: entity.ID, Name: entity.Name, Active: entity.Active}, nil
}

func (uc *UseCase) UpdatePosition(ctx context.Context, id uint64, input UpdateNameInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	name, err := validateName(input.Name, 2, 150)
	if err != nil {
		return err
	}
	if err := uc.repo.UpdateByID(ctx, "positions", id, map[string]any{"name": name}); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:positions:")
	return nil
}

func (uc *UseCase) SetPositionActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "positions", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:positions:")
	return nil
}

func (uc *UseCase) ListLanguages(ctx context.Context, includeInactive bool) ([]CatalogItem, error) {
	return uc.listSimpleCached(ctx, "languages", includeInactive)
}

func (uc *UseCase) CreateLanguage(ctx context.Context, input CreateNameInput) (*CatalogItem, error) {
	entity, err := NewLanguage(input.Name)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateLanguage(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:languages:")
	return &CatalogItem{ID: entity.ID, Name: entity.Name, Active: entity.Active}, nil
}

func (uc *UseCase) UpdateLanguage(ctx context.Context, id uint64, input UpdateNameInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	name, err := validateName(input.Name, 2, 100)
	if err != nil {
		return err
	}
	if err := uc.repo.UpdateByID(ctx, "languages", id, map[string]any{"name": name}); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:languages:")
	return nil
}

func (uc *UseCase) SetLanguageActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "languages", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:languages:")
	return nil
}

func (uc *UseCase) ListSkills(ctx context.Context, category string, query string, includeInactive bool, page int, pageSize int) (*PaginatedSkills, error) {
	page, pageSize = normalizePageParams(page, pageSize)
	cat := strings.ToLower(strings.TrimSpace(category))
	q := strings.TrimSpace(query)

	cacheKey := fmt.Sprintf("catalog:skills:%s:%t:%d:%d", cat, includeInactive, page, pageSize)
	if q == "" {
		if cached, ok := getCachedValue[PaginatedSkills](ctx, uc.rd, cacheKey); ok {
			return cached, nil
		}
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListSkills(ctx, cat, q, includeInactive, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	res := &PaginatedSkills{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}
	if q == "" {
		setCachedValue(ctx, uc.rd, cacheKey, res)
	}
	return res, nil
}

func (uc *UseCase) CreateSkill(ctx context.Context, input CreateSkillInput) (*SkillItem, error) {
	entity, err := NewSkill(input.Name, input.Category)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.CreateSkill(ctx, entity); err != nil {
		return nil, err
	}
	uc.invalidatePrefix(ctx, "catalog:skills:")
	return &SkillItem{ID: entity.ID, Name: entity.Name, Category: entity.Category, Active: entity.Active}, nil
}

func (uc *UseCase) UpdateSkill(ctx context.Context, id uint64, input UpdateSkillInput) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	data, err := BuildSkillUpdateData(input)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}
	if err := uc.repo.UpdateByID(ctx, "skills", id, data); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:skills:")
	return nil
}

func (uc *UseCase) SetSkillActive(ctx context.Context, id uint64, active bool) error {
	if id == 0 {
		return errorsx.BadRequest("ID inválido")
	}
	if err := uc.repo.SetActiveByID(ctx, "skills", id, active); err != nil {
		return err
	}
	uc.invalidatePrefix(ctx, "catalog:skills:")
	return nil
}

func (uc *UseCase) ListJobModalities(ctx context.Context, includeInactive bool) ([]CatalogItem, error) {
	return uc.listSimpleCached(ctx, "job_modalities", includeInactive)
}

func (uc *UseCase) ListJobTypes(ctx context.Context, includeInactive bool) ([]CatalogItem, error) {
	return uc.listSimpleCached(ctx, "job_types", includeInactive)
}
