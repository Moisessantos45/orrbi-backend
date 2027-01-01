package postulation

import (
	"context"
	"errors"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/templates"
	"orrbi/internal/shared/utils"
	"strings"
	"time"
)

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) Service {
	return &UseCase{repo: repo}
}

func attachDetailURLs(detail *PostulationDetailResponse) {
	if detail == nil {
		return
	}
	if detail.CurriculumVitaeSlug != "" {
		detail.CurriculumVitaeURL = utils.BuildPrivateStorageURL(detail.CurriculumVitaeSlug)
	}
	if detail.Offer != nil && detail.Offer.LogoSlug != "" {
		detail.Offer.LogoURL = utils.BuildEvidenceURL(detail.Offer.LogoSlug)
	}
	if detail.Candidate != nil && detail.Candidate.AvatarSlug != "" {
		detail.Candidate.AvatarURL = utils.BuildEvidenceURL(detail.Candidate.AvatarSlug)
	}
}

func (uc *UseCase) Apply(ctx context.Context, authID uint64, input ApplyInput) (*PostulationDetailResponse, error) {
	if authID == 0 || input.JobOfferID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	candidate, err := uc.repo.GetCandidateEligibility(ctx, authID)
	if err != nil {
		return nil, err
	}
	if candidate == nil {
		return nil, errorsx.Forbidden("Debes completar tu perfil de candidato antes de postularte")
	}
	if candidate.CurriculumVitaeID == nil || *candidate.CurriculumVitaeID == 0 {
		return nil, errorsx.BadRequest("Debes subir tu Curriculum Vitae antes de postularte")
	}

	offer, err := uc.repo.GetOfferForApply(ctx, input.JobOfferID)
	if err != nil {
		return nil, err
	}
	if offer == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}
	if strings.ToLower(strings.TrimSpace(offer.StatusName)) != StatusJobOfferPublished {
		return nil, errorsx.BadRequest("La vacante no está disponible para postulaciones")
	}

	today := time.Now().Truncate(24 * time.Hour)
	if offer.ExpirationDate.Truncate(24 * time.Hour).Before(today) {
		return nil, errorsx.BadRequest("La vacante ha expirado")
	}

	if !IsCandidateEligibleForOffer(candidate.CandidateType, *offer) {
		return nil, errorsx.Forbidden("Tu tipo de perfil no es elegible para esta vacante")
	}

	exists, err := uc.repo.ExistsByAuthAndOffer(ctx, authID, input.JobOfferID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errorsx.Conflict("Ya te has postulado a esta vacante")
	}

	pendingStatusID, err := uc.repo.GetStatusIDByName(ctx, StatusPending)
	if err != nil || pendingStatusID == 0 {
		return nil, errorsx.Internal("Estatus inicial de postulación no configurado", err)
	}

	postulationEntity, err := NewPostulation(authID, input.JobOfferID, pendingStatusID, candidate.CurriculumVitaeID, input.CoverLetter)
	if err != nil {
		return nil, err
	}

	applyInteraction, err := NewApplyInteraction(authID, input.JobOfferID)
	if err != nil {
		return nil, err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.Create(ctx, postulationEntity); err != nil {
			if errors.Is(err, errorsx.ErrAlreadyExists) {
				return errorsx.Conflict("Ya te has postulado a esta vacante")
			}
			return err
		}

		return txRepo.UpsertApplyInteraction(ctx, applyInteraction)
	})
	if err != nil {
		return nil, err
	}

	detail, err := uc.repo.GetByID(ctx, postulationEntity.ID)
	if err != nil {
		return nil, err
	}
	attachDetailURLs(detail)
	return detail, nil
}

func (uc *UseCase) GetMyPostulations(ctx context.Context, authID uint64, statusID uint64, page int, pageSize int) (*PaginatedMyPostulations, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListByAuthID(ctx, authID, statusID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	now := time.Now()
	for i := range items {
		if items[i].CompanyLogoSlug != "" {
			items[i].CompanyLogoURL = utils.BuildEvidenceURL(items[i].CompanyLogoSlug)
		}
		if !items[i].HasReviewed {
			items[i].CanReview = CanReviewPostulation(PostulationStateSnapshot{
				StatusName:          items[i].StatusName,
				OfferStatusName:     items[i].OfferStatusName,
				OfferExpirationDate: items[i].OfferExpirationDate,
			}, now)
		}
	}

	return &PaginatedMyPostulations{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) Withdraw(ctx context.Context, authID uint64, postulationID uint64) error {
	if authID == 0 || postulationID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	state, err := uc.repo.GetStateByID(ctx, postulationID)
	if err != nil {
		return err
	}
	if state == nil {
		return errorsx.NotFound("Postulación no encontrada")
	}
	if state.AuthID != authID {
		return errorsx.Forbidden("No tienes permisos sobre esta postulación")
	}
	if !IsWithdrawableStatus(state.StatusName) {
		return errorsx.BadRequest("Solo puedes retirar una postulación antes de ser aceptada o rechazada")
	}

	withdrawnStatusID, err := uc.repo.GetStatusIDByName(ctx, StatusWithdrawn)
	if err != nil || withdrawnStatusID == 0 {
		return errorsx.Internal("Estatus de retiro no configurado", err)
	}

	return uc.repo.UpdateStatus(ctx, postulationID, map[string]any{
		"status_postulation_id": withdrawnStatusID,
	})
}

func (uc *UseCase) GetOfferPostulations(ctx context.Context, recruiterAuthID uint64, offerID uint64, statusID uint64, search string, sortBy string, page int, pageSize int) (*PaginatedOfferApplicants, error) {
	if recruiterAuthID == 0 || offerID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	normalizedSort, err := NormalizeApplicantSort(sortBy)
	if err != nil {
		return nil, err
	}

	recruiterCompanyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, recruiterAuthID)
	if err != nil {
		return nil, err
	}
	if recruiterCompanyID == 0 {
		return nil, errorsx.Forbidden("Debes pertenecer a una empresa para ver postulantes")
	}

	offerCompanyID, err := uc.repo.GetOfferCompanyID(ctx, offerID)
	if err != nil {
		return nil, err
	}
	if offerCompanyID == 0 {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}
	if offerCompanyID != recruiterCompanyID {
		return nil, errorsx.Forbidden("No tienes permisos sobre las postulaciones de esta vacante")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListByOfferID(ctx, offerID, statusID, search, normalizedSort, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	for i := range items {
		if items[i].AvatarSlug != "" {
			items[i].AvatarURL = utils.BuildEvidenceURL(items[i].AvatarSlug)
		}
		if items[i].CurriculumVitaeSlug != "" {
			items[i].CurriculumVitaeURL = utils.BuildPrivateStorageURL(items[i].CurriculumVitaeSlug)
		}
	}

	return &PaginatedOfferApplicants{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) ReviewPostulation(ctx context.Context, recruiterAuthID uint64, postulationID uint64, input ReviewPostulationInput) error {
	if recruiterAuthID == 0 || postulationID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	recruiterCompanyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, recruiterAuthID)
	if err != nil {
		return err
	}
	if recruiterCompanyID == 0 {
		return errorsx.Forbidden("Debes pertenecer a una empresa para revisar postulaciones")
	}

	state, err := uc.repo.GetStateByID(ctx, postulationID)
	if err != nil {
		return err
	}
	if state == nil {
		return errorsx.NotFound("Postulación no encontrada")
	}
	if state.CompanyID != recruiterCompanyID {
		return errorsx.Forbidden("No tienes permisos sobre esta postulación")
	}
	if strings.ToLower(strings.TrimSpace(state.StatusName)) == StatusWithdrawn {
		return errorsx.BadRequest("No se puede revisar una postulación retirada por el candidato")
	}

	targetStatus := strings.ToLower(strings.TrimSpace(input.StatusName))
	if !IsRecruiterReviewStatus(targetStatus) {
		return errorsx.BadRequest("Estatus inválido; permitidos: en_revision, entrevista, aceptada, rechazada")
	}

	reviewNotes := strings.TrimSpace(input.ReviewNotes)
	rejectReason := strings.TrimSpace(input.RejectReason)
	if reviewNotes == "" && rejectReason != "" {
		reviewNotes = rejectReason
	}
	if targetStatus == StatusRejected {
		if rejectReason == "" {
			rejectReason = reviewNotes
		}
		if rejectReason == "" {
			return errorsx.BadRequest("El motivo de rechazo o nota de feedback es obligatorio al rechazar una postulación")
		}
	}

	if err := ValidateRating(input.Rating); err != nil {
		return err
	}

	toStatusID, err := uc.repo.GetStatusIDByName(ctx, targetStatus)
	if err != nil || toStatusID == 0 {
		return errorsx.BadRequest("Estatus de postulación no encontrado")
	}

	now := time.Now()
	updates := map[string]any{
		"status_postulation_id": toStatusID,
		"reviewed_by_id":        recruiterAuthID,
		"review_notes":          reviewNotes,
	}

	if input.Rating != nil {
		updates["rating"] = *input.Rating
	}

	switch targetStatus {
	case StatusAccepted:
		updates["accepted_at"] = &now
		updates["rejected_at"] = nil
		updates["reject_reason"] = ""
	case StatusRejected:
		updates["rejected_at"] = &now
		updates["accepted_at"] = nil
		updates["reject_reason"] = rejectReason
	}

	fromStatusID := state.StatusID
	logEntry, err := NewPostulationStatusLog(postulationID, &fromStatusID, toStatusID, recruiterAuthID, reviewNotes)
	if err != nil {
		return err
	}

	err = uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.UpdateStatus(ctx, postulationID, updates); err != nil {
			return err
		}
		return txRepo.CreateStatusLog(ctx, logEntry)
	})
	if err != nil {
		return err
	}

	if email, name, offerTitle, err := uc.repo.GetNotificationContact(ctx, postulationID); err == nil && email != "" {
		recipient := name
		if recipient == "" {
			recipient = email
		}
		utils.NotifyStatusChange(email, "Actualización en tu postulación: "+offerTitle, templates.StatusNotificationData{
			Title:         "Actualización de postulación",
			RecipientName: recipient,
			Message:       "La empresa ha actualizado el estatus de tu postulación para la vacante " + offerTitle + ".",
			StatusLabel:   targetStatus,
			Notes:         reviewNotes,
		})
	}

	return nil
}

func (uc *UseCase) GetStatusLogs(ctx context.Context, actorAuthID uint64, postulationID uint64, page int, pageSize int) (*PaginatedStatusLogs, error) {
	if actorAuthID == 0 || postulationID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	state, err := uc.repo.GetStateByID(ctx, postulationID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, errorsx.NotFound("Postulación no encontrada")
	}

	if state.AuthID != actorAuthID {
		recruiterCompanyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, actorAuthID)
		if err != nil {
			return nil, err
		}
		if recruiterCompanyID == 0 || recruiterCompanyID != state.CompanyID {
			return nil, errorsx.Forbidden("No tienes permisos para ver el seguimiento de esta postulación")
		}
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.ListStatusLogs(ctx, postulationID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &PaginatedStatusLogs{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) SubmitReview(ctx context.Context, authID uint64, postulationID uint64, input SubmitPostulationReviewInput) (*PostulationReviewResponse, error) {
	if authID == 0 || postulationID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	state, err := uc.repo.GetStateByID(ctx, postulationID)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, errorsx.NotFound("Postulación no encontrada")
	}
	if state.AuthID != authID {
		return nil, errorsx.Forbidden("Solo puedes evaluar tus propias postulaciones")
	}

	status := strings.ToLower(strings.TrimSpace(state.StatusName))
	if status == StatusWithdrawn {
		return nil, errorsx.BadRequest("No puedes evaluar una postulación retirada")
	}
	if !CanReviewPostulation(*state, time.Now()) {
		return nil, errorsx.BadRequest("Solo puedes evaluar el proceso cuando tu postulación haya finalizado (aceptada o rechazada) o cuando la vacante cierre o expire")
	}

	exists, err := uc.repo.ExistsReviewByPostulationID(ctx, postulationID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errorsx.Conflict("Ya evaluaste esta postulación")
	}

	review, err := NewPostulationReview(postulationID, state.JobOfferID, state.CompanyID, authID, input)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.CreateReview(ctx, review); err != nil {
		if errors.Is(err, errorsx.ErrAlreadyExists) {
			return nil, errorsx.Conflict("Ya evaluaste esta postulación")
		}
		return nil, err
	}

	return &PostulationReviewResponse{
		ID:                 review.ID,
		PostulationID:      review.PostulationID,
		JobOfferID:         review.JobOfferID,
		CompanyID:          review.CompanyID,
		ClarityRating:      review.ClarityRating,
		TransparencyRating: review.TransparencyRating,
		ResponseTimeRating: review.ResponseTimeRating,
		FeedbackRating:     review.FeedbackRating,
		OverallScore:       review.OverallScore,
		Comment:            review.Comment,
		CreatedAt:          review.CreatedAt,
	}, nil
}

func (uc *UseCase) GetCompanyTransparency(ctx context.Context, companyID uint64) (*CompanyTransparencyResponse, error) {
	if companyID == 0 {
		return nil, errorsx.BadRequest("ID de empresa inválido")
	}
	return uc.repo.GetCompanyTransparency(ctx, companyID)
}
