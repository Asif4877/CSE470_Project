package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
)

// RegisterModerationRoutes registers suspicious-job reporting (candidate) and
// job moderation (administrator).
func RegisterModerationRoutes(
	router *gin.Engine,
	auth *middleware.Authenticator,
	mc *controllers.ModerationController,
) {
	router.GET("/admin/reports", mc.ReportsPage)

	candidate := router.Group(
		"/api/v1/candidate",
		auth.RequireAuthentication(),
		middleware.RequireRole("candidate"),
	)

	candidate.POST("/jobs/:jobID/report", mc.SubmitReport)
	candidate.GET("/reports", mc.MyReports)

	admin := router.Group(
		"/api/v1/admin",
		auth.RequireAuthentication(),
		middleware.RequireRole("admin"),
	)

	admin.GET("/reports", mc.ListReports)
	admin.POST("/reports/:reportID/dismiss", mc.Dismiss)
	admin.POST("/reports/:reportID/hide-job", mc.HideJob)
	admin.GET("/jobs/hidden", mc.HiddenJobs)
	admin.POST("/jobs/:jobID/restore", mc.RestoreJob)
	admin.GET("/jobs/:jobID/moderation-history", mc.History)
}
