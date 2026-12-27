package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
)

// RegisterVacancyRoutes registers the recruiter vacancy dashboard, editor and
// lifecycle API.
func RegisterVacancyRoutes(
	router *gin.Engine,
	auth *middleware.Authenticator,
	vc *controllers.VacancyController,
) {
	router.GET("/recruiter/jobs", vc.DashboardPage)
	router.GET("/recruiter/jobs/new", vc.FormPage)
	router.GET("/recruiter/jobs/:jobID/edit", vc.FormPage)

	api := router.Group(
		"/api/v1/recruiter/jobs",
		auth.RequireAuthentication(),
		middleware.RequireRole("recruiter"),
	)

	api.GET("", vc.List)
	api.POST("", vc.Create)
	api.GET("/:jobID", vc.Get)
	api.PUT("/:jobID", vc.Update)
	api.POST("/:jobID/status", vc.ChangeStatus)
	api.GET("/:jobID/screening-questions", vc.GetQuestions)
	api.PUT("/:jobID/screening-questions", vc.ReplaceQuestions)
}
