package analytics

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

func (h *Handler) GetStaffOverview(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	data, err := h.s.GetStaffOverview(c.Request.Context(), actorAuthID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Métricas generales obtenidas exitosamente",
		"data":    data,
		"success": true,
	})
}

func (h *Handler) GetStaffTrends(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	data, err := h.s.GetStaffTrends(c.Request.Context(), actorAuthID, c.Query("from"), c.Query("to"), c.Query("granularity"))
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tendencias obtenidas exitosamente",
		"data":    data,
		"success": true,
	})
}

func (h *Handler) GetStaffSkillsGap(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var facultyID, careerID uint64
	if raw := c.Query("faculty_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'faculty_id' inválido"))
			return
		}
		facultyID = v
	}
	if raw := c.Query("career_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'career_id' inválido"))
			return
		}
		careerID = v
	}

	limit := DefaultSkillsGapLimit
	if raw := c.Query("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'limit' inválido"))
			return
		}
		limit = v
	}

	items, err := h.s.GetStaffSkillsGap(c.Request.Context(), actorAuthID, facultyID, careerID, limit)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Brecha de habilidades obtenida exitosamente",
		"data":    items,
		"success": true,
	})
}

func (h *Handler) GetStaffSalaries(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	items, err := h.s.GetStaffSalaries(c.Request.Context(), actorAuthID, c.Query("group_by"))
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Estadísticas salariales obtenidas exitosamente",
		"data":    items,
		"success": true,
	})
}

func (h *Handler) GetStaffGeo(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	limit := DefaultGeoPointsLimit
	if raw := c.Query("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'limit' inválido"))
			return
		}
		limit = v
	}

	data, err := h.s.GetStaffGeo(c.Request.Context(), actorAuthID, limit)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Distribución geográfica obtenida exitosamente",
		"data":    data,
		"success": true,
	})
}

func (h *Handler) GetCompanyOverview(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	data, err := h.s.GetCompanyOverview(c.Request.Context(), authID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Métricas de empresa obtenidas exitosamente",
		"data":    data,
		"success": true,
	})
}

func (h *Handler) GetCompanyFunnel(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var offerID uint64
	if raw := c.Query("job_offer_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			helper.RespondError(c, errorsx.BadRequest("Parámetro 'job_offer_id' inválido"))
			return
		}
		offerID = v
	}

	data, err := h.s.GetCompanyFunnel(c.Request.Context(), authID, offerID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Embudo de postulaciones obtenido exitosamente",
		"data":    data,
		"success": true,
	})
}

func (h *Handler) GetCompanyTrends(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	data, err := h.s.GetCompanyTrends(c.Request.Context(), authID, c.Query("from"), c.Query("to"), c.Query("granularity"))
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tendencias de empresa obtenidas exitosamente",
		"data":    data,
		"success": true,
	})
}
