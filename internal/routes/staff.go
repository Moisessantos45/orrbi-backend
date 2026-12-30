package routes

import (
	"orrbi/internal/features/staff"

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

		staffGroup.GET("/companies", h.ListCompanies)
		staffGroup.GET("/companies/:id", h.GetCompanyByID)
		staffGroup.POST("/companies", h.RegisterCompany)
		staffGroup.PATCH("/companies/:id", h.UpdateCompany)
		staffGroup.PATCH("/companies/:id/review", h.ReviewCompany)
		staffGroup.GET("/companies/:id/approval-logs", h.ListCompanyApprovalLogs)

		staffGroup.GET("/candidates", h.ListCandidates)
		staffGroup.GET("/candidates/:id", h.GetCandidateByAuthID)
		staffGroup.PATCH("/candidates/:id/type", h.ChangeCandidateType)

		staffGroup.PATCH("/users/:id/status", h.UpdateUserStatus)
		staffGroup.PATCH("/users/:id/password", h.UpdateUserPassword)
		staffGroup.PATCH("/users/:id/email", h.UpdateUserEmail)
	}

	adminGroup := rg.Group("/staff")
	adminGroup.Use(authMiddleware())
	adminGroup.Use(requireRolesMiddleware(staff.RoleAdmin, staff.RoleManager))
	adminGroup.Use(idempotencyMiddleware())
	{
		adminGroup.POST("/users", h.RegisterStaff)
		adminGroup.GET("/users", h.ListStaff)
		adminGroup.GET("/users/:id", h.GetStaffByAuthID)
		adminGroup.GET("/candidates/:id/type-logs", h.ListCandidateTypeLogs)
		adminGroup.GET("/login-logs", h.ListLoginLogs)
	}
}
