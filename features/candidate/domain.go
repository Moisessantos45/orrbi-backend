package candidate

import (
	"context"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"strings"
	"time"
)

const (
	CandidateTypeStudent  = "student"
	CandidateTypeGraduate = "graduate"
	CandidateTypeExternal = "external"

	cacheKeyCandidateProfilePrefix = "candidate_profile_"
)

type EmbeddingEnqueuer interface {
	EnqueueCandidateEmbedding(ctx context.Context, authID uint64) error
}

type AcademicInput struct {
	CampusID       uint64  `json:"campus_id" binding:"required"`
	FacultyID      uint64  `json:"faculty_id" binding:"required"`
	CareerID       uint64  `json:"career_id" binding:"required"`
	KeyUnique      string  `json:"key_unique" binding:"required,max=20"`
	Semester       *uint8  `json:"semester,omitempty"`
	GraduationYear *uint16 `json:"graduation_year,omitempty"`
}

type UpdateAcademicInput struct {
	CampusID       *uint64 `json:"campus_id,omitempty"`
	FacultyID      *uint64 `json:"faculty_id,omitempty"`
	CareerID       *uint64 `json:"career_id,omitempty"`
	KeyUnique      *string `json:"key_unique,omitempty" binding:"omitempty,max=20"`
	Semester       *uint8  `json:"semester,omitempty"`
	GraduationYear *uint16 `json:"graduation_year,omitempty"`
}

type CompleteProfileInput struct {
	FirstName           string         `json:"first_name" binding:"required,min=2,max=100"`
	LastName            string         `json:"last_name" binding:"required,min=2,max=100"`
	CountryID           *uint64        `json:"country_id,omitempty"`
	StateID             *uint64        `json:"state_id,omitempty"`
	CityID              *uint64        `json:"city_id,omitempty"`
	Curp                *string        `json:"curp,omitempty" binding:"omitempty,max=18"`
	ImmigrationNumber   *string        `json:"immigration_number,omitempty" binding:"omitempty,max=20"`
	Phone               string         `json:"phone" binding:"omitempty,max=20"`
	CellPhone           string         `json:"cell_phone" binding:"omitempty,max=20"`
	Sex                 string         `json:"sex" binding:"omitempty,max=10"`
	BirthDate           *string        `json:"birth_date,omitempty"`
	Street              string         `json:"street" binding:"omitempty,max=255"`
	ExternalNumber      string         `json:"external_number" binding:"omitempty,max=20"`
	InternalNumber      string         `json:"internal_number" binding:"omitempty,max=20"`
	Description         string         `json:"description"`
	LinkedinURL         string         `json:"linkedin_url" binding:"omitempty,max=255"`
	Academic            *AcademicInput `json:"academic,omitempty"`
	PreferredModalityID *uint64        `json:"preferred_modality_id,omitempty"`
	PreferredJobTypeID  *uint64        `json:"preferred_job_type_id,omitempty"`
	ExpectedSalary      *float64       `json:"expected_salary,omitempty"`
}

type UpdateProfileInput struct {
	FirstName           *string              `json:"first_name,omitempty" binding:"omitempty,min=2,max=100"`
	LastName            *string              `json:"last_name,omitempty" binding:"omitempty,min=2,max=100"`
	CountryID           *uint64              `json:"country_id,omitempty"`
	StateID             *uint64              `json:"state_id,omitempty"`
	CityID              *uint64              `json:"city_id,omitempty"`
	Curp                *string              `json:"curp,omitempty" binding:"omitempty,max=18"`
	ImmigrationNumber   *string              `json:"immigration_number,omitempty" binding:"omitempty,max=20"`
	Phone               *string              `json:"phone,omitempty" binding:"omitempty,max=20"`
	CellPhone           *string              `json:"cell_phone,omitempty" binding:"omitempty,max=20"`
	Sex                 *string              `json:"sex,omitempty" binding:"omitempty,max=10"`
	BirthDate           *string              `json:"birth_date,omitempty"`
	Street              *string              `json:"street,omitempty" binding:"omitempty,max=255"`
	ExternalNumber      *string              `json:"external_number,omitempty" binding:"omitempty,max=20"`
	InternalNumber      *string              `json:"internal_number,omitempty" binding:"omitempty,max=20"`
	Description         *string              `json:"description,omitempty"`
	LinkedinURL         *string              `json:"linkedin_url,omitempty" binding:"omitempty,max=255"`
	Academic            *UpdateAcademicInput `json:"academic,omitempty"`
	PreferredModalityID *uint64              `json:"preferred_modality_id,omitempty"`
	PreferredJobTypeID  *uint64              `json:"preferred_job_type_id,omitempty"`
	ExpectedSalary      *float64             `json:"expected_salary,omitempty"`
}

type AcademicDetail struct {
	ID             uint64  `json:"id" gorm:"column:id"`
	CampusID       uint64  `json:"campus_id" gorm:"column:campus_id"`
	CampusName     string  `json:"campus_name" gorm:"column:campus_name"`
	FacultyID      uint64  `json:"faculty_id" gorm:"column:faculty_id"`
	FacultyName    string  `json:"faculty_name" gorm:"column:faculty_name"`
	CareerID       uint64  `json:"career_id" gorm:"column:career_id"`
	CareerName     string  `json:"career_name" gorm:"column:career_name"`
	KeyUnique      string  `json:"key_unique" gorm:"column:key_unique"`
	Semester       *uint8  `json:"semester,omitempty" gorm:"column:semester"`
	GraduationYear *uint16 `json:"graduation_year,omitempty" gorm:"column:graduation_year"`
}

type CandidateSkillDetail struct {
	ID        uint64 `json:"id" gorm:"column:id"`
	SkillID   uint64 `json:"skill_id" gorm:"column:skill_id"`
	SkillName string `json:"skill_name" gorm:"column:skill_name"`
	Category  string `json:"category" gorm:"column:category"`
	Level     uint8  `json:"level" gorm:"column:level"`
}

type CandidateLanguageDetail struct {
	ID           uint64 `json:"id" gorm:"column:id"`
	LanguageID   uint64 `json:"language_id" gorm:"column:language_id"`
	LanguageName string `json:"language_name" gorm:"column:language_name"`
	Level        string `json:"level" gorm:"column:level"`
	LevelRank    uint8  `json:"level_rank" gorm:"column:level_rank"`
}

type TrajectoryDetail struct {
	ID          uint64     `json:"id" gorm:"column:id"`
	Title       string     `json:"title" gorm:"column:title"`
	CompanyName string     `json:"company_name" gorm:"column:company_name"`
	Position    string     `json:"position" gorm:"column:position"`
	Description string     `json:"description" gorm:"column:description"`
	StartDate   time.Time  `json:"start_date" gorm:"column:start_date"`
	EndDate     *time.Time `json:"end_date,omitempty" gorm:"column:end_date"`
}

type AddSkillInput struct {
	SkillID uint64 `json:"skill_id" binding:"required"`
	Level   uint8  `json:"level" binding:"required,min=1,max=3"`
}

type UpdateSkillInput struct {
	Level uint8 `json:"level" binding:"required,min=1,max=3"`
}

type AddLanguageInput struct {
	LanguageID uint64 `json:"language_id" binding:"required"`
	Level      string `json:"level" binding:"required"`
}

type UpdateLanguageInput struct {
	Level string `json:"level" binding:"required"`
}

type CreateTrajectoryInput struct {
	Title       string  `json:"title" binding:"required,min=2,max=100"`
	CompanyName string  `json:"company_name" binding:"required,min=2,max=100"`
	Position    string  `json:"position" binding:"required,min=2,max=100"`
	Description string  `json:"description"`
	StartDate   string  `json:"start_date" binding:"required"`
	EndDate     *string `json:"end_date,omitempty"`
}

type UpdateTrajectoryInput struct {
	Title       *string `json:"title,omitempty" binding:"omitempty,min=2,max=100"`
	CompanyName *string `json:"company_name,omitempty" binding:"omitempty,min=2,max=100"`
	Position    *string `json:"position,omitempty" binding:"omitempty,min=2,max=100"`
	Description *string `json:"description,omitempty"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
}

type CandidateProfileDetail struct {
	ID                  uint64                    `json:"id" gorm:"column:id"`
	AuthID              uint64                    `json:"auth_id" gorm:"column:auth_id"`
	Email               string                    `json:"email" gorm:"column:email"`
	CandidateType       string                    `json:"candidate_type" gorm:"column:candidate_type"`
	FirstName           string                    `json:"first_name" gorm:"column:first_name"`
	LastName            string                    `json:"last_name" gorm:"column:last_name"`
	CountryID           *uint64                   `json:"country_id,omitempty" gorm:"column:country_id"`
	CountryName         string                    `json:"country_name,omitempty" gorm:"column:country_name"`
	StateID             *uint64                   `json:"state_id,omitempty" gorm:"column:state_id"`
	StateName           string                    `json:"state_name,omitempty" gorm:"column:state_name"`
	CityID              *uint64                   `json:"city_id,omitempty" gorm:"column:city_id"`
	CityName            string                    `json:"city_name,omitempty" gorm:"column:city_name"`
	Curp                *string                   `json:"curp,omitempty" gorm:"column:curp"`
	ImmigrationNumber   *string                   `json:"immigration_number,omitempty" gorm:"column:immigration_number"`
	Phone               string                    `json:"phone,omitempty" gorm:"column:phone"`
	CellPhone           string                    `json:"cell_phone,omitempty" gorm:"column:cell_phone"`
	Sex                 string                    `json:"sex,omitempty" gorm:"column:sex"`
	BirthDate           *time.Time                `json:"birth_date,omitempty" gorm:"column:birth_date"`
	Street              string                    `json:"street,omitempty" gorm:"column:street"`
	ExternalNumber      string                    `json:"external_number,omitempty" gorm:"column:external_number"`
	InternalNumber      string                    `json:"internal_number,omitempty" gorm:"column:internal_number"`
	Description         string                    `json:"description,omitempty" gorm:"column:description"`
	LinkedinURL         string                    `json:"linkedin_url,omitempty" gorm:"column:linkedin_url"`
	AvatarSlug          string                    `json:"-" gorm:"column:avatar_slug"`
	AvatarURL           string                    `json:"avatar_url,omitempty" gorm:"-"`
	CurriculumVitaeSlug string                    `json:"-" gorm:"column:cv_slug"`
	CurriculumVitaeURL  string                    `json:"curriculum_vitae_url,omitempty" gorm:"-"`
	PreferredModalityID *uint64         `json:"preferred_modality_id,omitempty" gorm:"column:preferred_modality_id"`
	PreferredJobTypeID  *uint64         `json:"preferred_job_type_id,omitempty" gorm:"column:preferred_job_type_id"`
	ExpectedSalary      *float64        `json:"expected_salary,omitempty" gorm:"column:expected_salary"`
	AcademicRaw         []byte          `json:"-" gorm:"column:academic_raw"`
	AcademicProfile     *AcademicDetail `json:"academic_profile,omitempty" gorm:"-"`
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAuthRoleByID(ctx context.Context, authID uint64) (string, error)
	GetProfileIDByAuthID(ctx context.Context, authID uint64) (uint64, error)
	GetByAuthID(ctx context.Context, authID uint64) (*CandidateProfileDetail, error)
	GetSkillsByAuthID(ctx context.Context, authID uint64) ([]CandidateSkillDetail, error)
	AddSkill(ctx context.Context, skill *models.UserSkill) error
	UpdateSkillLevel(ctx context.Context, authID uint64, id uint64, level uint8) error
	DeleteSkill(ctx context.Context, authID uint64, id uint64) error
	GetLanguagesByAuthID(ctx context.Context, authID uint64) ([]CandidateLanguageDetail, error)
	AddLanguage(ctx context.Context, language *models.UserLanguage) error
	UpdateLanguageLevel(ctx context.Context, authID uint64, id uint64, level string, levelRank uint8) error
	DeleteLanguage(ctx context.Context, authID uint64, id uint64) error
	GetTrajectoriesByAuthID(ctx context.Context, authID uint64) ([]TrajectoryDetail, error)
	CreateTrajectory(ctx context.Context, trajectory *models.Trajectory) error
	UpdateTrajectory(ctx context.Context, authID uint64, id uint64, data map[string]any) error
	DeleteTrajectory(ctx context.Context, authID uint64, id uint64) error
	CreateProfile(ctx context.Context, profile *models.CandidateProfile) error
	CreateAcademicProfile(ctx context.Context, academic *models.AcademicProfile) error
	CreateCandidateMatch(ctx context.Context, match *models.CandidateMatch) error
	UpdateProfile(ctx context.Context, authID uint64, data map[string]any) error
	UpdateAcademicProfile(ctx context.Context, candidateProfileID uint64, data map[string]any) error
	UpsertCandidateMatch(ctx context.Context, authID uint64, data map[string]any) error
	SetFullProfile(ctx context.Context, authID uint64, complete bool) error
	CreateFile(ctx context.Context, file *models.File) error
	UpdateAvatarID(ctx context.Context, authID uint64, fileID uint64) error
	UpdateCurriculumVitaeID(ctx context.Context, authID uint64, fileID uint64) error
}

type Service interface {
	CompleteProfile(ctx context.Context, authID uint64, input CompleteProfileInput) (*CandidateProfileDetail, error)
	GetByAuthID(ctx context.Context, authID uint64) (*CandidateProfileDetail, error)
	GetSkillsByAuthID(ctx context.Context, authID uint64) ([]CandidateSkillDetail, error)
	AddSkill(ctx context.Context, authID uint64, input AddSkillInput) error
	UpdateSkill(ctx context.Context, authID uint64, id uint64, input UpdateSkillInput) error
	DeleteSkill(ctx context.Context, authID uint64, id uint64) error
	GetLanguagesByAuthID(ctx context.Context, authID uint64) ([]CandidateLanguageDetail, error)
	AddLanguage(ctx context.Context, authID uint64, input AddLanguageInput) error
	UpdateLanguage(ctx context.Context, authID uint64, id uint64, input UpdateLanguageInput) error
	DeleteLanguage(ctx context.Context, authID uint64, id uint64) error
	GetTrajectoriesByAuthID(ctx context.Context, authID uint64) ([]TrajectoryDetail, error)
	CreateTrajectory(ctx context.Context, authID uint64, input CreateTrajectoryInput) (*TrajectoryDetail, error)
	UpdateTrajectory(ctx context.Context, authID uint64, id uint64, input UpdateTrajectoryInput) error
	DeleteTrajectory(ctx context.Context, authID uint64, id uint64) error
	UpdateProfile(ctx context.Context, authID uint64, input UpdateProfileInput) error
	UploadAvatar(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error
	UploadCV(ctx context.Context, authID uint64, slug string, path string, mimeType string, size int64) error
}

func IsCandidateRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case CandidateTypeStudent, CandidateTypeGraduate, CandidateTypeExternal:
		return true
	default:
		return false
	}
}

func RequiresAcademicProfile(candidateType string) bool {
	return candidateType == CandidateTypeStudent || candidateType == CandidateTypeGraduate
}

func NormalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func ParseBirthDate(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, errorsx.BadRequest("Formato de fecha de nacimiento inválido, usa YYYY-MM-DD")
	}
	return &parsed, nil
}

func NewCandidateProfile(authID uint64, candidateType string, input CompleteProfileInput) (*models.CandidateProfile, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	normalizedType := strings.ToLower(strings.TrimSpace(candidateType))
	if !IsCandidateRole(normalizedType) {
		return nil, errorsx.Forbidden("El rol de esta cuenta no corresponde a un perfil de candidato")
	}

	firstName := strings.TrimSpace(input.FirstName)
	if len(firstName) < 2 || len(firstName) > 100 {
		return nil, errorsx.BadRequest("El nombre debe tener entre 2 y 100 caracteres")
	}

	lastName := strings.TrimSpace(input.LastName)
	if len(lastName) < 2 || len(lastName) > 100 {
		return nil, errorsx.BadRequest("El apellido debe tener entre 2 y 100 caracteres")
	}

	birthDate, err := ParseBirthDate(input.BirthDate)
	if err != nil {
		return nil, err
	}

	return &models.CandidateProfile{
		AuthID:            authID,
		CandidateType:     normalizedType,
		CountryID:         input.CountryID,
		StateID:           input.StateID,
		CityID:            input.CityID,
		Curp:              NormalizeOptionalString(input.Curp),
		ImmigrationNumber: NormalizeOptionalString(input.ImmigrationNumber),
		FirstName:         firstName,
		LastName:          lastName,
		Phone:             strings.TrimSpace(input.Phone),
		CellPhone:         strings.TrimSpace(input.CellPhone),
		Sex:               strings.TrimSpace(input.Sex),
		BirthDate:         birthDate,
		Street:            strings.TrimSpace(input.Street),
		ExternalNumber:    strings.TrimSpace(input.ExternalNumber),
		InternalNumber:    strings.TrimSpace(input.InternalNumber),
		Description:       strings.TrimSpace(input.Description),
		LinkedinURL:       strings.TrimSpace(input.LinkedinURL),
	}, nil
}

func NewAcademicProfile(candidateProfileID uint64, input *AcademicInput) (*models.AcademicProfile, error) {
	if candidateProfileID == 0 {
		return nil, errorsx.BadRequest("ID de perfil de candidato inválido")
	}
	if input == nil {
		return nil, errorsx.BadRequest("Los datos académicos son obligatorios para estudiantes y egresados")
	}
	if input.CampusID == 0 || input.FacultyID == 0 || input.CareerID == 0 {
		return nil, errorsx.BadRequest("Campus, facultad y carrera son obligatorios")
	}

	keyUnique := strings.TrimSpace(input.KeyUnique)
	if keyUnique == "" || len(keyUnique) > 20 {
		return nil, errorsx.BadRequest("La clave única académica es obligatoria y debe tener máximo 20 caracteres")
	}

	return &models.AcademicProfile{
		CandidateProfileID: candidateProfileID,
		CampusID:           input.CampusID,
		FacultyID:          input.FacultyID,
		CareerID:           input.CareerID,
		KeyUnique:          keyUnique,
		Semester:           input.Semester,
		GraduationYear:     input.GraduationYear,
	}, nil
}

func NewCandidateMatch(authID uint64, preferredModalityID *uint64, preferredJobTypeID *uint64, expectedSalary *float64) (*models.CandidateMatch, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	if expectedSalary != nil && *expectedSalary < 0 {
		return nil, errorsx.BadRequest("El salario esperado no puede ser negativo")
	}

	return &models.CandidateMatch{
		AuthID:              authID,
		PreferredModalityID: preferredModalityID,
		PreferredJobTypeID:  preferredJobTypeID,
		ExpectedSalary:      expectedSalary,
	}, nil
}

func NewFile(authorID uint64, slug string, path string, mimeType string, size int64) (*models.File, error) {
	if authorID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	trimmedSlug := strings.TrimSpace(slug)
	trimmedPath := strings.TrimSpace(path)
	trimmedMime := strings.TrimSpace(mimeType)
	if trimmedSlug == "" || trimmedPath == "" || trimmedMime == "" || size <= 0 {
		return nil, errorsx.BadRequest("Datos de archivo inválidos")
	}

	return &models.File{
		AuthorID: authorID,
		Slug:     trimmedSlug,
		Path:     trimmedPath,
		MimeType: trimmedMime,
		Size:     size,
	}, nil
}

func ResolveLanguageLevel(raw string) (string, uint8, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "A1":
		return "A1", 1, nil
	case "A2":
		return "A2", 2, nil
	case "B1":
		return "B1", 3, nil
	case "B2":
		return "B2", 4, nil
	case "C1":
		return "C1", 5, nil
	case "C2":
		return "C2", 6, nil
	case "NATIVO", "NATIVE":
		return "Nativo", 7, nil
	default:
		return "", 0, errorsx.BadRequest("Nivel de idioma inválido; permitidos: A1, A2, B1, B2, C1, C2, Nativo")
	}
}

func NewUserSkill(authID uint64, input AddSkillInput) (*models.UserSkill, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	if input.SkillID == 0 {
		return nil, errorsx.BadRequest("La habilidad es obligatoria")
	}
	if input.Level < 1 || input.Level > 3 {
		return nil, errorsx.BadRequest("El nivel de habilidad debe estar entre 1 y 3")
	}

	return &models.UserSkill{
		AuthID:  authID,
		SkillID: input.SkillID,
		Level:   input.Level,
	}, nil
}

func NewUserLanguage(authID uint64, input AddLanguageInput) (*models.UserLanguage, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}
	if input.LanguageID == 0 {
		return nil, errorsx.BadRequest("El idioma es obligatorio")
	}
	level, rank, err := ResolveLanguageLevel(input.Level)
	if err != nil {
		return nil, err
	}

	return &models.UserLanguage{
		AuthID:     authID,
		LanguageID: input.LanguageID,
		Level:      level,
		LevelRank:  rank,
	}, nil
}

func ParseDateRequired(raw string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, errorsx.BadRequest("Formato de fecha inválido, usa YYYY-MM-DD")
	}
	return parsed, nil
}

func NewTrajectory(authID uint64, input CreateTrajectoryInput) (*models.Trajectory, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	title := strings.TrimSpace(input.Title)
	companyName := strings.TrimSpace(input.CompanyName)
	position := strings.TrimSpace(input.Position)
	if len(title) < 2 || len(title) > 100 || len(companyName) < 2 || len(companyName) > 100 || len(position) < 2 || len(position) > 100 {
		return nil, errorsx.BadRequest("Título, empresa y puesto deben tener entre 2 y 100 caracteres")
	}

	startDate, err := ParseDateRequired(input.StartDate)
	if err != nil {
		return nil, err
	}

	endDate, err := ParseBirthDate(input.EndDate)
	if err != nil {
		return nil, errorsx.BadRequest("Formato de fecha de fin inválido, usa YYYY-MM-DD")
	}
	if endDate != nil && endDate.Before(startDate) {
		return nil, errorsx.BadRequest("La fecha de fin no puede ser anterior a la fecha de inicio")
	}

	return &models.Trajectory{
		AuthID:      authID,
		Title:       title,
		CompanyName: companyName,
		Position:    position,
		Description: strings.TrimSpace(input.Description),
		StartDate:   startDate,
		EndDate:     endDate,
	}, nil
}

func BuildTrajectoryUpdateData(input UpdateTrajectoryInput) (map[string]any, error) {
	data := make(map[string]any)

	if input.Title != nil && strings.TrimSpace(*input.Title) != "" {
		data["title"] = strings.TrimSpace(*input.Title)
	}
	if input.CompanyName != nil && strings.TrimSpace(*input.CompanyName) != "" {
		data["company_name"] = strings.TrimSpace(*input.CompanyName)
	}
	if input.Position != nil && strings.TrimSpace(*input.Position) != "" {
		data["position"] = strings.TrimSpace(*input.Position)
	}
	if input.Description != nil {
		data["description"] = strings.TrimSpace(*input.Description)
	}
	if input.StartDate != nil {
		startDate, err := ParseDateRequired(*input.StartDate)
		if err != nil {
			return nil, err
		}
		data["start_date"] = startDate
	}
	if input.EndDate != nil {
		endDate, err := ParseBirthDate(input.EndDate)
		if err != nil {
			return nil, errorsx.BadRequest("Formato de fecha de fin inválido, usa YYYY-MM-DD")
		}
		data["end_date"] = endDate
	}

	return data, nil
}

func BuildCandidateUpdateData(input UpdateProfileInput) (map[string]any, error) {
	data := make(map[string]any)

	if input.FirstName != nil && strings.TrimSpace(*input.FirstName) != "" {
		data["first_name"] = strings.TrimSpace(*input.FirstName)
	}
	if input.LastName != nil && strings.TrimSpace(*input.LastName) != "" {
		data["last_name"] = strings.TrimSpace(*input.LastName)
	}
	if input.CountryID != nil {
		data["country_id"] = *input.CountryID
	}
	if input.StateID != nil {
		data["state_id"] = *input.StateID
	}
	if input.CityID != nil {
		data["city_id"] = *input.CityID
	}
	if input.Curp != nil {
		data["curp"] = NormalizeOptionalString(input.Curp)
	}
	if input.ImmigrationNumber != nil {
		data["immigration_number"] = NormalizeOptionalString(input.ImmigrationNumber)
	}
	if input.Phone != nil {
		data["phone"] = strings.TrimSpace(*input.Phone)
	}
	if input.CellPhone != nil {
		data["cell_phone"] = strings.TrimSpace(*input.CellPhone)
	}
	if input.Sex != nil {
		data["sex"] = strings.TrimSpace(*input.Sex)
	}
	if input.BirthDate != nil {
		parsed, err := ParseBirthDate(input.BirthDate)
		if err != nil {
			return nil, err
		}
		data["birth_date"] = parsed
	}
	if input.Street != nil {
		data["street"] = strings.TrimSpace(*input.Street)
	}
	if input.ExternalNumber != nil {
		data["external_number"] = strings.TrimSpace(*input.ExternalNumber)
	}
	if input.InternalNumber != nil {
		data["internal_number"] = strings.TrimSpace(*input.InternalNumber)
	}
	if input.Description != nil {
		data["description"] = strings.TrimSpace(*input.Description)
	}
	if input.LinkedinURL != nil {
		data["linkedin_url"] = strings.TrimSpace(*input.LinkedinURL)
	}

	return data, nil
}

func BuildAcademicUpdateData(input *UpdateAcademicInput) map[string]any {
	data := make(map[string]any)
	if input == nil {
		return data
	}

	if input.CampusID != nil {
		data["campus_id"] = *input.CampusID
	}
	if input.FacultyID != nil {
		data["faculty_id"] = *input.FacultyID
	}
	if input.CareerID != nil {
		data["career_id"] = *input.CareerID
	}
	if input.KeyUnique != nil && strings.TrimSpace(*input.KeyUnique) != "" {
		data["key_unique"] = strings.TrimSpace(*input.KeyUnique)
	}
	if input.Semester != nil {
		data["semester"] = *input.Semester
	}
	if input.GraduationYear != nil {
		data["graduation_year"] = *input.GraduationYear
	}

	return data
}

func BuildMatchUpdateData(input UpdateProfileInput) map[string]any {
	data := make(map[string]any)

	if input.PreferredModalityID != nil {
		data["preferred_modality_id"] = *input.PreferredModalityID
	}
	if input.PreferredJobTypeID != nil {
		data["preferred_job_type_id"] = *input.PreferredJobTypeID
	}
	if input.ExpectedSalary != nil {
		data["expected_salary"] = *input.ExpectedSalary
	}

	return data
}
