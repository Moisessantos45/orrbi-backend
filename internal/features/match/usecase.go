package match

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"orrbi/internal/models"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/templates"
	"orrbi/internal/shared/utils"
	"os"
	"strconv"
	"strings"
	"time"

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
		if !items[i].ShowSalary {
			items[i].SalaryMin = nil
			items[i].SalaryMax = nil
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
		if !items[i].ShowSalary {
			items[i].SalaryMin = nil
			items[i].SalaryMax = nil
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
		items[i].CurriculumVitaeSlug = ""
		items[i].CurriculumVitaeURL = ""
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

func envIntOrDefault(key string, defaultVal int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return defaultVal
	}
	return v
}

func envFloatOrDefault(key string, defaultVal float64) float64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v < 0 || v > 1 {
		return defaultVal
	}
	return v
}

func formatDigestSalary(o DigestOfferItem) string {
	if !o.ShowSalary {
		return ""
	}
	currency := strings.TrimSpace(o.SalaryCurrency)
	if currency == "" {
		currency = "MXN"
	}
	switch {
	case o.SalaryMin != nil && o.SalaryMax != nil:
		return fmt.Sprintf("$%.0f - $%.0f %s", *o.SalaryMin, *o.SalaryMax, currency)
	case o.SalaryMin != nil:
		return fmt.Sprintf("Desde $%.0f %s", *o.SalaryMin, currency)
	case o.SalaryMax != nil:
		return fmt.Sprintf("Hasta $%.0f %s", *o.SalaryMax, currency)
	default:
		return ""
	}
}

func (uc *UseCase) DispatchMatchDigest(ctx context.Context, enqueueFn func(payload CandidateDigestPayload) error) error {
	if enqueueFn == nil {
		return errorsx.BadRequest("Función de encolado requerida")
	}

	minOffers := int64(envIntOrDefault("JOB_SUGGESTIONS_MIN_OFFERS", DefaultDigestMinOffers))
	batchSize := envIntOrDefault("JOB_SUGGESTIONS_BATCH_SIZE", DefaultDigestBatchSize)
	minScore := envFloatOrDefault("JOB_SUGGESTIONS_MIN_SCORE", DefaultDigestMinScore)

	activeOffers, err := uc.repo.CountPublishedActiveOffers(ctx)
	if err != nil {
		return err
	}
	if activeOffers < minOffers {
		log.Printf("[match-digest] omitido: solo hay %d vacantes activas (mínimo requerido: %d)", activeOffers, minOffers)
		return nil
	}

	var lastAuthID uint64
	totalEnqueued := 0

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		payloads, nextAuthID, scanned, err := uc.repo.GetDigestCandidatesBatch(ctx, lastAuthID, batchSize, DefaultDigestTopOffers, minScore)
		if err != nil {
			return err
		}
		if scanned == 0 {
			break
		}

		for _, payload := range payloads {
			if err := enqueueFn(payload); err != nil {
				log.Printf("[match-digest] error encolando correo para candidato %d: %v", payload.AuthID, err)
				continue
			}
			totalEnqueued++
		}

		if scanned < batchSize || nextAuthID <= lastAuthID {
			break
		}
		lastAuthID = nextAuthID

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}

	log.Printf("[match-digest] finalizado: %d correos de recomendaciones encolados", totalEnqueued)
	return nil
}

func (uc *UseCase) SendMatchDigestEmail(ctx context.Context, payload CandidateDigestPayload, frontendURL string) error {
	if payload.AuthID == 0 || strings.TrimSpace(payload.Email) == "" || len(payload.Offers) == 0 {
		return nil
	}

	renderer, err := templates.NewEmailRenderer()
	if err != nil {
		return err
	}

	baseURL := strings.TrimRight(strings.TrimSpace(frontendURL), "/")
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}

	recipient := strings.TrimSpace(payload.CandidateName)
	if recipient == "" {
		recipient = payload.Email
	}

	offerViews := make([]templates.MatchDigestOffer, 0, len(payload.Offers))
	offerIDs := make([]uint64, 0, len(payload.Offers))
	for _, o := range payload.Offers {
		offerIDs = append(offerIDs, o.JobOfferID)
		offerViews = append(offerViews, templates.MatchDigestOffer{
			Title:        o.Title,
			CompanyName:  o.CompanyName,
			ModalityName: o.ModalityName,
			JobTypeName:  o.JobTypeName,
			SalaryLabel:  formatDigestSalary(o),
			MatchPercent: int(math.Round(o.MatchScore * 100)),
			URL:          fmt.Sprintf("%s/jobs/%d", baseURL, o.JobOfferID),
		})
	}

	htmlBody, err := renderer.RenderMatchDigest(templates.MatchDigestData{
		CandidateName: recipient,
		Offers:        offerViews,
	})
	if err != nil {
		return err
	}

	sendCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	subject := "Orrbi: Vacantes recomendadas para tu perfil"
	if err := utils.SendEmailSyncWithReplyTo(sendCtx, []string{payload.Email}, subject, htmlBody, ""); err != nil {
		return err
	}

	logs, err := NewJobRecommendationLogs(payload.AuthID, offerIDs)
	if err != nil {
		return err
	}

	return uc.repo.RecordSentRecommendations(ctx, logs)
}
