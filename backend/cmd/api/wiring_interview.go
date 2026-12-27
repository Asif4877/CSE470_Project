package main

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
	"github.com/Asif4877/CSE470_Project/backend/internal/realtime"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

// interviewModule wires interview scheduling and the WebRTC signalling hub.
func interviewModule(d Deps) Module {
	service := services.NewInterviewService(repositories.NewInterviewRepository(d.Pool), d.RecruiterScope)
	controller := controllers.NewInterviewController(service)
	signaling := controllers.NewInterviewSignalingController(service, realtime.NewHub())

	return Module{
		Name: "interview",
		Routes: func(router *gin.Engine, auth *middleware.Authenticator) {
			routes.RegisterInterviewRoutes(router, auth, controller, signaling)
		},
	}
}
