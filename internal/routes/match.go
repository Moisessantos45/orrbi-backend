package routes

import (
	"orrbi/features/match"

	"github.com/gin-gonic/gin"
)

func MatchRoutes(rg *gin.RouterGroup) {
	h := match.NewHandler(matchUc)

	protected := rg.Group("/match")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.POST("/interactions", h.RecordInteraction)
		protected.GET("/feed", h.GetFeed)
		protected.GET("/saved", h.GetSavedOffers)
	}

	offerMatch := rg.Group("/job-offers")
	offerMatch.Use(authMiddleware())
	offerMatch.Use(idempotencyMiddleware())
	{
		offerMatch.GET("/:id/suggested-candidates", h.GetSuggestedCandidates)
	}
}
