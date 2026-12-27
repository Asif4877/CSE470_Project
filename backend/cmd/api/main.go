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
	"github.com/Asif4877/CSE470_Project/backend/internal/storage"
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

	// 3. Initialize Job repository and service.
	jobRepository := repositories.NewJobRepository(pool)
	jobService := services.NewJobService(jobRepository)

	// 4. Initialize Candidate repository, Storage and service.
	candidateRepository := repositories.NewCandidateRepository(pool)

	candidateStorage := storage.NewSupabaseStorage(
		cfg.SupabaseURL,
		cfg.SupabasePublishableKey,
	)

	candidateService := services.NewCandidateService(
		candidateRepository,
		candidateStorage,
	)

	// Application repository.
	applicationRepository := repositories.NewApplicationRepository(pool)

	// Application service.
	applicationService := services.NewApplicationService(applicationRepository)

	// Application controller.
	applicationController := controllers.NewApplicationController(applicationService)

	// 5. Initialize controllers.
	pageController := controllers.NewPageController()
	healthController := controllers.NewHealthController()
	jobController := controllers.NewJobController(jobService)

	candidateController := controllers.NewCandidateController(
		candidateService,
	)

	authController := controllers.NewAuthController()

	publicConfigController :=
		controllers.NewPublicConfigController(
			cfg.SupabaseURL,
			cfg.SupabasePublishableKey,
		)

	// 6. Initialize authentication middleware.
	authenticator := middleware.NewAuthenticator(
		cfg.SupabaseURL,
		cfg.SupabasePublishableKey,
		pool,
	)

	// 7. Initialize Gin.
	router := gin.Default()

	// 8. Load HTML templates.
	router.LoadHTMLGlob("./web/templates/pages/*.html")

	// 9. Serve static assets.
	router.Static("/static", "./web/static")

	// 10. Register routes of the original (candidate) features.
	routes.RegisterRoutes(
		router,
		pageController,
		healthController,
		jobController,
		applicationController,
		candidateController,
		authController,
		publicConfigController,
		authenticator,
	)

	// 11. Feature modules: company, vacancies, applicants, moderation,
	// interviews and notifications. Each module wires its own
	// repository -> service -> controller chain.
	membershipRepository := repositories.NewMembershipRepository(pool)

	appCtx, cancelBackground := context.WithCancel(context.Background())
	defer cancelBackground()

	for _, module := range buildModules(Deps{
		Pool:           pool,
		Config:         cfg,
		Storage:        candidateStorage,
		Membership:     membershipRepository,
		RecruiterScope: services.NewRecruiterScope(membershipRepository),
	}) {
		if module.Routes != nil {
			module.Routes(router, authenticator)
		}

		if module.Background != nil {
			go module.Background(appCtx)
		}

		log.Printf("Module loaded: %s", module.Name)
	}

	// 12. Start the application.
	address := ":" + cfg.Port
	log.Printf("Starting server on %s", address)

	if err := router.Run(address); err != nil {
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}
