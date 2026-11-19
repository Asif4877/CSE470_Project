package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/routes"
)

func main() {

	router := gin.Default()

	// Load HTML templates.
	router.LoadHTMLGlob("./web/templates/pages/*.html")

	// Serve static files.
	router.Static("/static", "./web/static")

	// Register application routes.
	routes.RegisterRoutes(router)

	// Start the HTTP server.
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}

}
