package routes

import (
	"orrbi/internal/features/candidate"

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
		protected.POST("/avatar", h.UploadAvatar)
		protected.POST("/cv", h.UploadCV)

		protected.GET("/skills", h.GetMySkills)
		protected.POST("/skills", h.AddSkill)
		protected.PATCH("/skills/:id", h.UpdateSkill)
		protected.DELETE("/skills/:id", h.DeleteSkill)

		protected.GET("/languages", h.GetMyLanguages)
		protected.POST("/languages", h.AddLanguage)
		protected.PATCH("/languages/:id", h.UpdateLanguage)
		protected.DELETE("/languages/:id", h.DeleteLanguage)

		protected.GET("/trajectories", h.GetMyTrajectories)
		protected.POST("/trajectories", h.CreateTrajectory)
		protected.PATCH("/trajectories/:id", h.UpdateTrajectory)
		protected.DELETE("/trajectories/:id", h.DeleteTrajectory)
	}
}
