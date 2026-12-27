package main

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

// applicantModule wires applicant management, the status workflow and analytics.
func applicantModule(d Deps) Module {
	applications := services.NewRecruiterApplicationService(
		repositories.NewRecruiterApplicationRepository(d.Pool), d.RecruiterScope, d.Storage,
	)
	analytics := services.NewAnalyticsService(
		repositories.NewAnalyticsRepository(d.Pool), d.RecruiterScope,
	)
	controller := controllers.NewRecruiterApplicationController(applications, analytics)

	return Module{
		Name: "applicant",
		Routes: func(router *gin.Engine, auth *middleware.Authenticator) {
			routes.RegisterApplicantRoutes(router, auth, controller)
		},
	}
}
