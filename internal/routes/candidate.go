package routes

import (
	"orrbi/features/candidate"

	"github.com/gin-gonic/gin"
)

func CandidateRoutes(rg *gin.RouterGroup) {
	h := candidate.NewHandler(candidateUc)

	protected := rg.Group("/candidate")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.POST("/profile", h.CompleteProfile)
		protected.GET("/profile", h.GetMyProfile)
		protected.PATCH("/profile", h.UpdateProfile)
		protected.GET("/skills", h.GetMySkills)
		protected.GET("/languages", h.GetMyLanguages)
		protected.GET("/trajectories", h.GetMyTrajectories)
		protected.POST("/avatar", h.UploadAvatar)
		protected.POST("/cv", h.UploadCV)
	}
}
