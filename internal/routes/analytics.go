package routes

import (
	"orrbi/internal/features/analytics"
	"orrbi/internal/features/staff"

	"github.com/gin-gonic/gin"
)

func AnalyticsRoutes(rg *gin.RouterGroup) {
	h := analytics.NewHandler(analyticsUc)

	staffGroup := rg.Group("/analytics/staff")
	staffGroup.Use(authMiddleware())
	staffGroup.Use(requireRolesMiddleware(staff.RoleAdmin, staff.RoleManager, staff.RoleCoordinator))
	{
		staffGroup.GET("/overview", h.GetStaffOverview)
		staffGroup.GET("/trends", h.GetStaffTrends)
		staffGroup.GET("/skills-gap", h.GetStaffSkillsGap)
		staffGroup.GET("/salaries", h.GetStaffSalaries)
		staffGroup.GET("/geo", h.GetStaffGeo)
	}

	companyGroup := rg.Group("/analytics/company")
	companyGroup.Use(authMiddleware())
	{
		companyGroup.GET("/overview", h.GetCompanyOverview)
		companyGroup.GET("/funnel", h.GetCompanyFunnel)
		companyGroup.GET("/trends", h.GetCompanyTrends)
	}
}
