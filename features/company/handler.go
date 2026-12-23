package company

import (
	"log"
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

func (h *Handler) CompleteProfile(c *gin.Context) {
	ctx := c.Request.Context()

	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req CompleteCompanyInput
	if !helper.BindJSON(c, &req) {
		return
	}

	company, err := h.s.CompleteProfile(ctx, authID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Perfil de empresa completado exitosamente",
		"data":    company,
		"success": true,
	})
}

func (h *Handler) GetMyCompany(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		log.Printf("Error extrayendo datos del JWT: %v", err)
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	company, err := h.s.GetMyCompany(c.Request.Context(), authID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Empresa obtenida exitosamente",
		"data":    company,
		"success": true,
	})
}

func (h *Handler) GetMyMembers(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	members, err := h.s.GetMyMembers(c.Request.Context(), authID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Miembros obtenidos exitosamente",
		"data":    members,
		"success": true,
	})
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		log.Printf("Error extrayendo datos del JWT: %v", err)
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req UpdateCompanyInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateProfile(c.Request.Context(), authID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Empresa actualizada exitosamente",
		"success": true,
	})
}

func (h *Handler) UploadLogo(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	file, size, mimeType, err := utils.ExtractImage(c, "image")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	slug, path, err := utils.SaveFile("companies/logos", "", file, c)
	if err != nil {
		_ = utils.DeleteFile(path)
		helper.RespondError(c, err)
		return
	}

	if err := h.s.UploadLogo(c.Request.Context(), authID, slug, path, mimeType, size); err != nil {
		_ = utils.DeleteFile(path)
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logotipo actualizado exitosamente",
		"success": true,
	})
}

func (h *Handler) GetMyApprovalLogs(c *gin.Context) {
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

	result, err := h.s.GetMyApprovalLogs(c.Request.Context(), authID, p.Page, p.PageSize)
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

func (h *Handler) ResubmitForReview(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req ResubmitCompanyInput
	if c.Request.ContentLength > 0 {
		if !helper.BindJSON(c, &req) {
			return
		}
	}

	if err := h.s.ResubmitForReview(c.Request.Context(), authID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Empresa reenviada a revisión exitosamente",
		"success": true,
	})
}

func (h *Handler) AddRecruiter(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req AddRecruiterInput
	if !helper.BindJSON(c, &req) {
		return
	}

	created, err := h.s.AddRecruiter(c.Request.Context(), authID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Reclutador agregado exitosamente",
		"data":    created,
		"success": true,
	})
}

func (h *Handler) SetMemberActive(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de miembro inválido"))
		return
	}

	var req SetMemberActiveInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.SetMemberActive(c.Request.Context(), authID, memberID, *req.Active); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Estatus de miembro actualizado exitosamente",
		"success": true,
	})
}
