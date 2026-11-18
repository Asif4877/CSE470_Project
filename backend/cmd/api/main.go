package main

import (
    "log"
    "net/http"

    "github.com/gin-gonic/gin"
)

func main() {
    router := gin.Default()

    // Serve CSS and JavaScript files.
    router.Static("/static", "./web/static")

    // Load the HTML template.
    router.LoadHTMLFiles("./web/templates/pages/home.html")

    // Homepage.
    router.GET("/", func(c *gin.Context) {
        c.HTML(http.StatusOK, "home.html", gin.H{
            "Title": "Recruitment Portal",
        })
    })

    // Health check.
    router.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "status": "success",
        })
    })

    if err := router.Run(":8080"); err != nil {
        log.Fatal(err)
    }
}