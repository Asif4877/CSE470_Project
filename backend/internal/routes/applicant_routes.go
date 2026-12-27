package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
)

// RegisterApplicantRoutes registers recruiter applicant management, the status
// workflow and the analytics dashboard.
func RegisterApplicantRoutes(
	router *gin.Engine,
	auth *middleware.Authenticator,
	rc *controllers.RecruiterApplicationController,
) {
	router.GET("/recruiter/applicants", rc.ApplicantsPage)
	router.GET("/recruiter/analytics", rc.AnalyticsPage)

	api := router.Group(
		"/api/v1/recruiter",
		auth.RequireAuthentication(),
		middleware.RequireRole("recruiter"),
	)

	api.GET("/applications", rc.List)
	// Static segment registered next to the :applicationID routes; Gin handles
	// this combination (static segments win over parameters at the same level).
	api.POST("/applications/bulk-status", rc.BulkChangeStatus)
	api.GET("/applications/:applicationID", rc.Get)
	api.GET("/applications/:applicationID/resume", rc.Resume)
	api.POST("/applications/:applicationID/status", rc.ChangeStatus)
	api.GET("/analytics", rc.Analytics)
}
