package form

import (
	"net/http"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"orrbi/internal/shared/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	s Service
}

func NewHandler(s Service) *Handler {
	return &Handler{s: s}
}

func (h *Handler) GetCatalogs(c *gin.Context) {
	catalogs, err := h.s.GetCatalogs(c.Request.Context())
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Catálogos de formularios obtenidos exitosamente",
		"data":    catalogs,
		"success": true,
	})
}

func (h *Handler) CreateForm(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req CreateFormInput
	if !helper.BindJSON(c, &req) {
		return
	}

	created, err := h.s.CreateForm(c.Request.Context(), actorAuthID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Formulario creado exitosamente",
		"data":    created,
		"success": true,
	})
}

func (h *Handler) ListStaffForms(c *gin.Context) {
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

	var formTypeID uint64
	if raw := strings.TrimSpace(c.Query("form_type_id")); raw != "" {
		parsed, parseErr := strconv.ParseUint(raw, 10, 64)
		if parseErr != nil {
			helper.RespondError(c, errorsx.BadRequest("form_type_id inválido"))
			return
		}
		formTypeID = parsed
	}

	result, err := h.s.ListStaffForms(c.Request.Context(), actorAuthID, q.StatusID, formTypeID, q.Query, q.Page, q.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Formularios obtenidos exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) GetStaffFormByID(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	formID, err := utils.ValidateParamsId(c, "id")
	if err != nil || formID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de formulario inválido"))
		return
	}

	detail, err := h.s.GetStaffFormByID(c.Request.Context(), actorAuthID, formID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Formulario obtenido exitosamente",
		"data":    detail,
		"success": true,
	})
}

func (h *Handler) UpdateForm(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	formID, err := utils.ValidateParamsId(c, "id")
	if err != nil || formID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de formulario inválido"))
		return
	}

	var req UpdateFormInput
	if !helper.BindJSON(c, &req) {
		return
	}

	updated, err := h.s.UpdateForm(c.Request.Context(), actorAuthID, formID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Formulario actualizado exitosamente",
		"data":    updated,
		"success": true,
	})
}

func (h *Handler) UpdateFormStatus(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	formID, err := utils.ValidateParamsId(c, "id")
	if err != nil || formID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de formulario inválido"))
		return
	}

	var req UpdateFormStatusInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateFormStatus(c.Request.Context(), actorAuthID, formID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Estatus de formulario actualizado exitosamente",
		"success": true,
	})
}

func (h *Handler) AssignForm(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	formID, err := utils.ValidateParamsId(c, "id")
	if err != nil || formID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de formulario inválido"))
		return
	}

	var req AssignFormInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.AssignForm(c.Request.Context(), actorAuthID, formID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Formulario asignado exitosamente",
		"success": true,
	})
}

func (h *Handler) ListFormSubmissions(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	formID, err := utils.ValidateParamsId(c, "id")
	if err != nil || formID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de formulario inválido"))
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.ListFormSubmissions(c.Request.Context(), actorAuthID, formID, p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Respuestas obtenidas exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) GetFormAnalytics(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	formID, err := utils.ValidateParamsId(c, "id")
	if err != nil || formID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de formulario inválido"))
		return
	}

	stats, err := h.s.GetFormAnalytics(c.Request.Context(), actorAuthID, formID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Estadísticas de formulario obtenidas exitosamente",
		"data":    stats,
		"success": true,
	})
}

func (h *Handler) ListMyForms(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	items, err := h.s.ListMyForms(c.Request.Context(), authID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Formularios del usuario obtenidos exitosamente",
		"data":    items,
		"success": true,
	})
}

func (h *Handler) GetFormForUser(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	formID, err := utils.ValidateParamsId(c, "id")
	if err != nil || formID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de formulario inválido"))
		return
	}

	detail, err := h.s.GetFormForUser(c.Request.Context(), authID, formID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Formulario obtenido exitosamente",
		"data":    detail,
		"success": true,
	})
}

func (h *Handler) SubmitForm(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	formID, err := utils.ValidateParamsId(c, "id")
	if err != nil || formID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de formulario inválido"))
		return
	}

	var req SubmitFormInput
	if !helper.BindJSON(c, &req) {
		return
	}

	submitted, err := h.s.SubmitForm(c.Request.Context(), authID, formID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Formulario enviado exitosamente",
		"data":    submitted,
		"success": true,
	})
}
