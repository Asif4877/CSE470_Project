package controllers

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

type ApplicationController struct {
	service *services.ApplicationService
}

func NewApplicationController(
	service *services.ApplicationService,
) *ApplicationController {

	return &ApplicationController{
		service: service,
	}
}

// ------------------------------------------------------------
// GET SCREENING QUESTIONS
// ------------------------------------------------------------

func (ac *ApplicationController) GetScreeningQuestions(
	c *gin.Context,
) {

	jobID := c.Param("jobID")

	questions, err := ac.service.GetScreeningQuestions(
		c.Request.Context(),
		jobID,
	)

	if errors.Is(err, services.ErrInvalidApplicationID) {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid job ID",
		})

		return
	}

	if errors.Is(err, services.ErrJobNotAcceptingApplications) {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "this job is not currently accepting applications",
		})

		return
	}

	if err != nil {

		log.Printf(
			"Failed to retrieve screening questions: %v",
			err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to retrieve screening questions",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": questions,
	})
}

// ------------------------------------------------------------
// SUBMIT APPLICATION
// ------------------------------------------------------------

func (ac *ApplicationController) SubmitApplication(
	c *gin.Context,
) {

	// Get the candidate ID from the verified authentication
	// context. Never accept candidate_id from the browser.

	candidateID, ok := candidateIDFromContext(c)

	if !ok {
		return
	}

	jobID := c.Param("jobID")

	var request models.SubmitApplicationRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid application request body",
		})

		return
	}

	result, err := ac.service.SubmitApplication(
		c.Request.Context(),
		candidateID,
		jobID,
		request,
	)

	// Invalid identifiers or request data.

	if errors.Is(err, services.ErrInvalidApplicationID) {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid job or candidate ID",
		})

		return
	}

	if errors.Is(err, services.ErrInvalidApplicationRequest) {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid application details",
		})

		return
	}

	// Required screening answers.

	if errors.Is(err, services.ErrMissingRequiredAnswers) {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "please answer all required screening questions",
		})

		return
	}

	// Invalid answer formats or invalid choices.

	if errors.Is(err, services.ErrInvalidScreeningAnswer) {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "one or more screening answers are invalid",
		})

		return
	}

	// Résumé ownership and availability.

	if errors.Is(err, services.ErrResumeUnavailable) {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "the selected resume is unavailable; choose an active resume belonging to your account",
		})

		return
	}

	// Job availability.

	if errors.Is(err, services.ErrJobNotAcceptingApplications) {

		c.JSON(http.StatusConflict, gin.H{
			"error": "this job is closed, expired, hidden, or otherwise not accepting applications",
		})

		return
	}

	// Duplicate application.

	if errors.Is(err, services.ErrAlreadyApplied) {

		c.JSON(http.StatusConflict, gin.H{
			"error": "you have already applied for this job",
		})

		return
	}

	// Unexpected internal errors.

	if err != nil {

		log.Printf(
			"Failed to submit application: %v",
			err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to submit your application; please try again later",
		})

		return
	}

	// Successful submission.

	c.JSON(http.StatusCreated, gin.H{
		"message": "Your application has been submitted successfully.",
		"data":    result,
	})
}

// ------------------------------------------------------------
// LIST THE CANDIDATE'S APPLICATIONS
// ------------------------------------------------------------

func (ac *ApplicationController) ListCandidateApplications(
	c *gin.Context,
) {

	// Retrieve the authenticated candidate ID from Gin context.
	//
	// This helper already exists in job_controller.go.
	// Do not define it again.

	candidateID, ok := candidateIDFromContext(c)

	if !ok {
		return
	}

	applications, err := ac.service.ListCandidateApplications(
		c.Request.Context(),
		candidateID,
	)

	// Invalid candidate identifier.

	if errors.Is(err, services.ErrInvalidApplicationID) {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid candidate ID",
		})

		return
	}

	// Unexpected database or service error.

	if err != nil {

		log.Printf(
			"Failed to retrieve candidate applications: %v",
			err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to retrieve your applications",
		})

		return
	}

	// Successful response.

	c.JSON(http.StatusOK, gin.H{
		"data": applications,
	})
}
