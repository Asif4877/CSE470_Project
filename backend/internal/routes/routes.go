package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
)

func RegisterRoutes(
	router *gin.Engine,
	pageController *controllers.PageController,
	healthController *controllers.HealthController,
	jobController *controllers.JobController,
) {

	// HTML page routes.
	router.GET("/", pageController.Home)
	router.GET("/jobs", pageController.Jobs)

	// Health-check route.
	router.GET("/health", healthController.Check)

	// API routes.
	api := router.Group("/api/v1")

	// Job listing API.
	api.GET("/jobs", jobController.ListJobs)
}
