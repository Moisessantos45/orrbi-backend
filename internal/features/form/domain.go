package form

import (
	"context"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"strings"
	"time"
)

const (
	RoleAdmin       = "admin"
	RoleManager     = "manager"
	RoleCoordinator = "coordinator"
	RoleCompany     = "company"
	RoleStudent     = "student"
	RoleGraduate    = "graduate"
	RoleExternal    = "external"

	StatusDraft    = "borrador"
	StatusActive   = "activo"
	StatusInactive = "inactivo"
	StatusArchived = "archivado"
	StatusDeleted  = "eliminado"

	QuestionTypeShortText      = "short_text"
	QuestionTypeLongText       = "long_text"
	QuestionTypeSingleChoice   = "single_choice"
	QuestionTypeMultipleChoice = "multiple_choice"
	QuestionTypeRating         = "rating"
	QuestionTypeNumber         = "number"
	QuestionTypeDate           = "date"
	QuestionTypeBoolean        = "boolean"

	AssignmentContextManual = "manual"

	minRatingValue      = 1
	maxRatingValue      = 5
	maxTextSampleCount  = 20
)

type CatalogItem struct {
	ID   uint64 `json:"id" gorm:"column:id"`
	Code string `json:"code,omitempty" gorm:"column:code"`
	Name string `json:"name" gorm:"column:name"`
}

type FormCatalogsResponse struct {
	Statuses      []CatalogItem `json:"statuses"`
	FormTypes     []CatalogItem `json:"form_types"`
	QuestionTypes []CatalogItem `json:"question_types"`
}

type QuestionOptionInput struct {
	ID         *uint64 `json:"id,omitempty"`
	OptionText string  `json:"option_text" binding:"required"`
	Order      int     `json:"order"`
	Active     *bool   `json:"active,omitempty"`
}

type QuestionInput struct {
	ID             *uint64               `json:"id,omitempty"`
	QuestionTypeID uint64                `json:"question_type_id" binding:"required"`
	Prompt         string                `json:"prompt" binding:"required"`
	HelpText       string                `json:"help_text"`
	IsRequired     *bool                 `json:"is_required,omitempty"`
	Order          int                   `json:"order"`
	Active         *bool                 `json:"active,omitempty"`
	Options        []QuestionOptionInput `json:"options,omitempty"`
}

type CreateFormInput struct {
	FormTypeID    uint64          `json:"form_type_id" binding:"required"`
	StatusName    string          `json:"status_name"`
	Title         string          `json:"title" binding:"required,min=3,max=200"`
	Description   string          `json:"description"`
	ForStudents   bool            `json:"for_students"`
	ForGraduates  bool            `json:"for_graduates"`
	ForExternals  bool            `json:"for_externals"`
	ForCompanies  bool            `json:"for_companies"`
	AllowMultiple bool            `json:"allow_multiple"`
	StartsAt      *string         `json:"starts_at,omitempty"`
	EndsAt        *string         `json:"ends_at,omitempty"`
	Questions     []QuestionInput `json:"questions" binding:"required,min=1"`
}

type UpdateFormInput struct {
	FormTypeID    *uint64         `json:"form_type_id,omitempty"`
	Title         *string         `json:"title,omitempty" binding:"omitempty,min=3,max=200"`
	Description   *string         `json:"description,omitempty"`
	ForStudents   *bool           `json:"for_students,omitempty"`
	ForGraduates  *bool           `json:"for_graduates,omitempty"`
	ForExternals  *bool           `json:"for_externals,omitempty"`
	ForCompanies  *bool           `json:"for_companies,omitempty"`
	AllowMultiple *bool           `json:"allow_multiple,omitempty"`
	StartsAt      *string         `json:"starts_at,omitempty"`
	EndsAt        *string         `json:"ends_at,omitempty"`
	Questions     []QuestionInput `json:"questions,omitempty"`
}

type UpdateFormStatusInput struct {
	StatusName string `json:"status_name" binding:"required"`
}

type AssignFormInput struct {
	AuthID      uint64  `json:"auth_id" binding:"required"`
	ContextType string  `json:"context_type"`
	ContextID   *uint64 `json:"context_id,omitempty"`
}

type SubmitAnswerInput struct {
	QuestionID  uint64   `json:"question_id" binding:"required"`
	OptionID    *uint64  `json:"option_id,omitempty"`
	OptionIDs   []uint64 `json:"option_ids,omitempty"`
	TextValue   *string  `json:"text_value,omitempty"`
	NumberValue *float64 `json:"number_value,omitempty"`
	BoolValue   *bool    `json:"bool_value,omitempty"`
	DateValue   *string  `json:"date_value,omitempty"`
}

type SubmitFormInput struct {
	AssignmentID *uint64             `json:"assignment_id,omitempty"`
	Answers      []SubmitAnswerInput `json:"answers" binding:"required"`
}

type FormOptionDetail struct {
	ID         uint64 `json:"id"`
	OptionText string `json:"option_text"`
	Order      int    `json:"order"`
	Active     bool   `json:"active"`
}

type FormQuestionDetail struct {
	ID               uint64             `json:"id"`
	QuestionTypeID   uint64             `json:"question_type_id"`
	QuestionTypeCode string             `json:"question_type_code"`
	QuestionTypeName string             `json:"question_type_name"`
	Prompt           string             `json:"prompt"`
	HelpText         string             `json:"help_text,omitempty"`
	IsRequired       bool               `json:"is_required"`
	Order            int                `json:"order"`
	Active           bool               `json:"active"`
	Options          []FormOptionDetail `json:"options,omitempty"`
}

type StaffFormListItem struct {
	ID               uint64     `json:"id" gorm:"column:id"`
	Title            string     `json:"title" gorm:"column:title"`
	Description      string     `json:"description,omitempty" gorm:"column:description"`
	FormTypeID       uint64     `json:"form_type_id" gorm:"column:form_type_id"`
	FormTypeCode     string     `json:"form_type_code" gorm:"column:form_type_code"`
	FormTypeName     string     `json:"form_type_name" gorm:"column:form_type_name"`
	StatusID         uint64     `json:"status_id" gorm:"column:status_id"`
	StatusName       string     `json:"status_name" gorm:"column:status_name"`
	AuthorID         uint64     `json:"author_id" gorm:"column:author_id"`
	AuthorName       string     `json:"author_name,omitempty" gorm:"column:author_name"`
	UpdatedByID      uint64     `json:"updated_by_id" gorm:"column:updated_by_id"`
	UpdatedByName    string     `json:"updated_by_name,omitempty" gorm:"column:updated_by_name"`
	ForStudents      bool       `json:"for_students" gorm:"column:for_students"`
	ForGraduates     bool       `json:"for_graduates" gorm:"column:for_graduates"`
	ForExternals     bool       `json:"for_externals" gorm:"column:for_externals"`
	ForCompanies     bool       `json:"for_companies" gorm:"column:for_companies"`
	AllowMultiple    bool       `json:"allow_multiple" gorm:"column:allow_multiple"`
	StartsAt         *time.Time `json:"starts_at,omitempty" gorm:"column:starts_at"`
	EndsAt           *time.Time `json:"ends_at,omitempty" gorm:"column:ends_at"`
	SubmissionsCount int64      `json:"submissions_count" gorm:"column:submissions_count"`
	CreatedAt        time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"column:updated_at"`
}

type PaginatedStaffForms struct {
	Data     []StaffFormListItem `json:"data"`
	Paginate models.Pagination   `json:"paginate"`
}

type FormDetailResponse struct {
	ID               uint64               `json:"id" gorm:"column:id"`
	Title            string               `json:"title" gorm:"column:title"`
	Description      string               `json:"description,omitempty" gorm:"column:description"`
	FormTypeID       uint64               `json:"form_type_id" gorm:"column:form_type_id"`
	FormTypeCode     string               `json:"form_type_code" gorm:"column:form_type_code"`
	FormTypeName     string               `json:"form_type_name" gorm:"column:form_type_name"`
	StatusID         uint64               `json:"status_id" gorm:"column:status_id"`
	StatusName       string               `json:"status_name" gorm:"column:status_name"`
	AuthorID         uint64               `json:"author_id" gorm:"column:author_id"`
	AuthorName       string               `json:"author_name,omitempty" gorm:"column:author_name"`
	UpdatedByID      uint64               `json:"updated_by_id" gorm:"column:updated_by_id"`
	UpdatedByName    string               `json:"updated_by_name,omitempty" gorm:"column:updated_by_name"`
	ForStudents      bool                 `json:"for_students" gorm:"column:for_students"`
	ForGraduates     bool                 `json:"for_graduates" gorm:"column:for_graduates"`
	ForExternals     bool                 `json:"for_externals" gorm:"column:for_externals"`
	ForCompanies     bool                 `json:"for_companies" gorm:"column:for_companies"`
	AllowMultiple    bool                 `json:"allow_multiple" gorm:"column:allow_multiple"`
	StartsAt         *time.Time           `json:"starts_at,omitempty" gorm:"column:starts_at"`
	EndsAt           *time.Time           `json:"ends_at,omitempty" gorm:"column:ends_at"`
	SubmissionsCount int64                `json:"submissions_count" gorm:"column:submissions_count"`
	QuestionsRaw     []byte               `json:"-" gorm:"column:questions_raw"`
	Questions        []FormQuestionDetail `json:"questions" gorm:"-"`
	CreatedAt        time.Time            `json:"created_at" gorm:"column:created_at"`
	UpdatedAt        time.Time            `json:"updated_at" gorm:"column:updated_at"`
}

type MyFormItem struct {
	ID               uint64     `json:"id" gorm:"column:id"`
	Title            string     `json:"title" gorm:"column:title"`
	Description      string     `json:"description,omitempty" gorm:"column:description"`
	FormTypeID       uint64     `json:"form_type_id" gorm:"column:form_type_id"`
	FormTypeCode     string     `json:"form_type_code" gorm:"column:form_type_code"`
	FormTypeName     string     `json:"form_type_name" gorm:"column:form_type_name"`
	AllowMultiple    bool       `json:"allow_multiple" gorm:"column:allow_multiple"`
	StartsAt         *time.Time `json:"starts_at,omitempty" gorm:"column:starts_at"`
	EndsAt           *time.Time `json:"ends_at,omitempty" gorm:"column:ends_at"`
	IsAssigned       bool       `json:"is_assigned" gorm:"column:is_assigned"`
	AssignmentID     *uint64    `json:"assignment_id,omitempty" gorm:"column:assignment_id"`
	AssignmentStatus string     `json:"assignment_status,omitempty" gorm:"-"`
	ContextType      string     `json:"context_type,omitempty" gorm:"column:context_type"`
	CompletedAt      *time.Time `json:"completed_at,omitempty" gorm:"column:completed_at"`
	SubmissionsCount int64      `json:"submissions_count" gorm:"column:submissions_count"`
	CanSubmit        bool       `json:"can_submit" gorm:"-"`
}

type SubmissionAnswerDetail struct {
	QuestionID   uint64     `json:"question_id"`
	Prompt       string     `json:"prompt"`
	QuestionType string     `json:"question_type"`
	OptionID     *uint64    `json:"option_id,omitempty"`
	OptionText   string     `json:"option_text,omitempty"`
	TextValue    *string    `json:"text_value,omitempty"`
	NumberValue  *float64   `json:"number_value,omitempty"`
	BoolValue    *bool      `json:"bool_value,omitempty"`
	DateValue    *time.Time `json:"date_value,omitempty"`
}

type FormSubmissionItem struct {
	ID             uint64                   `json:"id" gorm:"column:id"`
	FormID         uint64                   `json:"form_id" gorm:"column:form_id"`
	AuthID         uint64                   `json:"auth_id" gorm:"column:auth_id"`
	RespondentRole string                   `json:"respondent_role" gorm:"column:respondent_role"`
	RespondentMail string                   `json:"respondent_email" gorm:"column:respondent_email"`
	RespondentName string                   `json:"respondent_name,omitempty" gorm:"column:respondent_name"`
	ContextType    string                   `json:"context_type,omitempty" gorm:"column:context_type"`
	ContextID      *uint64                  `json:"context_id,omitempty" gorm:"column:context_id"`
	SubmittedAt    time.Time                `json:"submitted_at" gorm:"column:submitted_at"`
	AnswersRaw     []byte                   `json:"-" gorm:"column:answers_raw"`
	Answers        []SubmissionAnswerDetail `json:"answers" gorm:"-"`
}

type PaginatedFormSubmissions struct {
	Data     []FormSubmissionItem `json:"data"`
	Paginate models.Pagination    `json:"paginate"`
}

type SubmitFormResponse struct {
	SubmissionID uint64    `json:"submission_id"`
	FormID       uint64    `json:"form_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

type OptionAnalyticsItem struct {
	OptionID   uint64  `json:"option_id" gorm:"column:option_id"`
	OptionText string  `json:"option_text" gorm:"column:option_text"`
	Count      int64   `json:"count" gorm:"column:count"`
	Percentage float64 `json:"percentage" gorm:"-"`
}

type NumericAnalyticsItem struct {
	Count        int64         `json:"count"`
	Average      float64       `json:"average"`
	Min          float64       `json:"min"`
	Max          float64       `json:"max"`
	Distribution map[int]int64 `json:"distribution,omitempty"`
}

type BooleanAnalyticsItem struct {
	TrueCount       int64   `json:"true_count"`
	FalseCount      int64   `json:"false_count"`
	TruePercentage  float64 `json:"true_percentage"`
	FalsePercentage float64 `json:"false_percentage"`
}

type QuestionAnalyticsItem struct {
	QuestionID       uint64                `json:"question_id"`
	Prompt           string                `json:"prompt"`
	QuestionTypeCode string                `json:"question_type_code"`
	QuestionTypeName string                `json:"question_type_name"`
	Order            int                   `json:"order"`
	Active           bool                  `json:"active"`
	TotalAnswers     int64                 `json:"total_answers"`
	Options          []OptionAnalyticsItem `json:"options,omitempty"`
	NumericStats     *NumericAnalyticsItem `json:"numeric_stats,omitempty"`
	BooleanStats     *BooleanAnalyticsItem `json:"boolean_stats,omitempty"`
	SampleTexts      []string              `json:"sample_texts,omitempty"`
}

type FormAnalyticsSummary struct {
	TotalSubmissions  int64 `gorm:"column:total_submissions"`
	UniqueRespondents int64 `gorm:"column:unique_respondents"`
	AssignedTotal     int64 `gorm:"column:assigned_total"`
	AssignedCompleted int64 `gorm:"column:assigned_completed"`
}

type FormAnswerRawRow struct {
	QuestionID  uint64     `gorm:"column:question_id"`
	OptionID    *uint64    `gorm:"column:option_id"`
	TextValue   *string    `gorm:"column:text_value"`
	NumberValue *float64   `gorm:"column:number_value"`
	BoolValue   *bool      `gorm:"column:bool_value"`
	DateValue   *time.Time `gorm:"column:date_value"`
}

type FormAnalyticsResponse struct {
	FormID            uint64                  `json:"form_id"`
	Title             string                  `json:"title"`
	FormTypeName      string                  `json:"form_type_name"`
	StatusName        string                  `json:"status_name"`
	TotalSubmissions  int64                   `json:"total_submissions"`
	UniqueRespondents int64                   `json:"unique_respondents"`
	AssignedTotal     int64                   `json:"assigned_total"`
	AssignedCompleted int64                   `json:"assigned_completed"`
	CompletionRate    float64                 `json:"completion_rate"`
	Questions         []QuestionAnalyticsItem `json:"questions"`
}

type PendingAssignmentInfo struct {
	ID          uint64  `gorm:"column:id"`
	ContextType string  `gorm:"column:context_type"`
	ContextID   *uint64 `gorm:"column:context_id"`
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAuthRoleByID(ctx context.Context, authID uint64) (string, error)
	GetStatusIDByName(ctx context.Context, name string) (uint64, error)
	FormTypeExistsActive(ctx context.Context, id uint64) (bool, error)
	GetQuestionTypesMap(ctx context.Context) (map[uint64]CatalogItem, error)
	ListStatuses(ctx context.Context) ([]CatalogItem, error)
	ListActiveFormTypes(ctx context.Context) ([]CatalogItem, error)
	ListActiveQuestionTypes(ctx context.Context) ([]CatalogItem, error)
	CreateForm(ctx context.Context, form *models.Form) error
	CreateQuestion(ctx context.Context, question *models.FormQuestion) error
	CreateOption(ctx context.Context, option *models.FormQuestionOption) error
	UpdateForm(ctx context.Context, formID uint64, data map[string]any) error
	SoftDeleteForm(ctx context.Context, formID uint64, statusID uint64, updatedByID uint64) error
	RestoreFormStatus(ctx context.Context, formID uint64, statusID uint64, updatedByID uint64) error
	UpdateQuestion(ctx context.Context, formID uint64, questionID uint64, data map[string]any) error
	DeleteQuestionsNotIn(ctx context.Context, formID uint64, keepIDs []uint64) error
	UpdateOption(ctx context.Context, questionID uint64, optionID uint64, data map[string]any) error
	DeleteOptionsNotIn(ctx context.Context, questionID uint64, keepIDs []uint64) error
	CountSubmissionsByFormID(ctx context.Context, formID uint64) (int64, error)
	CountUserSubmissions(ctx context.Context, formID uint64, authID uint64) (int64, error)
	GetFormDetailByID(ctx context.Context, formID uint64, onlyActiveQuestions bool, includeDeleted bool) (*FormDetailResponse, error)
	ListStaffForms(ctx context.Context, statusID uint64, formTypeID uint64, search string, offset int, limit int) ([]StaffFormListItem, int64, error)
	ListMyForms(ctx context.Context, authID uint64, roleName string) ([]MyFormItem, error)
	GetPendingAssignment(ctx context.Context, formID uint64, authID uint64, assignmentID *uint64) (*PendingAssignmentInfo, error)
	HasAnyAssignment(ctx context.Context, formID uint64, authID uint64) (bool, error)
	CreateAssignment(ctx context.Context, assignment *models.FormAssignment) error
	CompleteAssignment(ctx context.Context, assignmentID uint64, submissionID uint64, completedAt time.Time) error
	CreateSubmission(ctx context.Context, submission *models.FormSubmission) error
	CreateAnswers(ctx context.Context, answers []models.FormAnswer) error
	ListFormSubmissions(ctx context.Context, formID uint64, offset int, limit int) ([]FormSubmissionItem, int64, error)
	GetFormAnalyticsSummary(ctx context.Context, formID uint64) (*FormAnalyticsSummary, error)
	ListFormAnswersForAnalytics(ctx context.Context, formID uint64) ([]FormAnswerRawRow, error)
}

type Service interface {
	GetCatalogs(ctx context.Context) (*FormCatalogsResponse, error)
	CreateForm(ctx context.Context, actorAuthID uint64, input CreateFormInput) (*FormDetailResponse, error)
	ListStaffForms(ctx context.Context, actorAuthID uint64, statusID uint64, formTypeID uint64, search string, page int, pageSize int) (*PaginatedStaffForms, error)
	GetStaffFormByID(ctx context.Context, actorAuthID uint64, formID uint64) (*FormDetailResponse, error)
	UpdateForm(ctx context.Context, actorAuthID uint64, formID uint64, input UpdateFormInput) (*FormDetailResponse, error)
	UpdateFormStatus(ctx context.Context, actorAuthID uint64, formID uint64, input UpdateFormStatusInput) error
	AssignForm(ctx context.Context, actorAuthID uint64, formID uint64, input AssignFormInput) error
	ListFormSubmissions(ctx context.Context, actorAuthID uint64, formID uint64, page int, pageSize int) (*PaginatedFormSubmissions, error)
	GetFormAnalytics(ctx context.Context, actorAuthID uint64, formID uint64) (*FormAnalyticsResponse, error)
	ListMyForms(ctx context.Context, authID uint64) ([]MyFormItem, error)
	GetFormForUser(ctx context.Context, authID uint64, formID uint64) (*FormDetailResponse, error)
	SubmitForm(ctx context.Context, authID uint64, formID uint64, input SubmitFormInput) (*SubmitFormResponse, error)
}

func CanCreateForm(role string) bool {
	return strings.ToLower(strings.TrimSpace(role)) == RoleCoordinator
}

func CanManageForm(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleAdmin, RoleManager, RoleCoordinator:
		return true
	default:
		return false
	}
}

func IsRespondentRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleStudent, RoleGraduate, RoleExternal, RoleCompany:
		return true
	default:
		return false
	}
}

func IsValidFormStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case StatusDraft, StatusActive, StatusInactive, StatusArchived, StatusDeleted:
		return true
	default:
		return false
	}
}

func QuestionTypeRequiresOptions(code string) bool {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case QuestionTypeSingleChoice, QuestionTypeMultipleChoice:
		return true
	default:
		return false
	}
}

func ParseOptionalTimestamp(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return &t, nil
	}
	if t, err := time.Parse("2006-01-02", trimmed); err == nil {
		return &t, nil
	}
	return nil, errorsx.BadRequest("Formato de fecha inválido; usa YYYY-MM-DD o RFC3339")
}

func ValidateAudience(forStudents bool, forGraduates bool, forExternals bool, forCompanies bool) error {
	if !forStudents && !forGraduates && !forExternals && !forCompanies {
		return errorsx.BadRequest("Debes seleccionar al menos una audiencia objetivo")
	}
	return nil
}

func IsUserEligibleForForm(role string, detail *FormDetailResponse, isAssigned bool) bool {
	if detail == nil {
		return false
	}
	if isAssigned {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleStudent:
		return detail.ForStudents
	case RoleGraduate:
		return detail.ForGraduates
	case RoleExternal:
		return detail.ForExternals
	case RoleCompany:
		return detail.ForCompanies
	default:
		return false
	}
}

func IsWithinFormWindow(now time.Time, startsAt *time.Time, endsAt *time.Time) bool {
	if startsAt != nil && now.Before(*startsAt) {
		return false
	}
	if endsAt != nil && now.After(*endsAt) {
		return false
	}
	return true
}

func ValidateQuestionsInput(questions []QuestionInput, qTypes map[uint64]CatalogItem) error {
	if len(questions) == 0 {
		return errorsx.BadRequest("El formulario debe tener al menos una pregunta")
	}
	for _, q := range questions {
		if strings.TrimSpace(q.Prompt) == "" {
			return errorsx.BadRequest("El enunciado de cada pregunta es obligatorio")
		}
		qt, ok := qTypes[q.QuestionTypeID]
		if !ok {
			return errorsx.BadRequest("Tipo de pregunta inválido o inactivo")
		}
		if QuestionTypeRequiresOptions(qt.Code) {
			activeOpts := 0
			for _, opt := range q.Options {
				if strings.TrimSpace(opt.OptionText) == "" {
					return errorsx.BadRequest("El texto de cada opción es obligatorio")
				}
				if opt.Active == nil || *opt.Active {
					activeOpts++
				}
			}
			if activeOpts < 2 {
				return errorsx.BadRequest("Las preguntas de opción única o múltiple requieren al menos 2 opciones activas")
			}
		}
	}
	return nil
}

func NewForm(authorID uint64, statusFormID uint64, input CreateFormInput) (*models.Form, error) {
	if authorID == 0 || statusFormID == 0 || input.FormTypeID == 0 {
		return nil, errorsx.BadRequest("Datos base del formulario inválidos")
	}
	title := strings.TrimSpace(input.Title)
	if len(title) < 3 || len(title) > 200 {
		return nil, errorsx.BadRequest("El título debe tener entre 3 y 200 caracteres")
	}
	if err := ValidateAudience(input.ForStudents, input.ForGraduates, input.ForExternals, input.ForCompanies); err != nil {
		return nil, err
	}
	startsAt, err := ParseOptionalTimestamp(input.StartsAt)
	if err != nil {
		return nil, err
	}
	endsAt, err := ParseOptionalTimestamp(input.EndsAt)
	if err != nil {
		return nil, err
	}
	if startsAt != nil && endsAt != nil && endsAt.Before(*startsAt) {
		return nil, errorsx.BadRequest("La fecha de fin no puede ser anterior a la fecha de inicio")
	}

	return &models.Form{
		FormTypeID:    input.FormTypeID,
		StatusFormID:  statusFormID,
		AuthorID:      authorID,
		UpdatedByID:   authorID,
		Title:         title,
		Description:   strings.TrimSpace(input.Description),
		ForStudents:   input.ForStudents,
		ForGraduates:  input.ForGraduates,
		ForExternals:  input.ForExternals,
		ForCompanies:  input.ForCompanies,
		AllowMultiple: input.AllowMultiple,
		StartsAt:      startsAt,
		EndsAt:        endsAt,
	}, nil
}

func NewFormQuestion(formID uint64, input QuestionInput, defaultOrder int) (*models.FormQuestion, error) {
	if formID == 0 || input.QuestionTypeID == 0 {
		return nil, errorsx.BadRequest("Datos de pregunta inválidos")
	}
	prompt := strings.TrimSpace(input.Prompt)
	if prompt == "" {
		return nil, errorsx.BadRequest("El enunciado de la pregunta es obligatorio")
	}
	isRequired := true
	if input.IsRequired != nil {
		isRequired = *input.IsRequired
	}
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	order := input.Order
	if order == 0 {
		order = defaultOrder
	}

	return &models.FormQuestion{
		FormID:         formID,
		QuestionTypeID: input.QuestionTypeID,
		Prompt:         prompt,
		HelpText:       strings.TrimSpace(input.HelpText),
		IsRequired:     isRequired,
		Order:          order,
		Active:         active,
	}, nil
}

func NewFormQuestionOption(questionID uint64, input QuestionOptionInput, defaultOrder int) (*models.FormQuestionOption, error) {
	if questionID == 0 {
		return nil, errorsx.BadRequest("ID de pregunta inválido")
	}
	text := strings.TrimSpace(input.OptionText)
	if text == "" {
		return nil, errorsx.BadRequest("El texto de la opción es obligatorio")
	}
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	order := input.Order
	if order == 0 {
		order = defaultOrder
	}

	return &models.FormQuestionOption{
		QuestionID: questionID,
		OptionText: text,
		Order:      order,
		Active:     active,
	}, nil
}

func NewFormAssignment(formID uint64, targetAuthID uint64, assignedByID uint64, contextType string, contextID *uint64) (*models.FormAssignment, error) {
	if formID == 0 || targetAuthID == 0 || assignedByID == 0 {
		return nil, errorsx.BadRequest("Datos de asignación inválidos")
	}
	ctxType := strings.ToLower(strings.TrimSpace(contextType))
	if ctxType == "" {
		ctxType = AssignmentContextManual
	}
	actorCopy := assignedByID
	return &models.FormAssignment{
		FormID:       formID,
		AuthID:       targetAuthID,
		AssignedByID: &actorCopy,
		ContextType:  ctxType,
		ContextID:    contextID,
	}, nil
}

func NewFormSubmission(formID uint64, authID uint64, contextType string, contextID *uint64) (*models.FormSubmission, error) {
	if formID == 0 || authID == 0 {
		return nil, errorsx.BadRequest("Datos de envío de formulario inválidos")
	}
	return &models.FormSubmission{
		FormID:      formID,
		AuthID:      authID,
		ContextType: strings.TrimSpace(contextType),
		ContextID:   contextID,
	}, nil
}

func BuildValidatedAnswers(submissionID uint64, questions []FormQuestionDetail, inputs []SubmitAnswerInput) ([]models.FormAnswer, error) {
	inputByQuestion := make(map[uint64]SubmitAnswerInput, len(inputs))
	for _, item := range inputs {
		if _, exists := inputByQuestion[item.QuestionID]; exists {
			return nil, errorsx.BadRequest("Hay preguntas duplicadas en las respuestas enviadas")
		}
		inputByQuestion[item.QuestionID] = item
	}

	questionMap := make(map[uint64]FormQuestionDetail, len(questions))
	for _, q := range questions {
		questionMap[q.ID] = q
	}
	for qID := range inputByQuestion {
		if _, exists := questionMap[qID]; !exists {
			return nil, errorsx.BadRequest("Una de las respuestas corresponde a una pregunta que no pertenece al formulario activo")
		}
	}

	answers := make([]models.FormAnswer, 0, len(inputs))

	for _, q := range questions {
		ans, provided := inputByQuestion[q.ID]
		if !provided {
			if q.IsRequired {
				return nil, errorsx.BadRequest("Faltan preguntas obligatorias por responder")
			}
			continue
		}

		built, err := buildAnswersForQuestion(submissionID, q, ans)
		if err != nil {
			return nil, err
		}
		if len(built) == 0 && q.IsRequired {
			return nil, errorsx.BadRequest("Faltan preguntas obligatorias por responder")
		}
		answers = append(answers, built...)
	}

	return answers, nil
}

func buildAnswersForQuestion(submissionID uint64, q FormQuestionDetail, ans SubmitAnswerInput) ([]models.FormAnswer, error) {
	validOpts := make(map[uint64]bool, len(q.Options))
	for _, opt := range q.Options {
		if opt.Active {
			validOpts[opt.ID] = true
		}
	}

	switch q.QuestionTypeCode {
	case QuestionTypeShortText, QuestionTypeLongText:
		if ans.TextValue == nil || strings.TrimSpace(*ans.TextValue) == "" {
			return nil, nil
		}
		trimmed := strings.TrimSpace(*ans.TextValue)
		if q.QuestionTypeCode == QuestionTypeShortText && len(trimmed) > 500 {
			return nil, errorsx.BadRequest("La respuesta de texto corto excede los 500 caracteres")
		}
		return []models.FormAnswer{{
			SubmissionID: submissionID,
			QuestionID:   q.ID,
			TextValue:    &trimmed,
		}}, nil

	case QuestionTypeSingleChoice:
		if ans.OptionID == nil || *ans.OptionID == 0 {
			return nil, nil
		}
		if !validOpts[*ans.OptionID] {
			return nil, errorsx.BadRequest("La opción seleccionada no es válida para esta pregunta")
		}
		optID := *ans.OptionID
		return []models.FormAnswer{{
			SubmissionID: submissionID,
			QuestionID:   q.ID,
			OptionID:     &optID,
		}}, nil

	case QuestionTypeMultipleChoice:
		if len(ans.OptionIDs) == 0 {
			return nil, nil
		}
		seen := make(map[uint64]bool, len(ans.OptionIDs))
		rows := make([]models.FormAnswer, 0, len(ans.OptionIDs))
		for _, rawID := range ans.OptionIDs {
			if seen[rawID] {
				continue
			}
			if !validOpts[rawID] {
				return nil, errorsx.BadRequest("Una de las opciones seleccionadas no es válida para esta pregunta")
			}
			seen[rawID] = true
			optID := rawID
			rows = append(rows, models.FormAnswer{
				SubmissionID: submissionID,
				QuestionID:   q.ID,
				OptionID:     &optID,
			})
		}
		return rows, nil

	case QuestionTypeRating:
		if ans.NumberValue == nil {
			return nil, nil
		}
		val := *ans.NumberValue
		if val < minRatingValue || val > maxRatingValue || math.Trunc(val) != val {
			return nil, errorsx.BadRequest("La calificación debe ser un número entero entre 1 y 5")
		}
		return []models.FormAnswer{{
			SubmissionID: submissionID,
			QuestionID:   q.ID,
			NumberValue:  &val,
		}}, nil

	case QuestionTypeNumber:
		if ans.NumberValue == nil {
			return nil, nil
		}
		val := *ans.NumberValue
		return []models.FormAnswer{{
			SubmissionID: submissionID,
			QuestionID:   q.ID,
			NumberValue:  &val,
		}}, nil

	case QuestionTypeBoolean:
		if ans.BoolValue == nil {
			return nil, nil
		}
		val := *ans.BoolValue
		return []models.FormAnswer{{
			SubmissionID: submissionID,
			QuestionID:   q.ID,
			BoolValue:    &val,
		}}, nil

	case QuestionTypeDate:
		if ans.DateValue == nil || strings.TrimSpace(*ans.DateValue) == "" {
			return nil, nil
		}
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*ans.DateValue))
		if err != nil {
			return nil, errorsx.BadRequest("Formato de fecha inválido; usa YYYY-MM-DD")
		}
		return []models.FormAnswer{{
			SubmissionID: submissionID,
			QuestionID:   q.ID,
			DateValue:    &parsed,
		}}, nil

	default:
		return nil, errorsx.BadRequest("Tipo de pregunta no soportado")
	}
}

func ComputeFormAnalytics(detail *FormDetailResponse, summary *FormAnalyticsSummary, rows []FormAnswerRawRow) *FormAnalyticsResponse {
	resp := &FormAnalyticsResponse{
		FormID:            detail.ID,
		Title:             detail.Title,
		FormTypeName:      detail.FormTypeName,
		StatusName:        detail.StatusName,
		TotalSubmissions:  summary.TotalSubmissions,
		UniqueRespondents: summary.UniqueRespondents,
		AssignedTotal:     summary.AssignedTotal,
		AssignedCompleted: summary.AssignedCompleted,
		Questions:         make([]QuestionAnalyticsItem, 0, len(detail.Questions)),
	}

	if summary.AssignedTotal > 0 {
		resp.CompletionRate = math.Round((float64(summary.AssignedCompleted)/float64(summary.AssignedTotal))*10000) / 100
	}

	rowsByQuestion := make(map[uint64][]FormAnswerRawRow, len(detail.Questions))
	for _, r := range rows {
		rowsByQuestion[r.QuestionID] = append(rowsByQuestion[r.QuestionID], r)
	}

	for _, q := range detail.Questions {
		qRows := rowsByQuestion[q.ID]
		item := QuestionAnalyticsItem{
			QuestionID:       q.ID,
			Prompt:           q.Prompt,
			QuestionTypeCode: q.QuestionTypeCode,
			QuestionTypeName: q.QuestionTypeName,
			Order:            q.Order,
			Active:           q.Active,
			TotalAnswers:     int64(len(qRows)),
		}

		switch q.QuestionTypeCode {
		case QuestionTypeSingleChoice, QuestionTypeMultipleChoice:
			counts := make(map[uint64]int64, len(q.Options))
			for _, r := range qRows {
				if r.OptionID != nil {
					counts[*r.OptionID]++
				}
			}
			opts := make([]OptionAnalyticsItem, 0, len(q.Options))
			for _, opt := range q.Options {
				cnt := counts[opt.ID]
				pct := 0.0
				if len(qRows) > 0 {
					pct = math.Round((float64(cnt)/float64(len(qRows)))*10000) / 100
				}
				opts = append(opts, OptionAnalyticsItem{
					OptionID:   opt.ID,
					OptionText: opt.OptionText,
					Count:      cnt,
					Percentage: pct,
				})
			}
			item.Options = opts

		case QuestionTypeRating, QuestionTypeNumber:
			var sum, minVal, maxVal float64
			var count int64
			var dist map[int]int64
			if q.QuestionTypeCode == QuestionTypeRating {
				dist = map[int]int64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
			}
			for _, r := range qRows {
				if r.NumberValue == nil {
					continue
				}
				v := *r.NumberValue
				if count == 0 || v < minVal {
					minVal = v
				}
				if count == 0 || v > maxVal {
					maxVal = v
				}
				sum += v
				count++
				if dist != nil {
					dist[int(v)]++
				}
			}
			if count > 0 {
				item.NumericStats = &NumericAnalyticsItem{
					Count:        count,
					Average:      math.Round((sum/float64(count))*100) / 100,
					Min:          minVal,
					Max:          maxVal,
					Distribution: dist,
				}
			}

		case QuestionTypeBoolean:
			var trueCnt, falseCnt int64
			for _, r := range qRows {
				if r.BoolValue == nil {
					continue
				}
				if *r.BoolValue {
					trueCnt++
				} else {
					falseCnt++
				}
			}
			total := trueCnt + falseCnt
			stats := &BooleanAnalyticsItem{
				TrueCount:  trueCnt,
				FalseCount: falseCnt,
			}
			if total > 0 {
				stats.TruePercentage = math.Round((float64(trueCnt)/float64(total))*10000) / 100
				stats.FalsePercentage = math.Round((float64(falseCnt)/float64(total))*10000) / 100
			}
			item.BooleanStats = stats

		case QuestionTypeShortText, QuestionTypeLongText:
			samples := make([]string, 0, maxTextSampleCount)
			for _, r := range qRows {
				if r.TextValue != nil && strings.TrimSpace(*r.TextValue) != "" {
					samples = append(samples, *r.TextValue)
					if len(samples) >= maxTextSampleCount {
						break
					}
				}
			}
			item.SampleTexts = samples

		case QuestionTypeDate:
			samples := make([]string, 0, maxTextSampleCount)
			for _, r := range qRows {
				if r.DateValue != nil {
					samples = append(samples, r.DateValue.Format("2006-01-02"))
					if len(samples) >= maxTextSampleCount {
						break
					}
				}
			}
			item.SampleTexts = samples
		}

		resp.Questions = append(resp.Questions, item)
	}

	return resp
}
