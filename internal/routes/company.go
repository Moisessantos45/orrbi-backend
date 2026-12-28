package routes

import (
	"orrbi/internal/features/company"

	"github.com/gin-gonic/gin"
)

func CompanyRoutes(rg *gin.RouterGroup) {
	h := company.NewHandler(companyUc)

	protected := rg.Group("/company")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.POST("/profile", h.CompleteProfile)
		protected.GET("/profile", h.GetMyCompany)
		protected.PATCH("/profile", h.UpdateProfile)
		protected.POST("/logo", h.UploadLogo)
		protected.POST("/resubmit", h.ResubmitForReview)
		protected.GET("/approval-logs", h.GetMyApprovalLogs)

		protected.GET("/members", h.GetMyMembers)
		protected.POST("/members", h.AddRecruiter)
		protected.PATCH("/members/:id/status", h.SetMemberActive)
	}
}
