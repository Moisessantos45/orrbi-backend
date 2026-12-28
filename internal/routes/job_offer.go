package routes

import (
	joboffer "orrbi/internal/features/job_offer"
	"orrbi/internal/features/staff"

	"github.com/gin-gonic/gin"
)

func JobOfferRoutes(rg *gin.RouterGroup) {
	h := joboffer.NewHandler(jobOfferUc)

	public := rg.Group("/job-offers")
	public.Use(optionalAuthMiddleware())
	{
		public.GET("", h.ListPublic)
		public.GET("/:id", h.GetByID)
		public.GET("/:id/skills", h.GetSkills)
		public.GET("/:id/languages", h.GetLanguages)
	}

	companyGroup := rg.Group("/job-offers")
	companyGroup.Use(authMiddleware())
	companyGroup.Use(idempotencyMiddleware())
	{
		companyGroup.GET("/mine", h.ListMine)
		companyGroup.POST("/suggest-skills", h.SuggestSkills)
		companyGroup.POST("/evaluate", h.EvaluateDraft)
		companyGroup.POST("", h.Create)
		companyGroup.PATCH("/:id", h.Update)
		companyGroup.POST("/:id/resubmit", h.Resubmit)
		companyGroup.PATCH("/:id/close", h.Close)
		companyGroup.GET("/:id/approval-logs", h.ListApprovalLogsForCompany)
		companyGroup.POST("/:id/skills", h.AddSkill)
		companyGroup.DELETE("/:id/skills/:skill_id", h.RemoveSkill)
		companyGroup.POST("/:id/languages", h.AddLanguage)
		companyGroup.DELETE("/:id/languages/:language_id", h.RemoveLanguage)
	}

	staffGroup := rg.Group("/staff/job-offers")
	staffGroup.Use(authMiddleware())
	staffGroup.Use(requireRolesMiddleware(staff.RoleAdmin, staff.RoleManager, staff.RoleCoordinator))
	staffGroup.Use(idempotencyMiddleware())
	{
		staffGroup.GET("", h.ListForStaff)
		staffGroup.GET("/:id/similar", h.GetSimilarForStaff)
		staffGroup.GET("/:id/viability", h.GetViabilityForStaff)
		staffGroup.PATCH("/:id/review", h.Review)
		staffGroup.GET("/:id/approval-logs", h.ListApprovalLogsForStaff)
	}
}
