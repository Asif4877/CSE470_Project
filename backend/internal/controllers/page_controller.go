package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PageController struct{}

func NewPageController() *PageController {
	return &PageController{}
}

func (pc *PageController) Home(c *gin.Context) {

	c.HTML(http.StatusOK, "home.html", gin.H{
		"Title": "Recruitment Portal",
	})

}

func (pc *PageController) Jobs(c *gin.Context) {

	c.HTML(http.StatusOK, "jobs.html", gin.H{
		"Title": "Available Jobs",
	})

}
