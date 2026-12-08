package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
)

func RegisterRoutes(
	router *gin.Engine,
	pageController *controllers.PageController,
	healthController *controllers.HealthController,
	jobController *controllers.JobController,
	authController *controllers.AuthController,
	publicConfigController *controllers.PublicConfigController,
	authenticator *middleware.Authenticator,
) {

	// Public HTML pages.
	router.GET("/", pageController.Home)
	router.GET("/jobs", pageController.Jobs)
	router.GET("/login", pageController.Login)
	router.GET("/register", pageController.Register)

	// Health check.
	router.GET("/health", healthController.Check)

	// Public API routes.
	api := router.Group("/api/v1")

	api.GET("/jobs", jobController.ListJobs)
	api.GET("/public-config", publicConfigController.Get)

	// Protected routes.
	api.GET(
		"/me",
		authenticator.RequireAuthentication(),
		authController.Me,
	)

	//candidate protected routes
	candidateAPI := api.Group("/candidate")

	candidateAPI.Use(
    	authenticator.RequireAuthentication(),
    	middleware.RequireRole("candidate"),
	)

	candidateAPI.GET("/me", authController.Me)
}
