package routes

import (
	"orrbi/internal/features/form"

	"github.com/gin-gonic/gin"
)

func FormRoutes(rg *gin.RouterGroup) {
	h := form.NewHandler(formUc)

	catalogGroup := rg.Group("/forms")
	catalogGroup.Use(authMiddleware())
	{
		catalogGroup.GET("/catalogs", h.GetCatalogs)
	}

	userGroup := rg.Group("/forms")
	userGroup.Use(authMiddleware())
	userGroup.Use(requireRolesMiddleware(form.RoleStudent, form.RoleGraduate, form.RoleExternal, form.RoleCompany))
	userGroup.Use(idempotencyMiddleware())
	{
		userGroup.GET("/me", h.ListMyForms)
		userGroup.GET("/:id", h.GetFormForUser)
		userGroup.POST("/:id/submit", h.SubmitForm)
	}

	coordinatorGroup := rg.Group("/staff/forms")
	coordinatorGroup.Use(authMiddleware())
	coordinatorGroup.Use(requireRolesMiddleware(form.RoleCoordinator))
	coordinatorGroup.Use(idempotencyMiddleware())
	{
		coordinatorGroup.POST("", h.CreateForm)
	}

	staffGroup := rg.Group("/staff/forms")
	staffGroup.Use(authMiddleware())
	staffGroup.Use(requireRolesMiddleware(form.RoleAdmin, form.RoleManager, form.RoleCoordinator))
	staffGroup.Use(idempotencyMiddleware())
	{
		staffGroup.GET("", h.ListStaffForms)
		staffGroup.GET("/:id", h.GetStaffFormByID)
		staffGroup.PATCH("/:id", h.UpdateForm)
		staffGroup.PATCH("/:id/status", h.UpdateFormStatus)
		staffGroup.POST("/:id/assign", h.AssignForm)
		staffGroup.GET("/:id/submissions", h.ListFormSubmissions)
		staffGroup.GET("/:id/analytics", h.GetFormAnalytics)
	}
}
