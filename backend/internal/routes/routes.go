package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
)

func RegisterRoutes(router *gin.Engine) {

	pageController := controllers.NewPageController()
	healthController := controllers.NewHealthController()

	// Page routes
	router.GET("/", pageController.Home)

	// Health-check route
	router.GET("/health", healthController.Check)

}
