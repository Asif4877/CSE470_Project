package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/config"
	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/database"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

func main() {

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {

	// 1. Load configuration.
	cfg, err := config.Load()

	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	// 2. Establish PostgreSQL connection.
	pool, err := database.NewPool(
		context.Background(),
		cfg.DatabaseURL,
	)

	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}

	defer pool.Close()

	log.Println("PostgreSQL connection established successfully.")

	// 3. Initialize job repository and service.
	jobRepository := repositories.NewJobRepository(pool)

	jobService := services.NewJobService(jobRepository)

	// 4. Initialize controllers.
	pageController := controllers.NewPageController()

	healthController := controllers.NewHealthController()

	jobController := controllers.NewJobController(jobService)

	authController := controllers.NewAuthController()

	publicConfigController :=
		controllers.NewPublicConfigController(
			cfg.SupabaseURL,
			cfg.SupabasePublishableKey,
		)

	// 5. Initialize authentication middleware.
	authenticator := middleware.NewAuthenticator(
		cfg.SupabaseURL,
		cfg.SupabasePublishableKey,
		pool,
	)

	// 6. Initialize Gin.
	router := gin.Default()

	// 7. Load HTML templates.
	router.LoadHTMLGlob("./web/templates/pages/*.html")

	// 8. Serve static assets.
	router.Static("/static", "./web/static")

	// 9. Register routes.
	routes.RegisterRoutes(
		router,
		pageController,
		healthController,
		jobController,
		authController,
		publicConfigController,
		authenticator,
	)

	// 10. Start the application.
	address := ":" + cfg.Port

	log.Printf("Starting server on %s", address)

	if err := router.Run(address); err != nil {
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}
