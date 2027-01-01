package joboffer

import (
	"context"
	"log"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/templates"
	"orrbi/internal/shared/utils"
	"strconv"
	"strings"
)

type UseCase struct {
	repo     Repository
	enqueuer EmbeddingEnqueuer
}

func NewUseCase(repo Repository, enqueuer EmbeddingEnqueuer) Service {
	return &UseCase{
		repo:     repo,
		enqueuer: enqueuer,
	}
}

func (uc *UseCase) enqueueEmbedding(ctx context.Context, offerID uint64) {
	if uc.enqueuer == nil {
		return
	}
	if err := uc.enqueuer.EnqueueJobOfferEmbedding(ctx, offerID); err != nil {
		log.Printf("error encolando embedding para vacante %d: %v", offerID, err)
	}
}

func (uc *UseCase) requireApprovedCompanyMembership(ctx context.Context, authID uint64) (uint64, error) {
	membership, err := uc.repo.GetCompanyMembershipByAuthID(ctx, authID)
	if err != nil {
		return 0, err
	}
	if membership == nil {
		return 0, errorsx.Forbidden("Debes pertenecer a una empresa registrada para gestionar vacantes")
	}
	if strings.ToLower(strings.TrimSpace(membership.CompanyStatusName)) != StatusCompanyApproved {
		return 0, errorsx.Forbidden("Tu empresa debe estar aprobada para publicar o gestionar vacantes")
	}
	return membership.CompanyID, nil
}

func (uc *UseCase) requireOfferOwnership(ctx context.Context, authID uint64, offerID uint64) (*OfferStateSnapshot, error) {
	companyID, err := uc.requireApprovedCompanyMembership(ctx, authID)
	if err != nil {
		return nil, err
	}
	state, err := uc.repo.GetOfferStateByID(ctx, offerID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}
	if state.CompanyID != companyID {
		return nil, errorsx.Forbidden("No tienes permisos sobre esta vacante")
	}
	return state, nil
}

func attachLogoURLs(items []JobOfferListItem) {
	for i := range items {
		if items[i].CompanyLogoSlug != "" {
			items[i].CompanyLogoURL = utils.BuildEvidenceURL(items[i].CompanyLogoSlug)
		}
	}
}

func (uc *UseCase) Create(ctx context.Context, authID uint64, input CreateJobOfferInput) (*JobOfferDetailResponse, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	companyID, err := uc.requireApprovedCompanyMembership(ctx, authID)
	if err != nil {
		return nil, err
	}

	modalityName, err := uc.repo.GetModalityNameByID(ctx, input.JobModalityID)
	if err != nil {
		return nil, err
	}
	if modalityName == "" {
		return nil, errorsx.BadRequest("Modalidad de trabajo inválida")
	}

	pendingStatusID, err := uc.repo.GetStatusIDByName(ctx, StatusJobOfferPending)
	if err != nil || pendingStatusID == 0 {
		return nil, errorsx.Internal("Estatus inicial de vacante no configurado", err)
	}

	offer, err := NewJobOffer(authID, companyID, pendingStatusID, modalityName, input)
	if err != nil {
		return nil, err
	}

	skillsToAssign := input.Skills
	if len(skillsToAssign) == 0 {
		catalog, err := uc.repo.ListActiveSkills(ctx)
		if err == nil && len(catalog) > 0 {
			suggested := SuggestSkillsFromCatalog(SuggestSkillsInput{
				Title:          input.Title,
				Description:    input.Description,
				SkillsRequired: input.SkillsRequired,
			}, catalog)
			skillsToAssign = make([]OfferSkillInput, 0, len(suggested))
			for _, s := range suggested {
				mandatory := s.IsMandatory
				skillsToAssign = append(skillsToAssign, OfferSkillInput{
					SkillID:     s.SkillID,
					IsMandatory: &mandatory,
				})
			}
		}
	}

	evaluation := EvaluateJobOfferObjective(EvaluateJobOfferInput{
		JobModalityID:    input.JobModalityID,
		Title:            input.Title,
		Description:      input.Description,
		SalaryMin:        input.SalaryMin,
		SalaryMax:        input.SalaryMax,
		ShowSalary:       input.ShowSalary,
		StartTime:        input.StartTime,
		EndTime:          input.EndTime,
		Responsibilities: input.Responsibilities,
		SkillsRequired:   input.SkillsRequired,
		Benefits:         input.Benefits,
		Skills:           skillsToAssign,
	}, modalityName)

	autoRejected := false
	autoRejectNotes := ""
	if evaluation.WouldAutoReject {
		rejectedStatusID, err := uc.repo.GetStatusIDByName(ctx, StatusJobOfferRejected)
		if err == nil && rejectedStatusID > 0 {
			autoRejected = true
			autoRejectNotes = "Rechazada automáticamente por baja viabilidad (" + strconv.FormatFloat(evaluation.FinalScore, 'f', 1, 64) + "%): " + strings.Join(evaluation.Feedback, " | ")
			offer.StatusJobOfferID = rejectedStatusID
			offer.ReviewNotes = autoRejectNotes
		}
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.Create(ctx, offer); err != nil {
			return err
		}

		for _, sInput := range skillsToAssign {
			skillEntity, err := NewJobOfferSkill(offer.ID, sInput)
			if err != nil {
				return err
			}
			if err := txRepo.AddSkill(ctx, skillEntity); err != nil {
				return err
			}
		}

		for _, lInput := range input.Languages {
			langEntity, err := NewJobOfferLanguage(offer.ID, lInput)
			if err != nil {
				return err
			}
			if err := txRepo.AddLanguage(ctx, langEntity); err != nil {
				return err
			}
		}

		if autoRejected {
			fromID := pendingStatusID
			logEntry, err := NewJobOfferApprovalLog(offer.ID, &fromID, offer.StatusJobOfferID, authID, autoRejectNotes)
			if err != nil {
				return err
			}
			if err := txRepo.CreateApprovalLog(ctx, logEntry); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	uc.enqueueEmbedding(ctx, offer.ID)

	return uc.GetByID(ctx, offer.ID, 0)
}

func (uc *UseCase) Update(ctx context.Context, authID uint64, offerID uint64, input UpdateJobOfferInput) error {
	if authID == 0 || offerID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	state, err := uc.requireOfferOwnership(ctx, authID, offerID)
	if err != nil {
		return err
	}
	if strings.ToLower(strings.TrimSpace(state.StatusName)) == StatusJobOfferClosed {
		return errorsx.BadRequest("No se puede editar una vacante cerrada")
	}

	data, err := BuildJobOfferUpdateData(input)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errorsx.BadRequest("No se enviaron campos para actualizar")
	}

	forStudents := state.ForStudents
	if input.ForStudents != nil {
		forStudents = *input.ForStudents
	}
	forGraduates := state.ForGraduates
	if input.ForGraduates != nil {
		forGraduates = *input.ForGraduates
	}
	forExternals := state.ForExternals
	if input.ForExternals != nil {
		forExternals = *input.ForExternals
	}
	if !forStudents && !forGraduates && !forExternals {
		return errorsx.BadRequest("Debes mantener al menos una audiencia objetivo")
	}

	targetModalityID := state.JobModalityID
	if input.JobModalityID != nil && *input.JobModalityID != 0 {
		targetModalityID = *input.JobModalityID
	}
	modalityName, err := uc.repo.GetModalityNameByID(ctx, targetModalityID)
	if err != nil {
		return err
	}
	if modalityName == "" {
		return errorsx.BadRequest("Modalidad de trabajo inválida")
	}

	targetLat := state.Latitude
	if input.Latitude != nil {
		targetLat = input.Latitude
	}
	targetLng := state.Longitude
	if input.Longitude != nil {
		targetLng = input.Longitude
	}
	if err := ValidateCoordinates(modalityName, targetLat, targetLng); err != nil {
		return err
	}

	wasPublished := strings.ToLower(strings.TrimSpace(state.StatusName)) == StatusJobOfferPublished
	var pendingStatusID uint64
	if wasPublished {
		pendingStatusID, err = uc.repo.GetStatusIDByName(ctx, StatusJobOfferPending)
		if err != nil || pendingStatusID == 0 {
			return errorsx.Internal("Estatus pendiente de vacante no configurado", err)
		}
		data["status_job_offer_id"] = pendingStatusID
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.Update(ctx, offerID, data); err != nil {
			return err
		}

		if wasPublished {
			fromID := state.StatusID
			logEntry, err := NewJobOfferApprovalLog(offerID, &fromID, pendingStatusID, authID, "Vacante editada tras publicación; enviada nuevamente a revisión")
			if err != nil {
				return err
			}
			if err := txRepo.CreateApprovalLog(ctx, logEntry); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	uc.enqueueEmbedding(ctx, offerID)
	return nil
}

func (uc *UseCase) Resubmit(ctx context.Context, authID uint64, offerID uint64, input ResubmitJobOfferInput) error {
	if authID == 0 || offerID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	state, err := uc.requireOfferOwnership(ctx, authID, offerID)
	if err != nil {
		return err
	}
	if strings.ToLower(strings.TrimSpace(state.StatusName)) != StatusJobOfferRejected {
		return errorsx.BadRequest("Solo las vacantes rechazadas pueden reenviarse a revisión")
	}

	pendingStatusID, err := uc.repo.GetStatusIDByName(ctx, StatusJobOfferPending)
	if err != nil || pendingStatusID == 0 {
		return errorsx.Internal("Estatus pendiente de vacante no configurado", err)
	}

	comment := strings.TrimSpace(input.Comment)
	if comment == "" {
		comment = "Vacante corregida y reenviada a revisión"
	}

	return uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.Update(ctx, offerID, map[string]any{
			"status_job_offer_id": pendingStatusID,
		}); err != nil {
			return err
		}

		fromID := state.StatusID
		logEntry, err := NewJobOfferApprovalLog(offerID, &fromID, pendingStatusID, authID, comment)
		if err != nil {
			return err
		}
		return txRepo.CreateApprovalLog(ctx, logEntry)
	})
}

func (uc *UseCase) Close(ctx context.Context, authID uint64, offerID uint64, input CloseJobOfferInput) error {
	if authID == 0 || offerID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	state, err := uc.requireOfferOwnership(ctx, authID, offerID)
	if err != nil {
		return err
	}
	if strings.ToLower(strings.TrimSpace(state.StatusName)) == StatusJobOfferClosed {
		return errorsx.BadRequest("La vacante ya se encuentra cerrada")
	}

	closedStatusID, err := uc.repo.GetStatusIDByName(ctx, StatusJobOfferClosed)
	if err != nil || closedStatusID == 0 {
		return errorsx.Internal("Estatus cerrada de vacante no configurado", err)
	}

	comment := strings.TrimSpace(input.Comment)
	if comment == "" {
		comment = "Vacante cerrada por la empresa"
	}

	return uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.Update(ctx, offerID, map[string]any{
			"status_job_offer_id": closedStatusID,
		}); err != nil {
			return err
		}

		fromID := state.StatusID
		logEntry, err := NewJobOfferApprovalLog(offerID, &fromID, closedStatusID, authID, comment)
		if err != nil {
			return err
		}
		return txRepo.CreateApprovalLog(ctx, logEntry)
	})
}

func (uc *UseCase) isPrivilegedOfferViewer(ctx context.Context, viewerAuthID uint64, companyID uint64) (bool, error) {
	if viewerAuthID == 0 {
		return false, nil
	}
	role, err := uc.repo.GetAuthRoleByID(ctx, viewerAuthID)
	if err != nil {
		return false, err
	}
	if IsStaffRole(role) {
		return true, nil
	}
	membership, err := uc.repo.GetCompanyMembershipByAuthID(ctx, viewerAuthID)
	if err != nil {
		return false, err
	}
	return membership != nil && membership.CompanyID == companyID, nil
}

func (uc *UseCase) GetByID(ctx context.Context, offerID uint64, viewerAuthID uint64) (*JobOfferDetailResponse, error) {
	if offerID == 0 {
		return nil, errorsx.BadRequest("ID de vacante inválido")
	}

	detail, err := uc.repo.GetByID(ctx, offerID, viewerAuthID)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}

	privileged, err := uc.isPrivilegedOfferViewer(ctx, viewerAuthID, detail.CompanyID)
	if err != nil {
		return nil, err
	}
	if !privileged {
		if detail.Status == nil || detail.Status.Name != StatusJobOfferPublished {
			return nil, errorsx.NotFound("Vacante no encontrada")
		}
		detail.ReviewNotes = ""
		detail.ReviewedAt = nil
		if !detail.ShowSalary {
			detail.SalaryMin = nil
			detail.SalaryMax = nil
		}
	}

	if detail.Company != nil && detail.Company.LogoSlug != "" {
		detail.Company.LogoURL = utils.BuildEvidenceURL(detail.Company.LogoSlug)
	}

	return detail, nil
}

func (uc *UseCase) ListPublic(ctx context.Context, filter PublicFilter) (*PaginatedJobOffers, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 10
	}

	offset := (filter.Page - 1) * filter.PageSize
	items, total, err := uc.repo.ListPublic(ctx, filter, offset, filter.PageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.PageSize)))
	if total > 0 && filter.Page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	attachLogoURLs(items)
	for i := range items {
		if !items[i].ShowSalary {
			items[i].SalaryMin = nil
			items[i].SalaryMax = nil
		}
	}

	return &PaginatedJobOffers{
		Data: items,
		Paginate: models.Pagination{
			Page:       filter.Page,
			PageSize:   filter.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) ListMine(ctx context.Context, authID uint64, statusID uint64, search string, page int, pageSize int) (*PaginatedJobOffers, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	membership, err := uc.repo.GetCompanyMembershipByAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if membership == nil {
		return nil, errorsx.Forbidden("Debes pertenecer a una empresa para consultar sus vacantes")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListByCompanyID(ctx, membership.CompanyID, statusID, search, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	attachLogoURLs(items)

	return &PaginatedJobOffers{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) ListForStaff(ctx context.Context, actorAuthID uint64, statusID uint64, companyID uint64, search string, page int, pageSize int) (*PaginatedJobOffers, error) {
	if actorAuthID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	role, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsStaffRole(role) {
		return nil, errorsx.Forbidden("No tienes permisos para listar vacantes de revisión")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListForStaff(ctx, statusID, companyID, search, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	attachLogoURLs(items)

	return &PaginatedJobOffers{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) Review(ctx context.Context, actorAuthID uint64, offerID uint64, input ReviewJobOfferInput) error {
	if actorAuthID == 0 || offerID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	role, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return err
	}
	if !IsStaffRole(role) {
		return errorsx.Forbidden("No tienes permisos para revisar vacantes")
	}

	targetStatus := strings.ToLower(strings.TrimSpace(input.StatusName))
	if !IsReviewableStatus(targetStatus) {
		return errorsx.BadRequest("Estatus inválido; permitidos: en_revision, publicada, rechazada, cerrada")
	}

	comment := strings.TrimSpace(input.Comment)
	if RequiresReviewComment(targetStatus) && comment == "" {
		return errorsx.BadRequest("El comentario es obligatorio para rechazar o cerrar una vacante")
	}

	state, err := uc.repo.GetOfferStateByID(ctx, offerID)
	if err != nil {
		return err
	}
	if state == nil {
		return errorsx.NotFound("Vacante no encontrada")
	}

	toStatusID, err := uc.repo.GetStatusIDByName(ctx, targetStatus)
	if err != nil || toStatusID == 0 {
		return errorsx.BadRequest("Estatus de vacante no encontrado")
	}
	if state.StatusID == toStatusID {
		return errorsx.BadRequest("La vacante ya se encuentra en el estatus indicado")
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.UpdateReview(ctx, offerID, toStatusID, actorAuthID, comment); err != nil {
			return err
		}

		fromID := state.StatusID
		logEntry, err := NewJobOfferApprovalLog(offerID, &fromID, toStatusID, actorAuthID, comment)
		if err != nil {
			return err
		}
		return txRepo.CreateApprovalLog(ctx, logEntry)
	})
	if err != nil {
		return err
	}

	if targetStatus == StatusJobOfferPublished {
		uc.enqueueEmbedding(ctx, offerID)
	}

	if email, title, err := uc.repo.GetOfferNotificationContact(ctx, offerID); err == nil && email != "" {
		utils.NotifyStatusChange(email, "Actualización de estatus de tu vacante en Orrbi", templates.StatusNotificationData{
			Title:         "Revisión de vacante",
			RecipientName: title,
			Message:       "El equipo universitario ha actualizado el estatus de tu vacante.",
			StatusLabel:   targetStatus,
			Notes:         comment,
		})
	}

	return nil
}

func (uc *UseCase) listApprovalLogsPaginated(ctx context.Context, offerID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListApprovalLogs(ctx, offerID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &PaginatedApprovalLogs{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) ListApprovalLogsForStaff(ctx context.Context, actorAuthID uint64, offerID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error) {
	if actorAuthID == 0 || offerID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}
	role, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsStaffRole(role) {
		return nil, errorsx.Forbidden("No tienes permisos para consultar el historial de aprobaciones")
	}
	return uc.listApprovalLogsPaginated(ctx, offerID, page, pageSize)
}

func (uc *UseCase) ListApprovalLogsForCompany(ctx context.Context, authID uint64, offerID uint64, page int, pageSize int) (*PaginatedApprovalLogs, error) {
	if authID == 0 || offerID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}
	membership, err := uc.repo.GetCompanyMembershipByAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if membership == nil {
		return nil, errorsx.Forbidden("Debes pertenecer a una empresa para consultar este historial")
	}
	state, err := uc.repo.GetOfferStateByID(ctx, offerID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}
	if state.CompanyID != membership.CompanyID {
		return nil, errorsx.Forbidden("No tienes permisos sobre esta vacante")
	}
	return uc.listApprovalLogsPaginated(ctx, offerID, page, pageSize)
}

func (uc *UseCase) GetSkills(ctx context.Context, offerID uint64, viewerAuthID uint64) ([]JobOfferSkillDetail, error) {
	if offerID == 0 {
		return nil, errorsx.BadRequest("ID de vacante inválido")
	}
	state, err := uc.repo.GetOfferStateByID(ctx, offerID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}
	if state.StatusName != StatusJobOfferPublished {
		privileged, err := uc.isPrivilegedOfferViewer(ctx, viewerAuthID, state.CompanyID)
		if err != nil {
			return nil, err
		}
		if !privileged {
			return nil, errorsx.NotFound("Vacante no encontrada")
		}
	}
	return uc.repo.GetSkillsByOfferID(ctx, offerID)
}

func (uc *UseCase) AddSkill(ctx context.Context, authID uint64, offerID uint64, input OfferSkillInput) error {
	if _, err := uc.requireOfferOwnership(ctx, authID, offerID); err != nil {
		return err
	}
	entity, err := NewJobOfferSkill(offerID, input)
	if err != nil {
		return err
	}
	if err := uc.repo.AddSkill(ctx, entity); err != nil {
		return err
	}
	uc.enqueueEmbedding(ctx, offerID)
	return nil
}

func (uc *UseCase) RemoveSkill(ctx context.Context, authID uint64, offerID uint64, skillID uint64) error {
	if _, err := uc.requireOfferOwnership(ctx, authID, offerID); err != nil {
		return err
	}
	if skillID == 0 {
		return errorsx.BadRequest("ID de habilidad inválido")
	}
	if err := uc.repo.DeleteSkill(ctx, offerID, skillID); err != nil {
		return err
	}
	uc.enqueueEmbedding(ctx, offerID)
	return nil
}

func (uc *UseCase) GetLanguages(ctx context.Context, offerID uint64, viewerAuthID uint64) ([]JobOfferLanguageDetail, error) {
	if offerID == 0 {
		return nil, errorsx.BadRequest("ID de vacante inválido")
	}
	state, err := uc.repo.GetOfferStateByID(ctx, offerID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}
	if state.StatusName != StatusJobOfferPublished {
		privileged, err := uc.isPrivilegedOfferViewer(ctx, viewerAuthID, state.CompanyID)
		if err != nil {
			return nil, err
		}
		if !privileged {
			return nil, errorsx.NotFound("Vacante no encontrada")
		}
	}
	return uc.repo.GetLanguagesByOfferID(ctx, offerID)
}

func (uc *UseCase) AddLanguage(ctx context.Context, authID uint64, offerID uint64, input OfferLanguageInput) error {
	if _, err := uc.requireOfferOwnership(ctx, authID, offerID); err != nil {
		return err
	}
	entity, err := NewJobOfferLanguage(offerID, input)
	if err != nil {
		return err
	}
	return uc.repo.AddLanguage(ctx, entity)
}

func (uc *UseCase) RemoveLanguage(ctx context.Context, authID uint64, offerID uint64, languageID uint64) error {
	if _, err := uc.requireOfferOwnership(ctx, authID, offerID); err != nil {
		return err
	}
	if languageID == 0 {
		return errorsx.BadRequest("ID de idioma inválido")
	}
	return uc.repo.DeleteLanguage(ctx, offerID, languageID)
}

func (uc *UseCase) SuggestSkills(ctx context.Context, input SuggestSkillsInput) ([]SuggestedSkillItem, error) {
	if strings.TrimSpace(input.Title) == "" && strings.TrimSpace(input.Description) == "" && strings.TrimSpace(input.SkillsRequired) == "" {
		return nil, errorsx.BadRequest("Debes enviar al menos título, descripción o habilidades requeridas")
	}

	catalog, err := uc.repo.ListActiveSkills(ctx)
	if err != nil {
		return nil, err
	}

	return SuggestSkillsFromCatalog(input, catalog), nil
}

func (uc *UseCase) GetSimilarForStaff(ctx context.Context, actorAuthID uint64, offerID uint64, threshold float64) ([]SimilarJobOfferItem, error) {
	if actorAuthID == 0 || offerID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	role, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsStaffRole(role) {
		return nil, errorsx.Forbidden("No tienes permisos para consultar vacantes similares")
	}

	state, err := uc.repo.GetOfferStateByID(ctx, offerID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}

	if threshold <= 0 {
		threshold = DefaultSimilarThreshold
	}
	if threshold < 0.5 || threshold > 0.99 {
		return nil, errorsx.BadRequest("El umbral de similitud debe estar entre 0.50 y 0.99")
	}

	return uc.repo.FindSimilarOffersByCompany(ctx, offerID, state.CompanyID, threshold, DefaultSimilarLimit)
}

func (uc *UseCase) EvaluateDraft(ctx context.Context, input EvaluateJobOfferInput) (*JobOfferViabilityResponse, error) {
	modalityName := ""
	if input.JobModalityID > 0 {
		name, err := uc.repo.GetModalityNameByID(ctx, input.JobModalityID)
		if err != nil {
			return nil, err
		}
		modalityName = name
	}

	skills := input.Skills
	if len(skills) == 0 {
		catalog, err := uc.repo.ListActiveSkills(ctx)
		if err == nil && len(catalog) > 0 {
			suggested := SuggestSkillsFromCatalog(SuggestSkillsInput{
				Title:          input.Title,
				Description:    input.Description,
				SkillsRequired: input.SkillsRequired,
			}, catalog)
			skills = make([]OfferSkillInput, 0, len(suggested))
			for _, s := range suggested {
				mandatory := s.IsMandatory
				skills = append(skills, OfferSkillInput{SkillID: s.SkillID, IsMandatory: &mandatory})
			}
		}
	}

	evalInput := input
	evalInput.Skills = skills
	return EvaluateJobOfferObjective(evalInput, modalityName), nil
}

func (uc *UseCase) GetViabilityForStaff(ctx context.Context, actorAuthID uint64, offerID uint64) (*JobOfferViabilityResponse, error) {
	if actorAuthID == 0 || offerID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	role, err := uc.repo.GetAuthRoleByID(ctx, actorAuthID)
	if err != nil {
		return nil, err
	}
	if !IsStaffRole(role) {
		return nil, errorsx.Forbidden("No tienes permisos para consultar la viabilidad de vacantes")
	}

	detail, err := uc.repo.GetByID(ctx, offerID, 0)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}

	offerSkills, err := uc.repo.GetSkillsByOfferID(ctx, offerID)
	if err != nil {
		return nil, err
	}

	skillInputs := make([]OfferSkillInput, 0, len(offerSkills))
	for _, s := range offerSkills {
		m := s.IsMandatory
		skillInputs = append(skillInputs, OfferSkillInput{SkillID: s.SkillID, IsMandatory: &m})
	}

	modalityName := ""
	if detail.Modality != nil {
		modalityName = detail.Modality.Name
	}
	showSalary := detail.ShowSalary

	eval := EvaluateJobOfferObjective(EvaluateJobOfferInput{
		Title:            detail.Title,
		Description:      detail.Description,
		SalaryMin:        detail.SalaryMin,
		SalaryMax:        detail.SalaryMax,
		ShowSalary:       &showSalary,
		StartTime:        detail.StartTime,
		EndTime:          detail.EndTime,
		Responsibilities: detail.Responsibilities,
		SkillsRequired:   detail.SkillsRequired,
		Benefits:         detail.Benefits,
		Skills:           skillInputs,
	}, modalityName)

	bench, err := uc.repo.EvaluateOfferVectorBenchmark(ctx, offerID)
	if err == nil {
		ApplyVectorBenchmark(eval, bench)
	}

	return eval, nil
}
