package company

import (
	"log"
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
