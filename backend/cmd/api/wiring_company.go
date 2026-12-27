package main

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

// companyModule wires company profiles and admin verification.
func companyModule(d Deps) Module {
	repository := repositories.NewCompanyRepository(d.Pool)
	service := services.NewCompanyService(repository)
	controller := controllers.NewCompanyController(service)

	return Module{
		Name: "company",
		Routes: func(router *gin.Engine, auth *middleware.Authenticator) {
			routes.RegisterCompanyRoutes(router, auth, controller)
		},
	}
}
