package routes

import (
	"orrbi/config"

	"orrbi/internal/features/auth"
	"orrbi/internal/shared/middleware"
	"orrbi/internal/shared/utils"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func AuthRoutes(rg *gin.RouterGroup) {
	h := auth.NewAuthHandler(authUc)
	strict := middleware.RateLimiterRedis(config.Rdb, "auth", rate.Every(time.Minute/5), 5)

	public := rg.Group("")
	{
		public.GET("/roles/public", h.GetPublicRoles)
		public.POST("/login", strict, h.Login)
		public.POST("/login-mobile", strict, h.LoginMobile)
		public.POST("/forward-email-verification", strict, h.ForwardEmailVerification)
		public.POST("/forgot-password", strict, h.SendPasswordReset)
		public.POST("/register", strict, idempotencyMiddleware(), h.Register)
		public.POST("/logout", h.Logout)
		public.POST("/refresh-token", h.RefreshToken)
		public.POST("/refresh-token-mobile", h.RefreshTokenMobile)
	}

	preAuth := rg.Group("")
	preAuth.Use(preAuthMiddleware())
	{
		preAuth.POST("/verify-2fa", strict, h.Verify2FALogin)
	}

	rg.GET("/confirm-account", oneTimeTokenMiddleware(utils.TokenPurposeConfirmAccount), idempotencyMiddleware(), h.ConfirmAccount)
	rg.PATCH("/reset-password", oneTimeTokenMiddleware(utils.TokenPurposeResetPassword), idempotencyMiddleware(), h.ResetPassword)

	protected := rg.Group("")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.GET("/session", h.GetSession)
		protected.GET("/roles/internal", requireRolesMiddleware("admin", "manager"), h.GetInternalRoles)
		protected.POST("/verify-email", requireRolesMiddleware("admin", "manager", "coordinator"), strict, h.VerifyEmail)
		protected.PATCH("/change-password", strict, h.UpdatePassword)
		protected.POST("/2fa/enable", h.EnableTWOFA)
		protected.POST("/2fa/confirm", strict, h.ConfirmTWOFA)
		protected.POST("/2fa/disable", strict, h.DisableTWOFA)
	}
}
