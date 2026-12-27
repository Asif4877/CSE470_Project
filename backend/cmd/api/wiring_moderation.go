package main

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

// moderationModule wires suspicious-job reporting and admin moderation.
func moderationModule(d Deps) Module {
	service := services.NewModerationService(repositories.NewModerationRepository(d.Pool))
	controller := controllers.NewModerationController(service)

	return Module{
		Name: "moderation",
		Routes: func(router *gin.Engine, auth *middleware.Authenticator) {
			routes.RegisterModerationRoutes(router, auth, controller)
		},
	}
}
