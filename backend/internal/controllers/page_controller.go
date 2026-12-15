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

func (pc *PageController) Login(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"Title": "Sign In",
	})
}

func (pc *PageController) Register(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"Title": "Create Account",
	})
}

// CandidateProfile renders the candidate profile page.
func (pc *PageController) CandidateProfile(c *gin.Context) {
	c.HTML(http.StatusOK, "candidate-profile.html", gin.H{
		"Title": "Candidate Profile",
	})
}

// CandidateApplications renders the candidate's application tracker page.
func (pc *PageController) CandidateApplications(c *gin.Context) {

	c.HTML(http.StatusOK, "application-tracker.html", gin.H{
		"Title": "My Applications",
	})
}

// Recommendations renders the candidate's personalized Jobs For You page.
func (pc *PageController) Recommendations(c *gin.Context) {

	c.HTML(http.StatusOK, "recommendations.html", gin.H{
		"Title": "Jobs For You",
	})
}
