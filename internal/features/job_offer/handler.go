package joboffer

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

func (h *Handler) Create(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req CreateJobOfferInput
	if !helper.BindJSON(c, &req) {
		return
	}

	created, err := h.s.Create(c.Request.Context(), authID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Vacante creada y enviada a revisión exitosamente",
		"data":    created,
		"success": true,
	})
}

func (h *Handler) Update(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	var req UpdateJobOfferInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.Update(c.Request.Context(), authID, offerID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Vacante actualizada exitosamente",
		"success": true,
	})
}

func (h *Handler) Resubmit(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	var req ResubmitJobOfferInput
	if c.Request.ContentLength > 0 {
		if !helper.BindJSON(c, &req) {
			return
		}
	}

	if err := h.s.Resubmit(c.Request.Context(), authID, offerID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Vacante reenviada a revisión exitosamente",
		"success": true,
	})
}

func (h *Handler) Close(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	var req CloseJobOfferInput
	if c.Request.ContentLength > 0 {
		if !helper.BindJSON(c, &req) {
			return
		}
	}

	if err := h.s.Close(c.Request.Context(), authID, offerID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Vacante cerrada exitosamente",
		"success": true,
	})
}

func (h *Handler) GetByID(c *gin.Context) {
	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	var viewerAuthID uint64
	if _, id, err := utils.ExtractedParamsJwt(c); err == nil {
		viewerAuthID = id
	}

	detail, err := h.s.GetByID(c.Request.Context(), offerID, viewerAuthID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Vacante obtenida exitosamente",
		"data":    detail,
		"success": true,
	})
}

func (h *Handler) ListPublic(c *gin.Context) {
	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	search, err := utils.NormalizeSearch(c.Query("search"))
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	var viewerAuthID uint64
	if _, id, err := utils.ExtractedParamsJwt(c); err == nil {
		viewerAuthID = id
	}

	filter := PublicFilter{
		ViewerAuthID: viewerAuthID,
		Audience:     c.Query("audience"),
		Search:       search,
		Page:         p.Page,
		PageSize:     p.PageSize,
	}

	if raw := c.Query("modality_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'modality_id' inválido"))
			return
		}
		filter.ModalityID = v
	}
	if raw := c.Query("type_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'type_id' inválido"))
			return
		}
		filter.TypeID = v
	}
	if raw := c.Query("min_salary"); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || v < 0 {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'min_salary' inválido"))
			return
		}
		filter.MinSalary = &v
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

	result, err := h.s.ListPublic(c.Request.Context(), filter)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Vacantes obtenidas exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) ListMine(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	q, err := utils.ParseStateQuery(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.ListMine(c.Request.Context(), authID, q.StatusID, q.Query, q.Page, q.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Vacantes de la empresa obtenidas exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) ListForStaff(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	q, err := utils.ParseStateQuery(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	var companyID uint64
	if raw := c.Query("company_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'company_id' inválido"))
			return
		}
		companyID = v
	}

	result, err := h.s.ListForStaff(c.Request.Context(), actorAuthID, q.StatusID, companyID, q.Query, q.Page, q.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Vacantes obtenidas exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) Review(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	var req ReviewJobOfferInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.Review(c.Request.Context(), actorAuthID, offerID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Revisión de vacante registrada exitosamente",
		"success": true,
	})
}

func (h *Handler) ListApprovalLogsForStaff(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.ListApprovalLogsForStaff(c.Request.Context(), actorAuthID, offerID, p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Historial de aprobaciones obtenido exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) ListApprovalLogsForCompany(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.ListApprovalLogsForCompany(c.Request.Context(), authID, offerID, p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Historial de aprobaciones obtenido exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) GetSkills(c *gin.Context) {
	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	_, viewerAuthID, _ := utils.ExtractedParamsJwt(c)

	items, err := h.s.GetSkills(c.Request.Context(), offerID, viewerAuthID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}

func (h *Handler) AddSkill(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	var req OfferSkillInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.AddSkill(c.Request.Context(), authID, offerID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Habilidad agregada a la vacante exitosamente", "success": true})
}

func (h *Handler) RemoveSkill(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	skillID, err := utils.ValidateParamsId(c, "skill_id")
	if err != nil || skillID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de habilidad inválido"))
		return
	}

	if err := h.s.RemoveSkill(c.Request.Context(), authID, offerID, skillID); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Habilidad eliminada de la vacante exitosamente", "success": true})
}

func (h *Handler) GetLanguages(c *gin.Context) {
	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	_, viewerAuthID, _ := utils.ExtractedParamsJwt(c)

	items, err := h.s.GetLanguages(c.Request.Context(), offerID, viewerAuthID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items, "success": true})
}

func (h *Handler) AddLanguage(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	var req OfferLanguageInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.AddLanguage(c.Request.Context(), authID, offerID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Idioma agregado a la vacante exitosamente", "success": true})
}

func (h *Handler) RemoveLanguage(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	languageID, err := utils.ValidateParamsId(c, "language_id")
	if err != nil || languageID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de idioma inválido"))
		return
	}

	if err := h.s.RemoveLanguage(c.Request.Context(), authID, offerID, languageID); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Idioma eliminado de la vacante exitosamente", "success": true})
}

func (h *Handler) SuggestSkills(c *gin.Context) {
	var req SuggestSkillsInput
	if !helper.BindJSON(c, &req) {
		return
	}

	items, err := h.s.SuggestSkills(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Habilidades sugeridas generadas exitosamente",
		"data":    items,
		"success": true,
	})
}

func (h *Handler) GetSimilarForStaff(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	threshold := DefaultSimilarThreshold
	if raw := c.Query("threshold"); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'threshold' inválido"))
			return
		}
		threshold = v
	}

	items, err := h.s.GetSimilarForStaff(c.Request.Context(), actorAuthID, offerID, threshold)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Vacantes similares obtenidas exitosamente",
		"data":    items,
		"success": true,
	})
}

func (h *Handler) EvaluateDraft(c *gin.Context) {
	var req EvaluateJobOfferInput
	if !helper.BindJSON(c, &req) {
		return
	}

	result, err := h.s.EvaluateDraft(c.Request.Context(), req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Evaluación de viabilidad generada exitosamente",
		"data":    result,
		"success": true,
	})
}

func (h *Handler) GetViabilityForStaff(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	result, err := h.s.GetViabilityForStaff(c.Request.Context(), actorAuthID, offerID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Reporte de viabilidad obtenido exitosamente",
		"data":    result,
		"success": true,
	})
}
