package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
)

func RegisterRoutes(
	router *gin.Engine,
	pageController *controllers.PageController,
	healthController *controllers.HealthController,
	jobController *controllers.JobController,
	applicationController *controllers.ApplicationController,
	candidateController *controllers.CandidateController,
	authController *controllers.AuthController,
	publicConfigController *controllers.PublicConfigController,
	authenticator *middleware.Authenticator,
) {

	// Public HTML pages.
	router.GET("/", pageController.Home)
	router.GET("/jobs", pageController.Jobs)
	router.GET("/login", pageController.Login)
	router.GET("/register", pageController.Register)
	router.GET("/candidate/profile", pageController.CandidateProfile)

	router.GET(
		"/candidate/recommendations",
		pageController.Recommendations,
	)

	router.GET(
		"/candidate/applications",
		pageController.CandidateApplications,
	)

	// Health check.
	router.GET("/health", healthController.Check)

	// Public API routes.
	api := router.Group("/api/v1")

	api.GET("/jobs", jobController.ListJobs)

	api.GET(
		"/jobs/:jobID/screening-questions",
		applicationController.GetScreeningQuestions,
	)

	api.GET("/public-config", publicConfigController.Get)

	// Public reference data for candidate forms.
	api.GET("/departments", candidateController.ListDepartments)
	api.GET("/skills", candidateController.ListSkills)

	// General protected route.
	api.GET(
		"/me",
		authenticator.RequireAuthentication(),
		authController.Me,
	)

	// Protected Candidate API.
	candidateAPI := api.Group("/candidate")

	candidateAPI.Use(
		authenticator.RequireAuthentication(),
		middleware.RequireRole("candidate"),
	)

	candidateAPI.GET("/me", authController.Me)

	// Personalized Jobs For You recommendations.
	candidateAPI.GET(
		"/recommendations",
		jobController.ListRecommendations,
	)

	// Applications.

	// Retrieve the authenticated candidate's applications and status history.
	candidateAPI.GET(
		"/applications",
		applicationController.ListCandidateApplications,
	)

	// Submit an application to a job.
	candidateAPI.POST(
		"/jobs/:jobID/applications",
		applicationController.SubmitApplication,
	)

	// Saved jobs.
	candidateAPI.GET(
		"/saved-jobs",
		jobController.ListSavedJobs,
	)

	candidateAPI.POST(
		"/saved-jobs/:jobID",
		jobController.SaveJob,
	)

	candidateAPI.DELETE(
		"/saved-jobs/:jobID",
		jobController.UnsaveJob,
	)

	// Candidate profile.
	candidateAPI.GET("/profile", candidateController.GetProfile)
	candidateAPI.PUT("/profile", candidateController.UpdateProfile)

	// Education.
	candidateAPI.GET("/education", candidateController.ListEducation)
	candidateAPI.POST("/education", candidateController.CreateEducation)
	candidateAPI.PUT("/education/:id", candidateController.UpdateEducation)
	candidateAPI.DELETE("/education/:id", candidateController.DeleteEducation)

	// Experience.
	candidateAPI.GET("/experience", candidateController.ListExperience)
	candidateAPI.POST("/experience", candidateController.CreateExperience)
	candidateAPI.PUT("/experience/:id", candidateController.UpdateExperience)
	candidateAPI.DELETE("/experience/:id", candidateController.DeleteExperience)

	// Skills.
	candidateAPI.GET("/skills", candidateController.ListCandidateSkills)
	candidateAPI.POST("/skills", candidateController.AddCandidateSkill)
	candidateAPI.DELETE("/skills/:skillID", candidateController.DeleteCandidateSkill)

	// Portfolio links.
	candidateAPI.GET("/portfolio", candidateController.ListPortfolioLinks)
	candidateAPI.POST("/portfolio", candidateController.CreatePortfolioLink)
	candidateAPI.PUT("/portfolio/:id", candidateController.UpdatePortfolioLink)
	candidateAPI.DELETE("/portfolio/:id", candidateController.DeletePortfolioLink)

	// Résumés.
	candidateAPI.GET("/resumes", candidateController.ListResumes)
	candidateAPI.POST("/resumes", candidateController.UploadResume)
	candidateAPI.POST("/resumes/:id/replace", candidateController.ReplaceResume)
	candidateAPI.POST("/resumes/:id/default", candidateController.SetDefaultResume)
	candidateAPI.GET("/resumes/:id/download", candidateController.GetResumeDownloadURL)
	candidateAPI.DELETE("/resumes/:id", candidateController.DeleteResume)
}
