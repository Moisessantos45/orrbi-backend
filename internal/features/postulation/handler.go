package postulation

import (
	"net/http"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"orrbi/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	s Service
}

func NewHandler(s Service) *Handler {
	return &Handler{s: s}
}

func (h *Handler) Apply(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req ApplyInput
	if !helper.BindJSON(c, &req) {
		return
	}

	created, err := h.s.Apply(c.Request.Context(), authID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Postulación registrada exitosamente",
		"data":    created,
		"success": true,
	})
}

func (h *Handler) GetMyPostulations(c *gin.Context) {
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

	result, err := h.s.GetMyPostulations(c.Request.Context(), authID, q.StatusID, q.Page, q.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Postulaciones obtenidas exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) Withdraw(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	postulationID, err := utils.ValidateParamsId(c, "id")
	if err != nil || postulationID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de postulación inválido"))
		return
	}

	if err := h.s.Withdraw(c.Request.Context(), authID, postulationID); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Postulación retirada exitosamente",
		"success": true,
	})
}

func (h *Handler) GetOfferPostulations(c *gin.Context) {
	_, recruiterAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	offerID, err := utils.ValidateParamsId(c, "id")
	if err != nil || offerID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de vacante inválido"))
		return
	}

	q, err := utils.ParseStateQuery(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.GetOfferPostulations(c.Request.Context(), recruiterAuthID, offerID, q.StatusID, q.Query, c.Query("sort"), q.Page, q.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Postulantes obtenidos exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) ReviewPostulation(c *gin.Context) {
	_, recruiterAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	postulationID, err := utils.ValidateParamsId(c, "id")
	if err != nil || postulationID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de postulación inválido"))
		return
	}

	var req ReviewPostulationInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.ReviewPostulation(c.Request.Context(), recruiterAuthID, postulationID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Estatus de postulación actualizado exitosamente",
		"success": true,
	})
}

func (h *Handler) GetStatusLogs(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	postulationID, err := utils.ValidateParamsId(c, "id")
	if err != nil || postulationID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de postulación inválido"))
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.GetStatusLogs(c.Request.Context(), actorAuthID, postulationID, p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Historial de seguimiento obtenido exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) SubmitReview(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	postulationID, err := utils.ValidateParamsId(c, "id")
	if err != nil || postulationID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de postulación inválido"))
		return
	}

	var req SubmitPostulationReviewInput
	if !helper.BindJSON(c, &req) {
		return
	}

	created, err := h.s.SubmitReview(c.Request.Context(), authID, postulationID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Evaluación registrada exitosamente",
		"data":    created,
		"success": true,
	})
}

func (h *Handler) GetCompanyTransparency(c *gin.Context) {
	companyID, err := utils.ValidateParamsId(c, "id")
	if err != nil || companyID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de empresa inválido"))
		return
	}

	data, err := h.s.GetCompanyTransparency(c.Request.Context(), companyID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Métricas de transparencia obtenidas exitosamente",
		"data":    data,
		"success": true,
	})
}
