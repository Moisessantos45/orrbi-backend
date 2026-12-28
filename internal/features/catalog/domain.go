package catalog

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"strings"
)

type CatalogItem struct {
	ID     uint64 `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type StateItem struct {
	ID        uint64 `json:"id"`
	CountryID uint64 `json:"country_id"`
	Name      string `json:"name"`
	Active    bool   `json:"active"`
}

type CityItem struct {
	ID      uint64 `json:"id"`
	StateID uint64 `json:"state_id"`
	Name    string `json:"name"`
	Active  bool   `json:"active"`
}

type CareerItem struct {
	ID        uint64 `json:"id"`
	FacultyID uint64 `json:"faculty_id"`
	Name      string `json:"name"`
	Active    bool   `json:"active"`
}

type SkillItem struct {
	ID       uint64 `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Active   bool   `json:"active"`
}

type PaginatedCatalogItems struct {
	Data     []CatalogItem     `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type PaginatedStates struct {
	Data     []StateItem       `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type PaginatedCities struct {
	Data     []CityItem        `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type PaginatedSkills struct {
	Data     []SkillItem       `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type CreateNameInput struct {
	Name string `json:"name" binding:"required,min=2,max=150"`
}

type UpdateNameInput struct {
	Name string `json:"name" binding:"required,min=2,max=150"`
}

type SetActiveInput struct {
	Active *bool `json:"active" binding:"required"`
}

type CreateStateInput struct {
	CountryID uint64 `json:"country_id" binding:"required"`
	Name      string `json:"name" binding:"required,min=2,max=100"`
}

type UpdateStateInput struct {
	CountryID *uint64 `json:"country_id,omitempty"`
	Name      *string `json:"name,omitempty" binding:"omitempty,min=2,max=100"`
}

type CreateCityInput struct {
	StateID uint64 `json:"state_id" binding:"required"`
	Name    string `json:"name" binding:"required,min=2,max=100"`
}

type UpdateCityInput struct {
	StateID *uint64 `json:"state_id,omitempty"`
	Name    *string `json:"name,omitempty" binding:"omitempty,min=2,max=100"`
}

type CreateCareerInput struct {
	FacultyID uint64 `json:"faculty_id" binding:"required"`
	Name      string `json:"name" binding:"required,min=2,max=150"`
}

type UpdateCareerInput struct {
	FacultyID *uint64 `json:"faculty_id,omitempty"`
	Name      *string `json:"name,omitempty" binding:"omitempty,min=2,max=150"`
}

type CreateSkillInput struct {
	Name     string `json:"name" binding:"required,min=1,max=100"`
	Category string `json:"category" binding:"omitempty,max=50"`
}

type UpdateSkillInput struct {
	Name     *string `json:"name,omitempty" binding:"omitempty,min=1,max=100"`
	Category *string `json:"category,omitempty" binding:"omitempty,max=50"`
}

type Repository interface {
	ListSimple(ctx context.Context, table string, includeInactive bool) ([]CatalogItem, error)
	ListCountries(ctx context.Context, search string, includeInactive bool, offset int, limit int) ([]CatalogItem, int64, error)
	ListStates(ctx context.Context, countryID uint64, search string, includeInactive bool, offset int, limit int) ([]StateItem, int64, error)
	ListCities(ctx context.Context, stateID uint64, search string, includeInactive bool, offset int, limit int) ([]CityItem, int64, error)
	ListCareers(ctx context.Context, facultyID uint64, includeInactive bool) ([]CareerItem, error)
	ListSkills(ctx context.Context, category string, query string, includeInactive bool, offset int, limit int) ([]SkillItem, int64, error)

	CreateCountry(ctx context.Context, entity *models.Country) error
	CreateState(ctx context.Context, entity *models.State) error
	CreateCity(ctx context.Context, entity *models.City) error
	CreateCampus(ctx context.Context, entity *models.Campus) error
	CreateFaculty(ctx context.Context, entity *models.Faculty) error
	CreateCareer(ctx context.Context, entity *models.Career) error
	CreatePosition(ctx context.Context, entity *models.Position) error
	CreateLanguage(ctx context.Context, entity *models.Language) error
	CreateSkill(ctx context.Context, entity *models.Skill) error

	UpdateByID(ctx context.Context, table string, id uint64, data map[string]any) error
	SetActiveByID(ctx context.Context, table string, id uint64, active bool) error
}

type Service interface {
	ListCountries(ctx context.Context, search string, includeInactive bool, page int, pageSize int) (*PaginatedCatalogItems, error)
	CreateCountry(ctx context.Context, input CreateNameInput) (*CatalogItem, error)
	UpdateCountry(ctx context.Context, id uint64, input UpdateNameInput) error
	SetCountryActive(ctx context.Context, id uint64, active bool) error

	ListStates(ctx context.Context, countryID uint64, search string, includeInactive bool, page int, pageSize int) (*PaginatedStates, error)
	CreateState(ctx context.Context, input CreateStateInput) (*StateItem, error)
	UpdateState(ctx context.Context, id uint64, input UpdateStateInput) error
	SetStateActive(ctx context.Context, id uint64, active bool) error

	ListCities(ctx context.Context, stateID uint64, search string, includeInactive bool, page int, pageSize int) (*PaginatedCities, error)
	CreateCity(ctx context.Context, input CreateCityInput) (*CityItem, error)
	UpdateCity(ctx context.Context, id uint64, input UpdateCityInput) error
	SetCityActive(ctx context.Context, id uint64, active bool) error

	ListCampuses(ctx context.Context, includeInactive bool) ([]CatalogItem, error)
	CreateCampus(ctx context.Context, input CreateNameInput) (*CatalogItem, error)
	UpdateCampus(ctx context.Context, id uint64, input UpdateNameInput) error
	SetCampusActive(ctx context.Context, id uint64, active bool) error

	ListFaculties(ctx context.Context, includeInactive bool) ([]CatalogItem, error)
	CreateFaculty(ctx context.Context, input CreateNameInput) (*CatalogItem, error)
	UpdateFaculty(ctx context.Context, id uint64, input UpdateNameInput) error
	SetFacultyActive(ctx context.Context, id uint64, active bool) error

	ListCareers(ctx context.Context, facultyID uint64, includeInactive bool) ([]CareerItem, error)
	CreateCareer(ctx context.Context, input CreateCareerInput) (*CareerItem, error)
	UpdateCareer(ctx context.Context, id uint64, input UpdateCareerInput) error
	SetCareerActive(ctx context.Context, id uint64, active bool) error

	ListPositions(ctx context.Context, includeInactive bool) ([]CatalogItem, error)
	CreatePosition(ctx context.Context, input CreateNameInput) (*CatalogItem, error)
	UpdatePosition(ctx context.Context, id uint64, input UpdateNameInput) error
	SetPositionActive(ctx context.Context, id uint64, active bool) error

	ListLanguages(ctx context.Context, includeInactive bool) ([]CatalogItem, error)
	CreateLanguage(ctx context.Context, input CreateNameInput) (*CatalogItem, error)
	UpdateLanguage(ctx context.Context, id uint64, input UpdateNameInput) error
	SetLanguageActive(ctx context.Context, id uint64, active bool) error

	ListSkills(ctx context.Context, category string, query string, includeInactive bool, page int, pageSize int) (*PaginatedSkills, error)
	CreateSkill(ctx context.Context, input CreateSkillInput) (*SkillItem, error)
	UpdateSkill(ctx context.Context, id uint64, input UpdateSkillInput) error
	SetSkillActive(ctx context.Context, id uint64, active bool) error

	ListJobModalities(ctx context.Context, includeInactive bool) ([]CatalogItem, error)
	ListJobTypes(ctx context.Context, includeInactive bool) ([]CatalogItem, error)
}

func validateName(raw string, minLen int, maxLen int) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) < minLen || len(trimmed) > maxLen {
		return "", errorsx.BadRequest("El nombre no cumple con la longitud permitida")
	}
	return trimmed, nil
}

func NewCountry(name string) (*models.Country, error) {
	v, err := validateName(name, 2, 100)
	if err != nil {
		return nil, err
	}
	return &models.Country{Name: v, Active: true}, nil
}

func NewState(countryID uint64, name string) (*models.State, error) {
	if countryID == 0 {
		return nil, errorsx.BadRequest("El país es obligatorio")
	}
	v, err := validateName(name, 2, 100)
	if err != nil {
		return nil, err
	}
	return &models.State{CountryID: countryID, Name: v, Active: true}, nil
}

func NewCity(stateID uint64, name string) (*models.City, error) {
	if stateID == 0 {
		return nil, errorsx.BadRequest("El estado es obligatorio")
	}
	v, err := validateName(name, 2, 100)
	if err != nil {
		return nil, err
	}
	return &models.City{StateID: stateID, Name: v, Active: true}, nil
}

func NewCampus(name string) (*models.Campus, error) {
	v, err := validateName(name, 2, 150)
	if err != nil {
		return nil, err
	}
	return &models.Campus{Name: v, Active: true}, nil
}

func NewFaculty(name string) (*models.Faculty, error) {
	v, err := validateName(name, 2, 150)
	if err != nil {
		return nil, err
	}
	return &models.Faculty{Name: v, Active: true}, nil
}

func NewCareer(facultyID uint64, name string) (*models.Career, error) {
	if facultyID == 0 {
		return nil, errorsx.BadRequest("La facultad es obligatoria")
	}
	v, err := validateName(name, 2, 150)
	if err != nil {
		return nil, err
	}
	return &models.Career{FacultyID: facultyID, Name: v, Active: true}, nil
}

func NewPosition(name string) (*models.Position, error) {
	v, err := validateName(name, 2, 150)
	if err != nil {
		return nil, err
	}
	return &models.Position{Name: v, Active: true}, nil
}

func NewLanguage(name string) (*models.Language, error) {
	v, err := validateName(name, 2, 100)
	if err != nil {
		return nil, err
	}
	return &models.Language{Name: v, Active: true}, nil
}

func NewSkill(name string, category string) (*models.Skill, error) {
	v, err := validateName(name, 1, 100)
	if err != nil {
		return nil, err
	}
	cat := strings.ToLower(strings.TrimSpace(category))
	if len(cat) > 50 {
		return nil, errorsx.BadRequest("La categoría debe tener máximo 50 caracteres")
	}
	return &models.Skill{Name: v, Category: cat, Active: true}, nil
}

func BuildStateUpdateData(input UpdateStateInput) (map[string]any, error) {
	data := make(map[string]any)
	if input.CountryID != nil && *input.CountryID != 0 {
		data["country_id"] = *input.CountryID
	}
	if input.Name != nil {
		v, err := validateName(*input.Name, 2, 100)
		if err != nil {
			return nil, err
		}
		data["name"] = v
	}
	return data, nil
}

func BuildCityUpdateData(input UpdateCityInput) (map[string]any, error) {
	data := make(map[string]any)
	if input.StateID != nil && *input.StateID != 0 {
		data["state_id"] = *input.StateID
	}
	if input.Name != nil {
		v, err := validateName(*input.Name, 2, 100)
		if err != nil {
			return nil, err
		}
		data["name"] = v
	}
	return data, nil
}

func BuildCareerUpdateData(input UpdateCareerInput) (map[string]any, error) {
	data := make(map[string]any)
	if input.FacultyID != nil && *input.FacultyID != 0 {
		data["faculty_id"] = *input.FacultyID
	}
	if input.Name != nil {
		v, err := validateName(*input.Name, 2, 150)
		if err != nil {
			return nil, err
		}
		data["name"] = v
	}
	return data, nil
}

func BuildSkillUpdateData(input UpdateSkillInput) (map[string]any, error) {
	data := make(map[string]any)
	if input.Name != nil {
		v, err := validateName(*input.Name, 1, 100)
		if err != nil {
			return nil, err
		}
		data["name"] = v
	}
	if input.Category != nil {
		cat := strings.ToLower(strings.TrimSpace(*input.Category))
		if len(cat) > 50 {
			return nil, errorsx.BadRequest("La categoría debe tener máximo 50 caracteres")
		}
		data["category"] = cat
	}
	return data, nil
}
