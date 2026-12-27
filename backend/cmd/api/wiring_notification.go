package main

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

// notificationModule wires the in-app notification center (all roles).
func notificationModule(d Deps) Module {
	repository := repositories.NewNotificationRepository(d.Pool)
	service := services.NewNotificationService(repository)
	controller := controllers.NewNotificationController(service)

	return Module{
		Name: "notifications",
		Routes: func(router *gin.Engine, auth *middleware.Authenticator) {
			routes.RegisterNotificationRoutes(router, auth, controller)
		},
	}
}
