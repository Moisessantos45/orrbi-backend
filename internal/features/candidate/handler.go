package candidate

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

	var req CompleteProfileInput
	if !helper.BindJSON(c, &req) {
		return
	}

	profile, err := h.s.CompleteProfile(ctx, authID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Perfil de candidato completado exitosamente",
		"data":    profile,
		"success": true,
	})
}

func (h *Handler) GetMyProfile(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		log.Printf("Error extrayendo datos del JWT: %v", err)
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	profile, err := h.s.GetByAuthID(c.Request.Context(), authID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Perfil obtenido exitosamente",
		"data":    profile,
		"success": true,
	})
}

func (h *Handler) GetMySkills(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	skills, err := h.s.GetSkillsByAuthID(c.Request.Context(), authID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Habilidades obtenidas exitosamente",
		"data":    skills,
		"success": true,
	})
}

func (h *Handler) GetMyLanguages(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	languages, err := h.s.GetLanguagesByAuthID(c.Request.Context(), authID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Idiomas obtenidos exitosamente",
		"data":    languages,
		"success": true,
	})
}

func (h *Handler) GetMyTrajectories(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	trajectories, err := h.s.GetTrajectoriesByAuthID(c.Request.Context(), authID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trayectorias obtenidas exitosamente",
		"data":    trajectories,
		"success": true,
	})
}

func (h *Handler) AddSkill(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	var req AddSkillInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.AddSkill(c.Request.Context(), authID, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Habilidad agregada exitosamente", "success": true})
}

func (h *Handler) UpdateSkill(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateSkillInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateSkill(c.Request.Context(), authID, id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Habilidad actualizada exitosamente", "success": true})
}

func (h *Handler) DeleteSkill(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	if err := h.s.DeleteSkill(c.Request.Context(), authID, id); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Habilidad eliminada exitosamente", "success": true})
}

func (h *Handler) AddLanguage(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	var req AddLanguageInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.AddLanguage(c.Request.Context(), authID, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Idioma agregado exitosamente", "success": true})
}

func (h *Handler) UpdateLanguage(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateLanguageInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateLanguage(c.Request.Context(), authID, id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Idioma actualizado exitosamente", "success": true})
}

func (h *Handler) DeleteLanguage(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	if err := h.s.DeleteLanguage(c.Request.Context(), authID, id); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Idioma eliminado exitosamente", "success": true})
}

func (h *Handler) CreateTrajectory(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	var req CreateTrajectoryInput
	if !helper.BindJSON(c, &req) {
		return
	}
	created, err := h.s.CreateTrajectory(c.Request.Context(), authID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Trayectoria agregada exitosamente", "data": created, "success": true})
}

func (h *Handler) UpdateTrajectory(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	var req UpdateTrajectoryInput
	if !helper.BindJSON(c, &req) {
		return
	}
	if err := h.s.UpdateTrajectory(c.Request.Context(), authID, id, req); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Trayectoria actualizada exitosamente", "success": true})
}

func (h *Handler) DeleteTrajectory(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}
	id, err := utils.ValidateParamsId(c, "id")
	if err != nil || id == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID inválido"))
		return
	}
	if err := h.s.DeleteTrajectory(c.Request.Context(), authID, id); err != nil {
		helper.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Trayectoria eliminada exitosamente", "success": true})
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		log.Printf("Error extrayendo datos del JWT: %v", err)
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req UpdateProfileInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateProfile(c.Request.Context(), authID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Perfil actualizado exitosamente",
		"success": true,
	})
}

func (h *Handler) UploadAvatar(c *gin.Context) {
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

	slug, path, err := utils.SaveFile("candidates/avatars", "", file, c)
	if err != nil {
		_ = utils.DeleteFile(path)
		helper.RespondError(c, err)
		return
	}

	if err := h.s.UploadAvatar(c.Request.Context(), authID, slug, path, mimeType, size); err != nil {
		_ = utils.DeleteFile(path)
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Avatar actualizado exitosamente",
		"success": true,
	})
}

func (h *Handler) UploadCV(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	file, size, mimeType, err := utils.ExtractPDF(c, "cv")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	slug, path, err := utils.SaveFile("candidates/cvs", "", file, c)
	if err != nil {
		_ = utils.DeleteFile(path)
		helper.RespondError(c, err)
		return
	}

	if err := h.s.UploadCV(c.Request.Context(), authID, slug, path, mimeType, size); err != nil {
		_ = utils.DeleteFile(path)
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Curriculum Vitae actualizado exitosamente",
		"success": true,
	})
}
