package form

import (
	"context"
	"encoding/json"
	"errors"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"strings"
	"time"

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

func (r *PostgresRepository) GetAuthRoleByID(ctx context.Context, authID uint64) (string, error) {
	var roleName string
	err := r.db.WithContext(ctx).
		Model(&models.Auth{}).
		Select("roles.name").
		Joins("JOIN roles ON roles.id = auths.role_id").
		Where("auths.id = ? AND auths.deleted_at IS NULL", authID).
		Take(&roleName).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}
	return roleName, nil
}

func (r *PostgresRepository) GetStatusIDByName(ctx context.Context, name string) (uint64, error) {
	var id uint64
	err := r.db.WithContext(ctx).
		Model(&models.StatusForm{}).
		Select("id").
		Where("name = ?", name).
		Take(&id).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return id, nil
}

func (r *PostgresRepository) FormTypeExistsActive(ctx context.Context, id uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.FormType{}).
		Where("id = ? AND active = ?", id, true).
		Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) GetQuestionTypesMap(ctx context.Context) (map[uint64]CatalogItem, error) {
	items, err := r.ListActiveQuestionTypes(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[uint64]CatalogItem, len(items))
	for _, item := range items {
		result[item.ID] = item
	}
	return result, nil
}

func (r *PostgresRepository) ListStatuses(ctx context.Context) ([]CatalogItem, error) {
	items := make([]CatalogItem, 0)
	err := r.db.WithContext(ctx).
		Table("status_forms").
		Select("id, '' AS code, name").
		Order("id ASC").
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) ListActiveFormTypes(ctx context.Context) ([]CatalogItem, error) {
	items := make([]CatalogItem, 0)
	err := r.db.WithContext(ctx).
		Table("form_types").
		Select("id, code, name").
		Where("active = ?", true).
		Order("id ASC").
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) ListActiveQuestionTypes(ctx context.Context) ([]CatalogItem, error) {
	items := make([]CatalogItem, 0)
	err := r.db.WithContext(ctx).
		Table("form_question_types").
		Select("id, code, name").
		Where("active = ?", true).
		Order("id ASC").
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return items, nil
}

func (r *PostgresRepository) CreateForm(ctx context.Context, form *models.Form) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(form).Error)
}

func (r *PostgresRepository) CreateQuestion(ctx context.Context, question *models.FormQuestion) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(question).Error)
}

func (r *PostgresRepository) CreateOption(ctx context.Context, option *models.FormQuestionOption) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(option).Error)
}

func (r *PostgresRepository) UpdateForm(ctx context.Context, formID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.Form{}).
		Where("id = ? AND deleted_at IS NULL", formID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) SoftDeleteForm(ctx context.Context, formID uint64, statusID uint64, updatedByID uint64) error {
	now := time.Now()
	result := r.db.WithContext(ctx).
		Unscoped().
		Model(&models.Form{}).
		Where("id = ?", formID).
		Updates(map[string]any{
			"status_form_id": statusID,
			"updated_by_id":  updatedByID,
			"deleted_at":     now,
		})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) RestoreFormStatus(ctx context.Context, formID uint64, statusID uint64, updatedByID uint64) error {
	result := r.db.WithContext(ctx).
		Unscoped().
		Model(&models.Form{}).
		Where("id = ?", formID).
		Updates(map[string]any{
			"status_form_id": statusID,
			"updated_by_id":  updatedByID,
			"deleted_at":     nil,
		})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateQuestion(ctx context.Context, formID uint64, questionID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.FormQuestion{}).
		Where("id = ? AND form_id = ?", questionID, formID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) DeleteQuestionsNotIn(ctx context.Context, formID uint64, keepIDs []uint64) error {
	q := r.db.WithContext(ctx).Where("form_id = ?", formID)
	if len(keepIDs) > 0 {
		q = q.Where("id NOT IN ?", keepIDs)
	}
	return helper.TranslateDBError(q.Delete(&models.FormQuestion{}).Error)
}

func (r *PostgresRepository) UpdateOption(ctx context.Context, questionID uint64, optionID uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.FormQuestionOption{}).
		Where("id = ? AND question_id = ?", optionID, questionID).
		Updates(data)
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) DeleteOptionsNotIn(ctx context.Context, questionID uint64, keepIDs []uint64) error {
	q := r.db.WithContext(ctx).Where("question_id = ?", questionID)
	if len(keepIDs) > 0 {
		q = q.Where("id NOT IN ?", keepIDs)
	}
	return helper.TranslateDBError(q.Delete(&models.FormQuestionOption{}).Error)
}

func (r *PostgresRepository) CountSubmissionsByFormID(ctx context.Context, formID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.FormSubmission{}).
		Where("form_id = ?", formID).
		Count(&count).Error
	if err != nil {
		return 0, helper.TranslateDBError(err)
	}
	return count, nil
}

func (r *PostgresRepository) CountUserSubmissions(ctx context.Context, formID uint64, authID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.FormSubmission{}).
		Where("form_id = ? AND auth_id = ?", formID, authID).
		Count(&count).Error
	if err != nil {
		return 0, helper.TranslateDBError(err)
	}
	return count, nil
}

func (r *PostgresRepository) GetFormDetailByID(ctx context.Context, formID uint64, onlyActiveQuestions bool, includeDeleted bool) (*FormDetailResponse, error) {
	var detail FormDetailResponse

	questionFilter := "fq.form_id = forms.id"
	optionFilter := "fqo.question_id = fq.id"
	if onlyActiveQuestions {
		questionFilter += " AND fq.active = true"
		optionFilter += " AND fqo.active = true"
	}

	query := r.db.WithContext(ctx).
		Table("forms").
		Select(`
			forms.id,
			forms.title,
			forms.description,
			forms.form_type_id,
			ft.code AS form_type_code,
			ft.name AS form_type_name,
			forms.status_form_id AS status_id,
			sf.name AS status_name,
			forms.author_id,
			TRIM(CONCAT(COALESCE(author_sp.first_name, ''), ' ', COALESCE(author_sp.last_name, ''))) AS author_name,
			forms.updated_by_id,
			TRIM(CONCAT(COALESCE(editor_sp.first_name, ''), ' ', COALESCE(editor_sp.last_name, ''))) AS updated_by_name,
			forms.for_students,
			forms.for_graduates,
			forms.for_externals,
			forms.for_companies,
			forms.allow_multiple,
			forms.starts_at,
			forms.ends_at,
			(SELECT COUNT(*) FROM form_submissions fs WHERE fs.form_id = forms.id) AS submissions_count,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'id', fq.id,
							'question_type_id', fq.question_type_id,
							'question_type_code', fqt.code,
							'question_type_name', fqt.name,
							'prompt', fq.prompt,
							'help_text', fq.help_text,
							'is_required', fq.is_required,
							'order', fq."order",
							'active', fq.active,
							'options', COALESCE(
								(
									SELECT jsonb_agg(
										jsonb_build_object(
											'id', fqo.id,
											'option_text', fqo.option_text,
											'order', fqo."order",
											'active', fqo.active
										)
										ORDER BY fqo."order" ASC, fqo.id ASC
									)
									FROM form_question_options fqo
									WHERE ` + optionFilter + `
								),
								'[]'::jsonb
							)
						)
						ORDER BY fq."order" ASC, fq.id ASC
					)
					FROM form_questions fq
					JOIN form_question_types fqt ON fqt.id = fq.question_type_id
					WHERE ` + questionFilter + `
				),
				'[]'::jsonb
			) AS questions_raw,
			forms.created_at,
			forms.updated_at
		`).
		Joins("JOIN form_types ft ON ft.id = forms.form_type_id").
		Joins("JOIN status_forms sf ON sf.id = forms.status_form_id").
		Joins("LEFT JOIN staff_profiles author_sp ON author_sp.auth_id = forms.author_id AND author_sp.deleted_at IS NULL").
		Joins("LEFT JOIN staff_profiles editor_sp ON editor_sp.auth_id = forms.updated_by_id AND editor_sp.deleted_at IS NULL").
		Where("forms.id = ?", formID)

	if !includeDeleted {
		query = query.Where("forms.deleted_at IS NULL")
	}

	if err := query.Find(&detail).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if detail.ID == 0 {
		return nil, nil
	}

	detail.Questions = make([]FormQuestionDetail, 0)
	if len(detail.QuestionsRaw) > 0 && string(detail.QuestionsRaw) != "null" {
		if err := json.Unmarshal(detail.QuestionsRaw, &detail.Questions); err != nil {
			return nil, err
		}
	}

	return &detail, nil
}

func (r *PostgresRepository) ListStaffForms(ctx context.Context, statusID uint64, formTypeID uint64, search string, offset int, limit int) ([]StaffFormListItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("forms").
		Joins("JOIN form_types ft ON ft.id = forms.form_type_id").
		Joins("JOIN status_forms sf ON sf.id = forms.status_form_id").
		Joins("LEFT JOIN staff_profiles author_sp ON author_sp.auth_id = forms.author_id AND author_sp.deleted_at IS NULL").
		Joins("LEFT JOIN staff_profiles editor_sp ON editor_sp.auth_id = forms.updated_by_id AND editor_sp.deleted_at IS NULL")

	if statusID > 0 {
		baseQuery = baseQuery.Where("forms.status_form_id = ?", statusID)
	} else {
		baseQuery = baseQuery.Where("forms.deleted_at IS NULL")
	}
	if formTypeID > 0 {
		baseQuery = baseQuery.Where("forms.form_type_id = ?", formTypeID)
	}
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		like := "%" + trimmed + "%"
		baseQuery = baseQuery.Where("forms.title ILIKE ? OR forms.description ILIKE ?", like, like)
	}

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []StaffFormListItem{}, 0, nil
	}

	items := make([]StaffFormListItem, 0)
	if err := dataSession.Select(`
		forms.id,
		forms.title,
		forms.description,
		forms.form_type_id,
		ft.code AS form_type_code,
		ft.name AS form_type_name,
		forms.status_form_id AS status_id,
		sf.name AS status_name,
		forms.author_id,
		TRIM(CONCAT(COALESCE(author_sp.first_name, ''), ' ', COALESCE(author_sp.last_name, ''))) AS author_name,
		forms.updated_by_id,
		TRIM(CONCAT(COALESCE(editor_sp.first_name, ''), ' ', COALESCE(editor_sp.last_name, ''))) AS updated_by_name,
		forms.for_students,
		forms.for_graduates,
		forms.for_externals,
		forms.for_companies,
		forms.allow_multiple,
		forms.starts_at,
		forms.ends_at,
		(SELECT COUNT(*) FROM form_submissions fs WHERE fs.form_id = forms.id) AS submissions_count,
		forms.created_at,
		forms.updated_at
	`).
		Order("forms.created_at DESC, forms.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) ListMyForms(ctx context.Context, authID uint64, roleName string) ([]MyFormItem, error) {
	audienceCondition := "FALSE"
	switch strings.ToLower(strings.TrimSpace(roleName)) {
	case RoleStudent:
		audienceCondition = "forms.for_students = true"
	case RoleGraduate:
		audienceCondition = "forms.for_graduates = true"
	case RoleExternal:
		audienceCondition = "forms.for_externals = true"
	case RoleCompany:
		audienceCondition = "forms.for_companies = true"
	}

	now := time.Now()
	items := make([]MyFormItem, 0)
	err := r.db.WithContext(ctx).
		Table("forms").
		Select(`
			forms.id,
			forms.title,
			forms.description,
			forms.form_type_id,
			ft.code AS form_type_code,
			ft.name AS form_type_name,
			forms.allow_multiple,
			forms.starts_at,
			forms.ends_at,
			(fa.id IS NOT NULL) AS is_assigned,
			fa.id AS assignment_id,
			COALESCE(fa.context_type, '') AS context_type,
			fa.completed_at,
			(SELECT COUNT(*) FROM form_submissions fs WHERE fs.form_id = forms.id AND fs.auth_id = ?) AS submissions_count
		`, authID).
		Joins("JOIN status_forms sf ON sf.id = forms.status_form_id").
		Joins("JOIN form_types ft ON ft.id = forms.form_type_id").
		Joins(`
			LEFT JOIN LATERAL (
				SELECT a.id, a.context_type, a.completed_at
				FROM form_assignments a
				WHERE a.form_id = forms.id AND a.auth_id = ?
				ORDER BY (a.completed_at IS NULL) DESC, a.created_at DESC, a.id DESC
				LIMIT 1
			) fa ON TRUE
		`, authID).
		Where("forms.deleted_at IS NULL").
		Where("sf.name = ?", StatusActive).
		Where("(forms.starts_at IS NULL OR forms.starts_at <= ?)", now).
		Where("(forms.ends_at IS NULL OR forms.ends_at >= ?)", now).
		Where("(fa.id IS NOT NULL OR (" + audienceCondition + "))").
		Order("(fa.id IS NOT NULL AND fa.completed_at IS NULL) DESC, forms.created_at DESC, forms.id DESC").
		Find(&items).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return items, nil
}

func (r *PostgresRepository) GetPendingAssignment(ctx context.Context, formID uint64, authID uint64, assignmentID *uint64) (*PendingAssignmentInfo, error) {
	var info PendingAssignmentInfo
	q := r.db.WithContext(ctx).
		Table("form_assignments").
		Select("id, context_type, context_id").
		Where("form_id = ? AND auth_id = ? AND completed_at IS NULL", formID, authID)
	if assignmentID != nil && *assignmentID > 0 {
		q = q.Where("id = ?", *assignmentID)
	}
	err := q.Order("created_at ASC, id ASC").Take(&info).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &info, nil
}

func (r *PostgresRepository) HasAnyAssignment(ctx context.Context, formID uint64, authID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.FormAssignment{}).
		Where("form_id = ? AND auth_id = ?", formID, authID).
		Count(&count).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) CreateAssignment(ctx context.Context, assignment *models.FormAssignment) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(assignment).Error)
}

func (r *PostgresRepository) CompleteAssignment(ctx context.Context, assignmentID uint64, submissionID uint64, completedAt time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&models.FormAssignment{}).
		Where("id = ? AND completed_at IS NULL", assignmentID).
		Updates(map[string]any{
			"submission_id": submissionID,
			"completed_at":  completedAt,
		})
	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}
	return nil
}

func (r *PostgresRepository) CreateSubmission(ctx context.Context, submission *models.FormSubmission) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(submission).Error)
}

func (r *PostgresRepository) CreateAnswers(ctx context.Context, answers []models.FormAnswer) error {
	if len(answers) == 0 {
		return nil
	}
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(&answers).Error)
}

func (r *PostgresRepository) ListFormSubmissions(ctx context.Context, formID uint64, offset int, limit int) ([]FormSubmissionItem, int64, error) {
	baseQuery := r.db.WithContext(ctx).
		Table("form_submissions").
		Where("form_submissions.form_id = ?", formID)

	var totalCount int64
	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}
	if totalCount == 0 {
		return []FormSubmissionItem{}, 0, nil
	}

	items := make([]FormSubmissionItem, 0)
	if err := dataSession.Select(`
		form_submissions.id,
		form_submissions.form_id,
		form_submissions.auth_id,
		roles.name AS respondent_role,
		auths.email AS respondent_email,
		COALESCE(
			NULLIF(TRIM(CONCAT(COALESCE(cp.first_name, ''), ' ', COALESCE(cp.last_name, ''))), ''),
			NULLIF(comp.commercial_name, ''),
			auths.email
		) AS respondent_name,
		form_submissions.context_type,
		form_submissions.context_id,
		form_submissions.submitted_at,
		COALESCE(
			(
				SELECT jsonb_agg(
					jsonb_build_object(
						'question_id', fa.question_id,
						'prompt', fq.prompt,
						'question_type', fqt.code,
						'option_id', fa.option_id,
						'option_text', COALESCE(fqo.option_text, ''),
						'text_value', fa.text_value,
						'number_value', fa.number_value,
						'bool_value', fa.bool_value,
						'date_value', fa.date_value
					)
					ORDER BY fq."order" ASC, fa.id ASC
				)
				FROM form_answers fa
				JOIN form_questions fq ON fq.id = fa.question_id
				JOIN form_question_types fqt ON fqt.id = fq.question_type_id
				LEFT JOIN form_question_options fqo ON fqo.id = fa.option_id
				WHERE fa.submission_id = form_submissions.id
			),
			'[]'::jsonb
		) AS answers_raw
	`).
		Joins("JOIN auths ON auths.id = form_submissions.auth_id").
		Joins("JOIN roles ON roles.id = auths.role_id").
		Joins("LEFT JOIN candidate_profiles cp ON cp.auth_id = form_submissions.auth_id AND cp.deleted_at IS NULL").
		Joins("LEFT JOIN company_members cm ON cm.auth_id = form_submissions.auth_id AND cm.deleted_at IS NULL").
		Joins("LEFT JOIN companies comp ON comp.id = cm.company_id AND comp.deleted_at IS NULL").
		Order("form_submissions.submitted_at DESC, form_submissions.id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	for i := range items {
		items[i].Answers = make([]SubmissionAnswerDetail, 0)
		if len(items[i].AnswersRaw) > 0 && string(items[i].AnswersRaw) != "null" {
			if err := json.Unmarshal(items[i].AnswersRaw, &items[i].Answers); err != nil {
				return nil, 0, err
			}
		}
	}

	return items, totalCount, nil
}

func (r *PostgresRepository) GetFormAnalyticsSummary(ctx context.Context, formID uint64) (*FormAnalyticsSummary, error) {
	var summary FormAnalyticsSummary
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM form_submissions WHERE form_id = ?) AS total_submissions,
			(SELECT COUNT(DISTINCT auth_id) FROM form_submissions WHERE form_id = ?) AS unique_respondents,
			(SELECT COUNT(*) FROM form_assignments WHERE form_id = ?) AS assigned_total,
			(SELECT COUNT(*) FROM form_assignments WHERE form_id = ? AND completed_at IS NOT NULL) AS assigned_completed
	`, formID, formID, formID, formID).Find(&summary).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return &summary, nil
}

func (r *PostgresRepository) ListFormAnswersForAnalytics(ctx context.Context, formID uint64) ([]FormAnswerRawRow, error) {
	rows := make([]FormAnswerRawRow, 0)
	err := r.db.WithContext(ctx).
		Table("form_answers").
		Select("form_answers.question_id, form_answers.option_id, form_answers.text_value, form_answers.number_value, form_answers.bool_value, form_answers.date_value").
		Joins("JOIN form_submissions fs ON fs.id = form_answers.submission_id").
		Where("fs.form_id = ?", formID).
		Order("form_answers.created_at DESC, form_answers.id DESC").
		Find(&rows).Error
	if err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return rows, nil
}
