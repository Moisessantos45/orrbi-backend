package auth

import (
	"errors"
	"log"
	"net/http"
	"orrbi/internal/shared/errorsx"
	"orrbi/internal/shared/helper"
	"orrbi/internal/shared/utils"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

const refreshCookieMaxAge = 10 * 60 * 60 // 10h, alineado con refreshTokenTTL en Redis

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=72"`
	Role     string `json:"role" binding:"omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdatePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6,max=72"`
}

type Confirm2FARequest struct {
	Code string `json:"code" binding:"required"`
}

type Disable2FARequest struct {
	Password string `json:"password" binding:"required"`
	Code     string `json:"code" binding:"required"`
}

type RefreshTokenMobileRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type Handler struct {
	s Service
}

func getCookieDomain(_ *gin.Context) string {
	return strings.TrimSpace(os.Getenv("COOKIE_DOMAIN"))
}

func isSecureCookie() bool {
	return os.Getenv("GO_ENV") == "prod"
}

func NewAuthHandler(s Service) *Handler {
	return &Handler{
		s: s,
	}
}

func jwtError(c *gin.Context, err error) {
	log.Printf("Error extrayendo datos del JWT: %v", err)
	helper.RespondError(c, errorsx.ErrUnauthorized)
}

func (h *Handler) Login(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	ctx := c.Request.Context()

	var req LoginRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	meta := LoginMetadata{
		IPAddress: c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
	}

	user, tokenOrSession, err := h.s.Login(ctx, req.Email, req.Password, meta)
	if err != nil {
		if errors.Is(err, errorsx.ErrCodeEmailNotVerified) {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Correo no verificado",
				"code":    "EMAIL_NOT_VERIFIED",
			})
			return
		}

		if errors.Is(err, errorsx.ErrPending2FA) {
			c.SetCookie("pre_auth_session", tokenOrSession, 5*60, "/", getCookieDomain(c), isSecureCookie(), true)
			c.JSON(http.StatusAccepted, gin.H{
				"message": "Se requiere verificación de dos factores",
				"code":    "PENDING_2FA",
			})
			return
		}

		if errors.Is(err, errorsx.ErrInvalidCredentials) {
			log.Printf("Login fallido para un correo (credenciales inválidas)")
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid email or password"})
			return
		}

		helper.RespondError(c, err)
		return
	}

	log.Printf("Usuario %d inició sesión correctamente", user.ID)

	c.SetCookie("refresh_token", tokenOrSession, refreshCookieMaxAge, "/", getCookieDomain(c), isSecureCookie(), true)

	c.JSON(http.StatusOK, gin.H{"data": user, "message": "Login successful"})
}

func (h *Handler) LoginMobile(c *gin.Context) {
	ctx := c.Request.Context()

	var req LoginRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	meta := LoginMetadata{
		IPAddress: c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
	}

	user, tokenOrSession, err := h.s.LoginMobile(ctx, req.Email, req.Password, meta)
	if err != nil {
		if errors.Is(err, errorsx.ErrCodeEmailNotVerified) {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Correo no verificado",
				"code":    "EMAIL_NOT_VERIFIED",
			})
			return
		}

		if errors.Is(err, errorsx.ErrPending2FA) {
			c.JSON(http.StatusAccepted, gin.H{
				"message": "Se requiere verificación de dos factores",
				"code":    "PENDING_2FA",
				"data": gin.H{
					"session_id": tokenOrSession,
				},
			})
			return
		}

		if errors.Is(err, errorsx.ErrInvalidCredentials) {
			log.Printf("Login móvil fallido para un correo (credenciales inválidas)")
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid email or password"})
			return
		}

		helper.RespondError(c, err)
		return
	}

	log.Printf("Usuario %d inició sesión correctamente (móvil)", user.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"data": gin.H{
			"user":          user,
			"token":         user.Token,
			"access_token":  user.Token,
			"refresh_token": tokenOrSession,
		},
	})
}

func (h *Handler) Verify2FALogin(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	ctx := c.Request.Context()

	sessionID, err := c.Cookie("pre_auth_session")
	if err != nil || sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Sesión de pre-autenticación no encontrada o expirada"})
		return
	}

	type Verify2FARequest struct {
		Code string `json:"code" binding:"required"`
	}

	var req Verify2FARequest
	if !helper.BindJSON(c, &req) {
		return
	}

	meta := LoginMetadata{
		IPAddress: c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
	}

	user, refreshToken, err := h.s.Verify2FALogin(ctx, sessionID, req.Code, meta)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.SetCookie("pre_auth_session", "", -1, "/", getCookieDomain(c), isSecureCookie(), true)
	c.SetCookie("refresh_token", refreshToken, refreshCookieMaxAge, "/", getCookieDomain(c), isSecureCookie(), true)

	c.JSON(http.StatusOK, gin.H{"data": user, "message": "Login exitoso"})
}

func (h *Handler) GetPublicRoles(c *gin.Context) {
	roles, err := h.s.GetPublicRoles(c.Request.Context())
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": roles, "message": "Roles públicos obtenidos exitosamente"})
}

func (h *Handler) GetInternalRoles(c *gin.Context) {
	roles, err := h.s.GetInternalRoles(c.Request.Context())
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": roles, "message": "Roles internos obtenidos exitosamente"})
}

func (h *Handler) Register(c *gin.Context) {
	ctx := c.Request.Context()

	var req RegisterRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	_, err := h.s.Register(ctx, req.Email, req.Password, req.Role)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Usuario registrado exitosamente, por favor verifica tu correo para activar tu cuenta"})
}

func (h *Handler) GetSession(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	session, err := h.s.GetSession(userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": session, "message": "Session retrieved successfully"})
}

func (h *Handler) RefreshToken(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	ctx := c.Request.Context()

	token, err := c.Cookie("refresh_token")
	if err != nil || token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "No refresh token provided"})
		return
	}

	newAccessToken, newRefreshToken, err := h.s.RefreshToken(ctx, token)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.SetCookie("refresh_token", newRefreshToken, refreshCookieMaxAge, "/", getCookieDomain(c), isSecureCookie(), true)

	c.JSON(http.StatusOK, gin.H{
		"message": "Token refreshed successfully",
		"data":    map[string]string{"token": newAccessToken},
	})
}

func (h *Handler) RefreshTokenMobile(c *gin.Context) {
	ctx := c.Request.Context()

	var req RefreshTokenMobileRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	newAccessToken, newRefreshToken, err := h.s.RefreshTokenMobile(ctx, req.RefreshToken)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Token refreshed successfully",
		"data": gin.H{
			"token":         newAccessToken,
			"access_token":  newAccessToken,
			"refresh_token": newRefreshToken,
		},
	})
}

func (h *Handler) ForwardEmailVerification(c *gin.Context) {
	ctx := c.Request.Context()
	type ForwardEmailRequest struct {
		Email string `json:"email" binding:"required,email"`
	}

	var req ForwardEmailRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.ForwardEmailVerification(ctx, req.Email); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Si el correo está registrado, se ha reenviado el enlace de verificación"})
}

func (h *Handler) VerifyEmail(c *gin.Context) {
	type VerifyEmailRequest struct {
		Email string `json:"email" binding:"required,email"`
	}

	var req VerifyEmailRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.VerifyEmail(req.Email); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Correo verificado correctamente", "data": map[string]bool{"exist": true}})
}

func (h *Handler) ConfirmAccount(c *gin.Context) {
	ctx := c.Request.Context()
	token, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	if err := h.s.ConfirmAccount(ctx, userID, token); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tu cuenta ha sido confirmada exitosamente, ya puedes iniciar sesión"})
}

func (h *Handler) SendPasswordReset(c *gin.Context) {
	ctx := c.Request.Context()

	type SendPasswordResetRequest struct {
		Email string `json:"email" binding:"required,email"`
	}

	var req SendPasswordResetRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.SendPasswordReset(ctx, req.Email); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Si el correo está registrado, se ha enviado un enlace para restablecer tu contraseña"})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	ctx := c.Request.Context()
	token, userId, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	type ResetPasswordRequest struct {
		NewPassword string `json:"new_password" binding:"required,min=6,max=72"`
	}

	var req ResetPasswordRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.ResetPassword(ctx, userId, token, req.NewPassword); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tu contraseña ha sido restablecida exitosamente, ya puedes iniciar sesión con tu nueva contraseña"})
}

func (h *Handler) UpdatePassword(c *gin.Context) {
	ctx := c.Request.Context()
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	var req UpdatePasswordRequest
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdatePassword(ctx, userID, req.CurrentPassword, req.NewPassword); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tu contraseña ha sido actualizada exitosamente, por favor vuelve a iniciar sesión"})
}

func (h *Handler) EnableTWOFA(c *gin.Context) {
	ctx := c.Request.Context()
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	uri, secret, err := h.s.EnableTWOFA(ctx, userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Escanea el código QR y confirma con un código TOTP para activar 2FA",
		"data":    map[string]string{"secret": secret, "uri": uri},
	})
}

func (h *Handler) ConfirmTWOFA(c *gin.Context) {
	ctx := c.Request.Context()
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	var req Confirm2FARequest
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.ConfirmTWOFA(ctx, userID, req.Code); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "2FA activado exitosamente"})
}

func (h *Handler) DisableTWOFA(c *gin.Context) {
	ctx := c.Request.Context()
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	var req Disable2FARequest
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.DisableTWOFA(ctx, userID, req.Password, req.Code); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "2FA deshabilitado exitosamente"})
}

func (h *Handler) Logout(c *gin.Context) {
	ctx := c.Request.Context()

	token := ""
	authHeader := c.GetHeader("Authorization")
	if len(authHeader) > 7 && strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimSpace(authHeader[7:])
	}

	if token == "" {
		if cookieToken, err := c.Cookie("refresh_token"); err == nil && cookieToken != "" {
			token = cookieToken
		}
	}

	if token != "" {
		_ = h.s.Logout(ctx, token)
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("refresh_token", "", -1, "/", getCookieDomain(c), isSecureCookie(), true)
	c.SetCookie("pre_auth_session", "", -1, "/", getCookieDomain(c), isSecureCookie(), true)

	c.JSON(http.StatusOK, gin.H{"message": "Sesión cerrada exitosamente"})
}
