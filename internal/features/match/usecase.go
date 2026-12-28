package match

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/utils"

	"github.com/pgvector/pgvector-go"
)

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) Service {
	return &UseCase{repo: repo}
}

func (uc *UseCase) RecordInteraction(ctx context.Context, authID uint64, input RecordInteractionInput) error {
	interaction, err := NewJobInteraction(authID, input)
	if err != nil {
		return err
	}

	exists, err := uc.repo.JobOfferExists(ctx, interaction.JobOfferID)
	if err != nil {
		return err
	}
	if !exists {
		return errorsx.NotFound("Vacante no encontrada")
	}

	changed, err := uc.repo.UpsertInteraction(ctx, interaction)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}

	offerVec, err := uc.repo.GetJobOfferEmbedding(ctx, interaction.JobOfferID)
	if err != nil || offerVec == nil {
		return nil
	}

	currentVec, err := uc.repo.GetCandidateInterestVector(ctx, authID)
	if err != nil {
		log.Printf("error obteniendo vector de interés del candidato %d: %v", authID, err)
		return nil
	}

	var currentSlice []float32
	if currentVec != nil {
		currentSlice = currentVec.Slice()
	}

	updatedSlice, ok := ComputeUpdatedInterestVector(currentSlice, offerVec.Slice(), interaction.Action)
	if !ok {
		return nil
	}

	if err := uc.repo.UpsertCandidateInterestVector(ctx, authID, pgvector.NewVector(updatedSlice)); err != nil {
		log.Printf("error actualizando vector de interés del candidato %d: %v", authID, err)
	}

	return nil
}

func (uc *UseCase) GetFeed(ctx context.Context, authID uint64, filter FeedFilter) (*PaginatedFeed, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	candidateType, err := uc.repo.GetCandidateTypeByAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if candidateType == "" {
		return nil, errorsx.Forbidden("Debes completar tu perfil de candidato para ver recomendaciones")
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 10
	}

	offset := (filter.Page - 1) * filter.PageSize
	items, total, err := uc.repo.GetFeed(ctx, authID, candidateType, filter, offset, filter.PageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.PageSize)))
	if total > 0 && filter.Page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	for i := range items {
		if items[i].CompanyLogoSlug != "" {
			items[i].CompanyLogoURL = utils.BuildEvidenceURL(items[i].CompanyLogoSlug)
		}
	}

	return &PaginatedFeed{
		Data: items,
		Paginate: models.Pagination{
			Page:       filter.Page,
			PageSize:   filter.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) GetSavedOffers(ctx context.Context, authID uint64, page int, pageSize int) (*PaginatedSavedOffers, error) {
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
	items, total, err := uc.repo.ListSavedOffers(ctx, authID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	for i := range items {
		if items[i].CompanyLogoSlug != "" {
			items[i].CompanyLogoURL = utils.BuildEvidenceURL(items[i].CompanyLogoSlug)
		}
	}

	return &PaginatedSavedOffers{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) GetSuggestedCandidates(ctx context.Context, recruiterAuthID uint64, jobOfferID uint64, page int, pageSize int) (*PaginatedSuggestedCandidates, error) {
	if recruiterAuthID == 0 || jobOfferID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	recruiterCompanyID, err := uc.repo.GetCompanyIDByMemberAuthID(ctx, recruiterAuthID)
	if err != nil {
		return nil, err
	}
	if recruiterCompanyID == 0 {
		return nil, errorsx.Forbidden("Debes pertenecer a una empresa para consultar candidatos sugeridos")
	}

	offer, err := uc.repo.GetOfferAudienceByID(ctx, jobOfferID)
	if err != nil {
		return nil, err
	}
	if offer == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}
	if offer.CompanyID != recruiterCompanyID {
		return nil, errorsx.Forbidden("No tienes permisos sobre esta vacante")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.GetSuggestedCandidates(ctx, *offer, offset, pageSize)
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
			items[i].CurriculumVitaeURL = utils.BuildEvidenceURL(items[i].CurriculumVitaeSlug)
		}
	}

	return &PaginatedSuggestedCandidates{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) ExplainMatch(ctx context.Context, authID uint64, jobOfferID uint64) (*MatchExplanationResponse, error) {
	if authID == 0 || jobOfferID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	candidateType, err := uc.repo.GetCandidateTypeByAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if candidateType == "" {
		return nil, errorsx.Forbidden("Debes completar tu perfil de candidato para consultar el análisis de compatibilidad")
	}

	raw, err := uc.repo.GetMatchExplanationRaw(ctx, authID, jobOfferID)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errorsx.NotFound("Vacante no encontrada")
	}

	skills := make([]ExplainSkillItem, 0)
	if len(raw.SkillsRaw) > 0 && string(raw.SkillsRaw) != "null" {
		if err := json.Unmarshal(raw.SkillsRaw, &skills); err != nil {
			return nil, err
		}
	}

	languages := make([]ExplainLanguageItem, 0)
	if len(raw.LanguagesRaw) > 0 && string(raw.LanguagesRaw) != "null" {
		if err := json.Unmarshal(raw.LanguagesRaw, &languages); err != nil {
			return nil, err
		}
	}

	return BuildMatchExplanation(raw, candidateType, skills, languages), nil
}

func (uc *UseCase) GetSkillRecommendations(ctx context.Context, authID uint64, sampleSize int, limit int) (*SkillRecommendationsResponse, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("ID de autenticación inválido")
	}

	candidateType, err := uc.repo.GetCandidateTypeByAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}
	if candidateType == "" {
		return nil, errorsx.Forbidden("Debes completar tu perfil de candidato para ver recomendaciones de habilidades")
	}

	clampedSample := ClampInt(sampleSize, DefaultSkillRecSampleSize, MaxSkillRecSampleSize)
	clampedLimit := ClampInt(limit, DefaultSkillRecLimit, MaxSkillRecLimit)

	items, analyzed, err := uc.repo.GetSkillRecommendations(ctx, authID, candidateType, clampedSample, clampedLimit)
	if err != nil {
		return nil, err
	}

	return &SkillRecommendationsResponse{
		AnalyzedOffers:  analyzed,
		Recommendations: items,
	}, nil
}
