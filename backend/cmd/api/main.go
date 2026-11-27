package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/config"
	"github.com/Asif4877/CSE470_Project/backend/internal/database"
	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	pool, err := database.NewPool(
		context.Background(),
		cfg.DatabaseURL,
	)

	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}

	defer pool.Close()

	log.Println("PostgreSQL connection established successfully.")

	router := gin.Default()

	router.LoadHTMLGlob("./web/templates/pages/*.html")
	router.Static("/static", "./web/static")

	routes.RegisterRoutes(router)

	address := ":" + cfg.Port

	log.Printf("Starting server on %s", address)

	if err := router.Run(address); err != nil {
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}
