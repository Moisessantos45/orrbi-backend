package routes

import (
	"orrbi/internal/features/postulation"

	"github.com/gin-gonic/gin"
)

func PostulationRoutes(rg *gin.RouterGroup) {
	h := postulation.NewHandler(postulationUc)

	protected := rg.Group("/postulations")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.POST("", h.Apply)
		protected.GET("/me", h.GetMyPostulations)
		protected.PATCH("/:id/withdraw", h.Withdraw)
		protected.PATCH("/:id/status", h.ReviewPostulation)
		protected.GET("/:id/status-logs", h.GetStatusLogs)
		protected.POST("/:id/review", h.SubmitReview)
	}

	offerApplicants := rg.Group("/job-offers")
	offerApplicants.Use(authMiddleware())
	offerApplicants.Use(idempotencyMiddleware())
	{
		offerApplicants.GET("/:id/postulations", h.GetOfferPostulations)
	}

	publicTransparency := rg.Group("/companies")
	{
		publicTransparency.GET("/:id/transparency", h.GetCompanyTransparency)
	}
}
