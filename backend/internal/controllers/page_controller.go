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
