package form

import (
	"context"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"strings"
	"time"
)

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) Service {
	return &UseCase{repo: repo}
}

func (uc *UseCase) GetCatalogs(ctx context.Context) (*FormCatalogsResponse, error) {
	statuses, err := uc.repo.ListStatuses(ctx)
	if err != nil {
		return nil, err
	}
	formTypes, err := uc.repo.ListActiveFormTypes(ctx)
	if err != nil {
		return nil, err
	}
	questionTypes, err := uc.repo.ListActiveQuestionTypes(ctx)
	if err != nil {
		return nil, err
	}
	return &FormCatalogsResponse{
		Statuses:      statuses,
		FormTypes:     formTypes,
		QuestionTypes: questionTypes,
	}, nil
}

func (uc *UseCase) CreateForm(ctx context.Context, actorAuthID uint64, input CreateFormInput) (*FormDetailResponse, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !CanCreateForm(actorRole) {
		return nil, errorsx.Forbidden("Solo el personal universitario autorizado puede crear formularios")
	}

	validType, err := uc.repo.FormTypeExistsActive(ctx, input.FormTypeID)
	if err != nil {
		return nil, err
	}
	if !validType {
		return nil, errorsx.BadRequest("Tipo de formulario inválido o inactivo")
	}

	statusName := strings.ToLower(strings.TrimSpace(input.StatusName))
	if statusName == "" {
		statusName = StatusDraft
	}
	if statusName == StatusDeleted || !IsValidFormStatus(statusName) {
		return nil, errorsx.BadRequest("Estatus inicial de formulario inválido; permitidos: borrador, activo, inactivo, archivado")
	}

	statusID, err := uc.repo.GetStatusIDByName(ctx, statusName)
	if err != nil || statusID == 0 {
		return nil, errorsx.Internal("Estatus de formulario no configurado", err)
	}

	qTypes, err := uc.repo.GetQuestionTypesMap(ctx)
	if err != nil {
		return nil, err
	}
	if err := ValidateQuestionsInput(input.Questions, qTypes); err != nil {
		return nil, err
	}

	formEntity, err := NewForm(actorAuthID, statusID, input)
	if err != nil {
		return nil, err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateForm(ctx, formEntity); err != nil {
			return err
		}

		for idx, qInput := range input.Questions {
			questionEntity, err := NewFormQuestion(formEntity.ID, qInput, idx+1)
			if err != nil {
				return err
			}
			if err := txRepo.CreateQuestion(ctx, questionEntity); err != nil {
				return err
			}

			qt := qTypes[qInput.QuestionTypeID]
			if QuestionTypeRequiresOptions(qt.Code) {
				for oIdx, optInput := range qInput.Options {
					optionEntity, err := NewFormQuestionOption(questionEntity.ID, optInput, oIdx+1)
					if err != nil {
						return err
					}
					if err := txRepo.CreateOption(ctx, optionEntity); err != nil {
						return err
					}
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return uc.repo.GetFormDetailByID(ctx, formEntity.ID, false, false)
}

func (uc *UseCase) ListStaffForms(ctx context.Context, actorAuthID uint64, statusID uint64, formTypeID uint64, search string, page int, pageSize int) (*PaginatedStaffForms, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !CanManageForm(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para consultar formularios")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListStaffForms(ctx, statusID, formTypeID, search, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &PaginatedStaffForms{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) GetStaffFormByID(ctx context.Context, actorAuthID uint64, formID uint64) (*FormDetailResponse, error) {
	if actorAuthID == 0 || formID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !CanManageForm(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para consultar este formulario")
	}

	detail, err := uc.repo.GetFormDetailByID(ctx, formID, false, true)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errorsx.NotFound("Formulario no encontrado")
	}

	return detail, nil
}

func (uc *UseCase) UpdateForm(ctx context.Context, actorAuthID uint64, formID uint64, input UpdateFormInput) (*FormDetailResponse, error) {
	if actorAuthID == 0 || formID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !CanManageForm(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para editar formularios")
	}

	existing, err := uc.repo.GetFormDetailByID(ctx, formID, false, false)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errorsx.NotFound("Formulario no encontrado")
	}

	updates := map[string]any{
		"updated_by_id": actorAuthID,
	}

	if input.FormTypeID != nil {
		validType, err := uc.repo.FormTypeExistsActive(ctx, *input.FormTypeID)
		if err != nil {
			return nil, err
		}
		if !validType {
			return nil, errorsx.BadRequest("Tipo de formulario inválido o inactivo")
		}
		updates["form_type_id"] = *input.FormTypeID
	}
	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if len(title) < 3 || len(title) > 200 {
			return nil, errorsx.BadRequest("El título debe tener entre 3 y 200 caracteres")
		}
		updates["title"] = title
	}
	if input.Description != nil {
		updates["description"] = strings.TrimSpace(*input.Description)
	}

	forStudents := existing.ForStudents
	forGraduates := existing.ForGraduates
	forExternals := existing.ForExternals
	forCompanies := existing.ForCompanies
	if input.ForStudents != nil {
		forStudents = *input.ForStudents
		updates["for_students"] = forStudents
	}
	if input.ForGraduates != nil {
		forGraduates = *input.ForGraduates
		updates["for_graduates"] = forGraduates
	}
	if input.ForExternals != nil {
		forExternals = *input.ForExternals
		updates["for_externals"] = forExternals
	}
	if input.ForCompanies != nil {
		forCompanies = *input.ForCompanies
		updates["for_companies"] = forCompanies
	}
	if err := ValidateAudience(forStudents, forGraduates, forExternals, forCompanies); err != nil {
		return nil, err
	}

	if input.AllowMultiple != nil {
		updates["allow_multiple"] = *input.AllowMultiple
	}

	startsAt := existing.StartsAt
	endsAt := existing.EndsAt
	if input.StartsAt != nil {
		parsed, err := ParseOptionalTimestamp(input.StartsAt)
		if err != nil {
			return nil, err
		}
		startsAt = parsed
		updates["starts_at"] = parsed
	}
	if input.EndsAt != nil {
		parsed, err := ParseOptionalTimestamp(input.EndsAt)
		if err != nil {
			return nil, err
		}
		endsAt = parsed
		updates["ends_at"] = parsed
	}
	if startsAt != nil && endsAt != nil && endsAt.Before(*startsAt) {
		return nil, errorsx.BadRequest("La fecha de fin no puede ser anterior a la fecha de inicio")
	}

	var qTypes map[uint64]CatalogItem
	if input.Questions != nil {
		qTypes, err = uc.repo.GetQuestionTypesMap(ctx)
		if err != nil {
			return nil, err
		}
		if err := ValidateQuestionsInput(input.Questions, qTypes); err != nil {
			return nil, err
		}
	}

	existingQuestionIDs := make(map[uint64]bool, len(existing.Questions))
	existingOptionIDs := make(map[uint64]map[uint64]bool, len(existing.Questions))
	for _, q := range existing.Questions {
		existingQuestionIDs[q.ID] = true
		optSet := make(map[uint64]bool, len(q.Options))
		for _, opt := range q.Options {
			optSet[opt.ID] = true
		}
		existingOptionIDs[q.ID] = optSet
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.UpdateForm(ctx, formID, updates); err != nil {
			return err
		}

		if input.Questions == nil {
			return nil
		}

		submissionsCount, err := txRepo.CountSubmissionsByFormID(ctx, formID)
		if err != nil {
			return err
		}

		keepQuestionIDs := make([]uint64, 0, len(input.Questions))

		for idx, qInput := range input.Questions {
			order := qInput.Order
			if order == 0 {
				order = idx + 1
			}
			isRequired := true
			if qInput.IsRequired != nil {
				isRequired = *qInput.IsRequired
			}
			active := true
			if qInput.Active != nil {
				active = *qInput.Active
			}

			var questionID uint64
			if qInput.ID != nil && *qInput.ID > 0 && existingQuestionIDs[*qInput.ID] {
				questionID = *qInput.ID
				qUpdates := map[string]any{
					"question_type_id": qInput.QuestionTypeID,
					"prompt":           strings.TrimSpace(qInput.Prompt),
					"help_text":        strings.TrimSpace(qInput.HelpText),
					"is_required":      isRequired,
					"order":            order,
					"active":           active,
				}
				if err := txRepo.UpdateQuestion(ctx, formID, questionID, qUpdates); err != nil {
					return err
				}
			} else {
				qEntity, err := NewFormQuestion(formID, qInput, order)
				if err != nil {
					return err
				}
				if err := txRepo.CreateQuestion(ctx, qEntity); err != nil {
					return err
				}
				questionID = qEntity.ID
			}

			keepQuestionIDs = append(keepQuestionIDs, questionID)

			qt := qTypes[qInput.QuestionTypeID]
			if QuestionTypeRequiresOptions(qt.Code) {
				keepOptionIDs := make([]uint64, 0, len(qInput.Options))
				knownOpts := existingOptionIDs[questionID]

				for oIdx, optInput := range qInput.Options {
					oOrder := optInput.Order
					if oOrder == 0 {
						oOrder = oIdx + 1
					}
					oActive := true
					if optInput.Active != nil {
						oActive = *optInput.Active
					}

					if optInput.ID != nil && *optInput.ID > 0 && knownOpts[*optInput.ID] {
						optUpdates := map[string]any{
							"option_text": strings.TrimSpace(optInput.OptionText),
							"order":       oOrder,
							"active":      oActive,
						}
						if err := txRepo.UpdateOption(ctx, questionID, *optInput.ID, optUpdates); err != nil {
							return err
						}
						keepOptionIDs = append(keepOptionIDs, *optInput.ID)
					} else {
						optEntity, err := NewFormQuestionOption(questionID, optInput, oOrder)
						if err != nil {
							return err
						}
						if err := txRepo.CreateOption(ctx, optEntity); err != nil {
							return err
						}
						keepOptionIDs = append(keepOptionIDs, optEntity.ID)
					}
				}

				if submissionsCount == 0 {
					if err := txRepo.DeleteOptionsNotIn(ctx, questionID, keepOptionIDs); err != nil {
						return err
					}
				}
			}
		}

		if submissionsCount == 0 {
			if err := txRepo.DeleteQuestionsNotIn(ctx, formID, keepQuestionIDs); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return uc.repo.GetFormDetailByID(ctx, formID, false, false)
}

func (uc *UseCase) UpdateFormStatus(ctx context.Context, actorAuthID uint64, formID uint64, input UpdateFormStatusInput) error {
	if actorAuthID == 0 || formID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if !CanManageForm(actorRole) {
		return errorsx.Forbidden("No tienes permisos para cambiar el estatus de formularios")
	}

	targetStatus := strings.ToLower(strings.TrimSpace(input.StatusName))
	if !IsValidFormStatus(targetStatus) {
		return errorsx.BadRequest("Estatus inválido; permitidos: borrador, activo, inactivo, archivado, eliminado")
	}

	statusID, err := uc.repo.GetStatusIDByName(ctx, targetStatus)
	if err != nil || statusID == 0 {
		return errorsx.Internal("Estatus de formulario no configurado", err)
	}

	if targetStatus == StatusDeleted {
		return uc.repo.SoftDeleteForm(ctx, formID, statusID, actorAuthID)
	}

	return uc.repo.RestoreFormStatus(ctx, formID, statusID, actorAuthID)
}

func (uc *UseCase) AssignForm(ctx context.Context, actorAuthID uint64, formID uint64, input AssignFormInput) error {
	if actorAuthID == 0 || formID == 0 || input.AuthID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if !CanManageForm(actorRole) {
		return errorsx.Forbidden("No tienes permisos para asignar formularios")
	}

	targetRole, err := uc.repo.GetAuthRoleByID(ctx, input.AuthID)
	if err != nil {
		return err
	}
	if targetRole == "" {
		return errorsx.NotFound("Usuario no encontrado")
	}
	if !IsRespondentRole(targetRole) {
		return errorsx.BadRequest("Solo se pueden asignar formularios a candidatos o empresas")
	}

	detail, err := uc.repo.GetFormDetailByID(ctx, formID, false, false)
	if err != nil {
		return err
	}
	if detail == nil {
		return errorsx.NotFound("Formulario no encontrado")
	}
	if detail.StatusName != StatusActive {
		return errorsx.BadRequest("Solo se pueden asignar formularios con estatus activo")
	}

	pending, err := uc.repo.GetPendingAssignment(ctx, formID, input.AuthID, nil)
	if err != nil {
		return err
	}
	if pending != nil {
		return errorsx.Conflict("El usuario ya tiene una asignación pendiente para este formulario")
	}

	assignment, err := NewFormAssignment(formID, input.AuthID, actorAuthID, input.ContextType, input.ContextID)
	if err != nil {
		return err
	}

	return uc.repo.CreateAssignment(ctx, assignment)
}

func (uc *UseCase) ListFormSubmissions(ctx context.Context, actorAuthID uint64, formID uint64, page int, pageSize int) (*PaginatedFormSubmissions, error) {
	if actorAuthID == 0 || formID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !CanManageForm(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para ver las respuestas de formularios")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListFormSubmissions(ctx, formID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &PaginatedFormSubmissions{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) GetFormAnalytics(ctx context.Context, actorAuthID uint64, formID uint64) (*FormAnalyticsResponse, error) {
	if actorAuthID == 0 || formID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	actorRole, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !CanManageForm(actorRole) {
		return nil, errorsx.Forbidden("No tienes permisos para consultar estadísticas de formularios")
	}

	detail, err := uc.repo.GetFormDetailByID(ctx, formID, false, true)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errorsx.NotFound("Formulario no encontrado")
	}

	summary, err := uc.repo.GetFormAnalyticsSummary(ctx, formID)
	if err != nil {
		return nil, err
	}

	rows, err := uc.repo.ListFormAnswersForAnalytics(ctx, formID)
	if err != nil {
		return nil, err
	}

	return ComputeFormAnalytics(detail, summary, rows), nil
}

func (uc *UseCase) ListMyForms(ctx context.Context, authID uint64) ([]MyFormItem, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	roleName, err := uc.repo.GetAuthRoleByID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if !IsRespondentRole(roleName) {
		return nil, errorsx.Forbidden("Esta cuenta no corresponde a un usuario que responde formularios")
	}

	items, err := uc.repo.ListMyForms(ctx, authID, roleName)
	if err != nil {
		return nil, err
	}

	for i := range items {
		if items[i].IsAssigned {
			if items[i].CompletedAt != nil {
				items[i].AssignmentStatus = "completado"
			} else {
				items[i].AssignmentStatus = "pendiente"
			}
		}
		items[i].CanSubmit = items[i].AllowMultiple || items[i].SubmissionsCount == 0 || (items[i].IsAssigned && items[i].CompletedAt == nil)
	}

	return items, nil
}

func (uc *UseCase) GetFormForUser(ctx context.Context, authID uint64, formID uint64) (*FormDetailResponse, error) {
	if authID == 0 || formID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	roleName, err := uc.repo.GetAuthRoleByID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if !IsRespondentRole(roleName) {
		return nil, errorsx.Forbidden("Esta cuenta no corresponde a un usuario que responde formularios")
	}

	detail, err := uc.repo.GetFormDetailByID(ctx, formID, true, false)
	if err != nil {
		return nil, err
	}
	if detail == nil || detail.StatusName != StatusActive {
		return nil, errorsx.NotFound("Formulario no disponible")
	}
	if !IsWithinFormWindow(time.Now(), detail.StartsAt, detail.EndsAt) {
		return nil, errorsx.Forbidden("El formulario se encuentra fuera de su periodo de vigencia")
	}

	isAssigned, err := uc.repo.HasAnyAssignment(ctx, formID, authID)
	if err != nil {
		return nil, err
	}
	if !IsUserEligibleForForm(roleName, detail, isAssigned) {
		return nil, errorsx.Forbidden("Este formulario no está dirigido a tu tipo de cuenta")
	}

	return detail, nil
}

func (uc *UseCase) SubmitForm(ctx context.Context, authID uint64, formID uint64, input SubmitFormInput) (*SubmitFormResponse, error) {
	if authID == 0 || formID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	roleName, err := uc.repo.GetAuthRoleByID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if !IsRespondentRole(roleName) {
		return nil, errorsx.Forbidden("Esta cuenta no corresponde a un usuario que responde formularios")
	}

	detail, err := uc.repo.GetFormDetailByID(ctx, formID, true, false)
	if err != nil {
		return nil, err
	}
	if detail == nil || detail.StatusName != StatusActive {
		return nil, errorsx.NotFound("Formulario no disponible")
	}
	if !IsWithinFormWindow(time.Now(), detail.StartsAt, detail.EndsAt) {
		return nil, errorsx.Forbidden("El formulario se encuentra fuera de su periodo de vigencia")
	}

	pendingAssignment, err := uc.repo.GetPendingAssignment(ctx, formID, authID, input.AssignmentID)
	if err != nil {
		return nil, err
	}
	if input.AssignmentID != nil && *input.AssignmentID > 0 && pendingAssignment == nil {
		return nil, errorsx.BadRequest("La asignación indicada no existe o ya fue completada")
	}

	isAssigned := pendingAssignment != nil
	if !isAssigned {
		isAssigned, err = uc.repo.HasAnyAssignment(ctx, formID, authID)
		if err != nil {
			return nil, err
		}
	}
	if !IsUserEligibleForForm(roleName, detail, isAssigned) {
		return nil, errorsx.Forbidden("Este formulario no está dirigido a tu tipo de cuenta")
	}

	if !detail.AllowMultiple && pendingAssignment == nil {
		previousCount, err := uc.repo.CountUserSubmissions(ctx, formID, authID)
		if err != nil {
			return nil, err
		}
		if previousCount > 0 {
			return nil, errorsx.Conflict("Ya respondiste este formulario anteriormente")
		}
	}

	var contextType string
	var contextID *uint64
	if pendingAssignment != nil {
		contextType = pendingAssignment.ContextType
		contextID = pendingAssignment.ContextID
	}

	submissionEntity, err := NewFormSubmission(formID, authID, contextType, contextID)
	if err != nil {
		return nil, err
	}

	if _, err := BuildValidatedAnswers(1, detail.Questions, input.Answers); err != nil {
		return nil, err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateSubmission(ctx, submissionEntity); err != nil {
			return err
		}

		answers, err := BuildValidatedAnswers(submissionEntity.ID, detail.Questions, input.Answers)
		if err != nil {
			return err
		}
		if err := txRepo.CreateAnswers(ctx, answers); err != nil {
			return err
		}

		if pendingAssignment != nil {
			if err := txRepo.CompleteAssignment(ctx, pendingAssignment.ID, submissionEntity.ID, time.Now()); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &SubmitFormResponse{
		SubmissionID: submissionEntity.ID,
		FormID:       formID,
		SubmittedAt:  submissionEntity.SubmittedAt,
	}, nil
}
