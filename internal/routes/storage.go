package routes

import (
	"orrbi/config"

	"orrbi/internal/features/storage"
	"orrbi/internal/shared/middleware"

	"github.com/gin-gonic/gin"
)

func StorageRoutes(rg *gin.RouterGroup) {
	h := storage.NewStorageHandler(storageUc)

	public := rg.Group("/storage/public")
	{
		public.GET("/:slug", h.GetBySlugPublic)
	}

	protected := rg.Group("/storage")
	protected.Use(middleware.StorageAuthMiddleware(maker, config.Rdb))
	{
		protected.GET("/:slug", h.GetBySlugPrivate)
	}

	mutations := rg.Group("/storage")
	mutations.Use(authMiddleware())
	{
		mutations.DELETE("/:slug", h.DeleteBySlug)
	}
}
