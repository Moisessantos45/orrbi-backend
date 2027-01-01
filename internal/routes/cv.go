package routes

import (
	"orrbi/config"

	cvbuilder "orrbi/internal/features/cv_builder"
	"orrbi/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func CVRoutes(rg *gin.RouterGroup) {
	h := cvbuilder.NewHandler(cvBuilderUc)

	public := rg.Group("/cv")
	{
		public.GET("/engines", h.GetEngines)
	}

	protected := rg.Group("/cv")
	protected.Use(authMiddleware())
	protected.Use(requireRolesMiddleware("student", "graduate", "external"))
	protected.Use(middleware.RateLimiterRedis(config.Rdb, "cv_compile", rate.Limit(0.2), 3))
	protected.Use(idempotencyMiddleware())
	{
		protected.POST("/generate", h.Generate)
		protected.POST("/compile", h.Compile)
	}
}
