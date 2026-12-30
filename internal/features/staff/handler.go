package staff

import (
	"log"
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

func (h *Handler) RegisterStaff(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req RegisterStaffInput
	if !helper.BindJSON(c, &req) {
		return
	}

	created, err := h.s.RegisterStaff(c.Request.Context(), actorAuthID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Usuario de staff registrado exitosamente",
		"data":    created,
		"success": true,
	})
}

func (h *Handler) ListStaff(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	items, err := h.s.ListStaff(c.Request.Context(), actorAuthID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Personal interno obtenido exitosamente",
		"data":    items,
		"success": true,
	})
}

func (h *Handler) GetStaffByAuthID(c *gin.Context) {
	targetID, err := utils.ValidateParamsId(c, "id")
	if err != nil || targetID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de usuario inválido"))
		return
	}

	profile, err := h.s.GetByAuthID(c.Request.Context(), targetID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Perfil de staff obtenido exitosamente",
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
		"message": "Perfil de staff obtenido exitosamente",
		"data":    profile,
		"success": true,
	})
}

func (h *Handler) UpdateMyProfile(c *gin.Context) {
	_, authID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req UpdateStaffProfileInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateMyProfile(c.Request.Context(), authID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Perfil de staff actualizado exitosamente",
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

	slug, path, err := utils.SaveFile("staff/avatars", "", file, c)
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

func (h *Handler) UpdateUserStatus(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	targetID, err := utils.ValidateParamsId(c, "id")
	if err != nil || targetID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de usuario inválido"))
		return
	}

	var req UpdateUserStatusInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateUserStatus(c.Request.Context(), actorAuthID, targetID, req.StatusName); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Estatus de usuario actualizado exitosamente",
		"success": true,
	})
}

func (h *Handler) UpdateUserPassword(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	targetID, err := utils.ValidateParamsId(c, "id")
	if err != nil || targetID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de usuario inválido"))
		return
	}

	var req AdminUpdatePasswordInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateUserPassword(c.Request.Context(), actorAuthID, targetID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Contraseña actualizada exitosamente",
		"success": true,
	})
}

func (h *Handler) UpdateUserEmail(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	targetID, err := utils.ValidateParamsId(c, "id")
	if err != nil || targetID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de usuario inválido"))
		return
	}

	var req AdminUpdateEmailInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateUserEmail(c.Request.Context(), actorAuthID, targetID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Correo actualizado exitosamente; se envió un enlace de confirmación al nuevo correo",
		"success": true,
	})
}

func (h *Handler) RegisterCompany(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	var req RegisterCompanyByStaffInput
	if !helper.BindJSON(c, &req) {
		return
	}

	created, err := h.s.RegisterCompany(c.Request.Context(), actorAuthID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Empresa registrada exitosamente; se envió un correo de confirmación a la cuenta de acceso",
		"data":    created,
		"success": true,
	})
}

func (h *Handler) UpdateCompany(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	companyID, err := utils.ValidateParamsId(c, "id")
	if err != nil || companyID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de empresa inválido"))
		return
	}

	var req UpdateCompanyByStaffInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateCompany(c.Request.Context(), actorAuthID, companyID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Empresa actualizada exitosamente",
		"success": true,
	})
}

func (h *Handler) ListCompanies(c *gin.Context) {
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

	result, err := h.s.ListCompanies(c.Request.Context(), actorAuthID, q.StatusID, q.Query, q.Page, q.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Empresas obtenidas exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) GetCompanyByID(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	companyID, err := utils.ValidateParamsId(c, "id")
	if err != nil || companyID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de empresa inválido"))
		return
	}

	detail, err := h.s.GetCompanyByID(c.Request.Context(), actorAuthID, companyID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Empresa obtenida exitosamente",
		"data":    detail,
		"success": true,
	})
}

func (h *Handler) ReviewCompany(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	companyID, err := utils.ValidateParamsId(c, "id")
	if err != nil || companyID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de empresa inválido"))
		return
	}

	var req ReviewCompanyInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.ReviewCompany(c.Request.Context(), actorAuthID, companyID, req); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Revisión de empresa registrada exitosamente",
		"success": true,
	})
}

func (h *Handler) ListCompanyApprovalLogs(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	companyID, err := utils.ValidateParamsId(c, "id")
	if err != nil || companyID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de empresa inválido"))
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.ListCompanyApprovalLogs(c.Request.Context(), actorAuthID, companyID, p.Page, p.PageSize)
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

func (h *Handler) ListCandidates(c *gin.Context) {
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

	candidateType := c.Query("candidate_type")

	result, err := h.s.ListCandidates(c.Request.Context(), actorAuthID, candidateType, q.StatusID, q.Query, q.Page, q.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Candidatos obtenidos exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) GetCandidateByAuthID(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	targetID, err := utils.ValidateParamsId(c, "id")
	if err != nil || targetID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de candidato inválido"))
		return
	}

	detail, err := h.s.GetCandidateByAuthID(c.Request.Context(), actorAuthID, targetID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Candidato obtenido exitosamente",
		"data":    detail,
		"success": true,
	})
}

func (h *Handler) ChangeCandidateType(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	targetID, err := utils.ValidateParamsId(c, "id")
	if err != nil || targetID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de candidato inválido"))
		return
	}

	var req ChangeCandidateTypeInput
	if !helper.BindJSON(c, &req) {
		return
	}

	updated, err := h.s.ChangeCandidateType(c.Request.Context(), actorAuthID, targetID, req)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tipo de candidato actualizado exitosamente",
		"data":    updated,
		"success": true,
	})
}

func (h *Handler) ListCandidateTypeLogs(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	targetID, err := utils.ValidateParamsId(c, "id")
	if err != nil || targetID == 0 {
		helper.RespondError(c, errorsx.BadRequest("ID de candidato inválido"))
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.ListCandidateTypeLogs(c.Request.Context(), actorAuthID, targetID, p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Historial de cambios de tipo obtenido exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}

func (h *Handler) ListLoginLogs(c *gin.Context) {
	_, actorAuthID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		helper.RespondError(c, errorsx.ErrUnauthorized)
		return
	}

	p, err := utils.ParsePagination(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	fromTime, err := ParseLoginDateBound(c.Query("from"), false)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	toTime, err := ParseLoginDateBound(c.Query("to"), true)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var successPtr *bool
	if rawSuccess := strings.TrimSpace(c.Query("success")); rawSuccess != "" {
		parsed, parseErr := strconv.ParseBool(rawSuccess)
		if parseErr != nil {
			helper.RespondError(c, errorsx.BadRequest("El parámetro success debe ser true o false"))
			return
		}
		successPtr = &parsed
	}

	var authID uint64
	if rawAuthID := strings.TrimSpace(c.Query("auth_id")); rawAuthID != "" {
		parsed, parseErr := strconv.ParseUint(rawAuthID, 10, 64)
		if parseErr != nil {
			helper.RespondError(c, errorsx.BadRequest("El parámetro auth_id es inválido"))
			return
		}
		authID = parsed
	}

	filter := LoginLogFilter{
		Role:     c.Query("role"),
		Platform: c.Query("platform"),
		Success:  successPtr,
		AuthID:   authID,
		Search:   c.Query("q"),
		From:     fromTime,
		To:       toTime,
	}

	result, err := h.s.ListLoginLogs(c.Request.Context(), actorAuthID, filter, p.Page, p.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Historial de inicios de sesión obtenido exitosamente",
		"data":     result.Data,
		"paginate": result.Paginate,
		"success":  true,
	})
}
