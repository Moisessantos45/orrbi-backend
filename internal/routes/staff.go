package routes

import (
	"orrbi/features/staff"

	"github.com/gin-gonic/gin"
)

func StaffRoutes(rg *gin.RouterGroup) {
	h := staff.NewHandler(staffUc)

	staffGroup := rg.Group("/staff")
	staffGroup.Use(authMiddleware())
	staffGroup.Use(requireRolesMiddleware(staff.RoleAdmin, staff.RoleManager, staff.RoleCoordinator))
	staffGroup.Use(idempotencyMiddleware())
	{
		staffGroup.GET("/profile", h.GetMyProfile)
		staffGroup.PATCH("/profile", h.UpdateMyProfile)
		staffGroup.POST("/avatar", h.UploadAvatar)
		staffGroup.POST("/companies", h.RegisterCompany)
	}

	adminGroup := rg.Group("/staff")
	adminGroup.Use(authMiddleware())
	adminGroup.Use(requireRolesMiddleware(staff.RoleAdmin, staff.RoleManager))
	adminGroup.Use(idempotencyMiddleware())
	{
		adminGroup.POST("/users", h.RegisterStaff)
		adminGroup.GET("/users", h.ListStaff)
		adminGroup.GET("/users/:id", h.GetStaffByAuthID)
		adminGroup.PATCH("/users/:id/status", h.UpdateUserStatus)
	}
}
