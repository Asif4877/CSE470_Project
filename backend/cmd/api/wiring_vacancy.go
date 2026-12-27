package main

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

// autoCloseInterval is how often expired vacancies are closed.
const autoCloseInterval = time.Minute

// vacancyModule wires vacancy management and the deadline auto-close worker.
func vacancyModule(d Deps) Module {
	repository := repositories.NewVacancyRepository(d.Pool)
	service := services.NewVacancyService(repository, d.RecruiterScope)
	controller := controllers.NewVacancyController(service)

	return Module{
		Name: "vacancy",
		Routes: func(router *gin.Engine, auth *middleware.Authenticator) {
			routes.RegisterVacancyRoutes(router, auth, controller)
		},
		// Background worker: automatically closes published vacancies whose
		// application deadline has been reached. The rule lives in
		// VacancyService.CloseExpired; this is only the ticker loop.
		Background: func(ctx context.Context) {
			closeOnce := func() {
				if _, err := service.CloseExpired(ctx); err != nil && ctx.Err() == nil {
					log.Printf("auto-close worker: %v", err)
				}
			}

			closeOnce()

			ticker := time.NewTicker(autoCloseInterval)
			defer ticker.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					closeOnce()
				}
			}
		},
	}
}
