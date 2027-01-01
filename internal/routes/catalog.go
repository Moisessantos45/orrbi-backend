package routes

import (
	"orrbi/internal/features/catalog"
	"orrbi/internal/features/staff"

	"github.com/gin-gonic/gin"
)

func CatalogRoutes(rg *gin.RouterGroup) {
	h := catalog.NewHandler(catalogUc)

	public := rg.Group("/catalogs")
	public.Use(optionalAuthMiddleware(), optionalRoleMiddleware())
	{
		public.GET("/countries", h.ListCountries)
		public.GET("/states", h.ListStates)
		public.GET("/cities", h.ListCities)
		public.GET("/campuses", h.ListCampuses)
		public.GET("/faculties", h.ListFaculties)
		public.GET("/careers", h.ListCareers)
		public.GET("/positions", h.ListPositions)
		public.GET("/languages", h.ListLanguages)
		public.GET("/skills", h.ListSkills)
		public.GET("/job-modalities", h.ListJobModalities)
		public.GET("/job-types", h.ListJobTypes)
	}

	admin := rg.Group("/catalogs")
	admin.Use(authMiddleware())
	admin.Use(requireRolesMiddleware(staff.RoleAdmin, staff.RoleManager))
	admin.Use(idempotencyMiddleware())
	{
		admin.POST("/countries", h.CreateCountry)
		admin.PATCH("/countries/:id", h.UpdateCountry)
		admin.PATCH("/countries/:id/status", h.SetCountryActive)

		admin.POST("/states", h.CreateState)
		admin.PATCH("/states/:id", h.UpdateState)
		admin.PATCH("/states/:id/status", h.SetStateActive)

		admin.POST("/cities", h.CreateCity)
		admin.PATCH("/cities/:id", h.UpdateCity)
		admin.PATCH("/cities/:id/status", h.SetCityActive)

		admin.POST("/campuses", h.CreateCampus)
		admin.PATCH("/campuses/:id", h.UpdateCampus)
		admin.PATCH("/campuses/:id/status", h.SetCampusActive)

		admin.POST("/faculties", h.CreateFaculty)
		admin.PATCH("/faculties/:id", h.UpdateFaculty)
		admin.PATCH("/faculties/:id/status", h.SetFacultyActive)

		admin.POST("/careers", h.CreateCareer)
		admin.PATCH("/careers/:id", h.UpdateCareer)
		admin.PATCH("/careers/:id/status", h.SetCareerActive)

		admin.POST("/positions", h.CreatePosition)
		admin.PATCH("/positions/:id", h.UpdatePosition)
		admin.PATCH("/positions/:id/status", h.SetPositionActive)

		admin.POST("/languages", h.CreateLanguage)
		admin.PATCH("/languages/:id", h.UpdateLanguage)
		admin.PATCH("/languages/:id/status", h.SetLanguageActive)

		admin.POST("/skills", h.CreateSkill)
		admin.PATCH("/skills/:id", h.UpdateSkill)
		admin.PATCH("/skills/:id/status", h.SetSkillActive)
	}
}
