package match

import (
	"net/http"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"orrbi/internal/shared/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	s Service
}

func NewHandler(s Service) *Handler {
	return &Handler{s: s}
}

func (h *Handler) RecordInteraction(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req RecordInteractionInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.RecordInteraction(c.Request.Context(), authID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Interacción registrada exitosamente",
		"success": true,
	})
}

func (h *Handler) GetFeed(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	filter := FeedFilter{
		Page:     p.Page,
		PageSize: p.PageSize,
	}

	if rawLat, rawLng := c.Query("lat"), c.Query("lng"); rawLat != "" || rawLng != "" {
		lat, errLat := strconv.ParseFloat(rawLat, 64)
		lng, errLng := strconv.ParseFloat(rawLng, 64)
		if errLat != nil || errLng != nil {
			helper.RespondError(c, errorsx.BadRequest("Parámetros 'lat' y 'lng' inválidos"))
			return
		}
		filter.Latitude = &lat
		filter.Longitude = &lng
	}
	if raw := c.Query("radius_km"); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || v <= 0 {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'radius_km' inválido"))
			return
		}
		filter.RadiusKM = &v
	}

	result, err := h.s.GetFeed(c.Request.Context(), authID, filter)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Recomendaciones obtenidas exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) GetSavedOffers(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.GetSavedOffers(c.Request.Context(), authID, p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Vacantes guardadas obtenidas exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) GetSuggestedCandidates(c *gin.Context) {
	_, recruiterAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	jobOfferID, err := utils.ValidateParamsId(c, "id")
	if err != nil || jobOfferID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.GetSuggestedCandidates(c.Request.Context(), recruiterAuthID, jobOfferID, p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Candidatos sugeridos obtenidos exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) ExplainMatch(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	jobOfferID, err := utils.ValidateParamsId(c, "id")
	if err != nil || jobOfferID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	result, err := h.s.ExplainMatch(c.Request.Context(), authID, jobOfferID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Análisis de compatibilidad obtenido exitosamente",
		"data":    result,
		"success": true,
	})
}

func (h *Handler) GetSkillRecommendations(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	sampleSize := DefaultSkillRecSampleSize
	if raw := c.Query("sample_size"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'sample_size' inválido"))
			return
		}
		sampleSize = v
	}

	limit := DefaultSkillRecLimit
	if raw := c.Query("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'limit' inválido"))
			return
		}
		limit = v
	}

	result, err := h.s.GetSkillRecommendations(c.Request.Context(), authID, sampleSize, limit)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Recomendaciones de habilidades obtenidas exitosamente",
		"data":    result,
		"success": true,
	})
}
