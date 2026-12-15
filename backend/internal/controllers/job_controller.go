package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

type JobController struct {
	service *services.JobService
}

func NewJobController(service *services.JobService) *JobController {
	return &JobController{
		service: service,
	}
}

// -----------------------------------------------------------------------------
// Job search
// -----------------------------------------------------------------------------

func (jc *JobController) ListJobs(c *gin.Context) {

	page, err := getQueryInt(c, "page", 1)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "page must be a valid integer",
		})
		return
	}

	pageSize, err := getQueryInt(
		c,
		"page_size",
		services.DefaultPageSize,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "page_size must be a valid integer",
		})
		return
	}

	deadlineFrom, err := parseDeadlineDate(
		c.Query("deadline_from"),
		false,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "deadline_from must use YYYY-MM-DD format",
		})
		return
	}

	deadlineTo, err := parseDeadlineDate(
		c.Query("deadline_to"),
		true,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "deadline_to must use YYYY-MM-DD format",
		})
		return
	}

	filters := models.JobSearchFilters{
		Keyword:             c.Query("q"),
		Location:            c.Query("location"),
		EmploymentType:      c.Query("employment_type"),
		SkillID:             c.Query("skill_id"),
		DeadlineFrom:        deadlineFrom,
		DeadlineToExclusive: deadlineTo,
	}

	result, err := jc.service.SearchPublished(
		c.Request.Context(),
		filters,
		page,
		pageSize,
	)

	if errors.Is(err, services.ErrInvalidPagination) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid pagination parameters",
		})
		return
	}

	if errors.Is(err, services.ErrInvalidJobSearchFilter) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "one or more search filters are invalid",
		})
		return
	}

	if err != nil {
		log.Printf("Failed to search jobs: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to retrieve job listings",
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// -----------------------------------------------------------------------------
// Saved jobs
// -----------------------------------------------------------------------------

func candidateIDFromContext(c *gin.Context) (string, bool) {

	candidateID := c.GetString("authUserID")

	if candidateID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "authentication required",
		})

		return "", false
	}

	return candidateID, true
}

func (jc *JobController) ListSavedJobs(c *gin.Context) {

	candidateID, ok := candidateIDFromContext(c)

	if !ok {
		return
	}

	jobs, err := jc.service.ListSavedJobs(
		c.Request.Context(),
		candidateID,
	)

	if err != nil {
		log.Printf("Failed to retrieve saved jobs: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to retrieve saved jobs",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": jobs,
	})
}

func (jc *JobController) SaveJob(c *gin.Context) {

	candidateID, ok := candidateIDFromContext(c)

	if !ok {
		return
	}

	jobID := c.Param("jobID")

	created, err := jc.service.SaveJob(
		c.Request.Context(),
		candidateID,
		jobID,
	)

	if errors.Is(err, services.ErrInvalidJobID) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid job ID",
		})
		return
	}

	if errors.Is(err, services.ErrJobUnavailable) {
		c.JSON(http.StatusConflict, gin.H{
			"error": "this job is no longer available to save",
		})
		return
	}

	if err != nil {
		log.Printf("Failed to save job: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to save job",
		})

		return
	}

	status := http.StatusOK
	message := "Job was already saved."

	if created {
		status = http.StatusCreated
		message = "Job saved successfully."
	}

	c.JSON(status, gin.H{
		"message": message,
		"saved":   true,
	})
}

func (jc *JobController) UnsaveJob(c *gin.Context) {

	candidateID, ok := candidateIDFromContext(c)

	if !ok {
		return
	}

	err := jc.service.UnsaveJob(
		c.Request.Context(),
		candidateID,
		c.Param("jobID"),
	)

	if errors.Is(err, services.ErrInvalidJobID) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid job ID",
		})
		return
	}

	if errors.Is(err, services.ErrSavedJobNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "this job is not in your saved jobs",
		})
		return
	}

	if err != nil {
		log.Printf("Failed to remove saved job: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to remove saved job",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Job removed from saved jobs.",
		"saved":   false,
	})
}

// -----------------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------------

func getQueryInt(
	c *gin.Context,
	key string,
	defaultValue int,
) (int, error) {

	value := c.Query(key)

	if value == "" {
		return defaultValue, nil
	}

	return strconv.Atoi(value)
}

// parseDeadlineDate converts a date to a time boundary.
//
// When exclusiveNextDay is false, the selected date starts at midnight.
// When true, the next day at midnight is returned as an exclusive boundary.
func parseDeadlineDate(
	value string,
	exclusiveNextDay bool,
) (*time.Time, error) {

	if value == "" {
		return nil, nil
	}

	parsed, err := time.ParseInLocation(
		"2006-01-02",
		value,
		time.Local,
	)

	if err != nil {
		return nil, err
	}

	if exclusiveNextDay {
		parsed = parsed.AddDate(0, 0, 1)
	}

	return &parsed, nil
}

// ListRecommendations returns personalized job recommendations
// for the authenticated candidate.
//
// The candidate ID is taken from authentication context,
// never from a client-supplied URL parameter.
func (jc *JobController) ListRecommendations(c *gin.Context) {

	candidateID, ok := candidateIDFromContext(c)

	if !ok {
		return
	}

	result, err := jc.service.GetRecommendations(
		c.Request.Context(),
		candidateID,
	)

	if errors.Is(
		err,
		services.ErrInvalidRecommendationCandidateID,
	) {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid candidate account",
		})

		return
	}

	if errors.Is(
		err,
		services.ErrRecommendationRepositoryUnavailable,
	) {

		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "job recommendations are temporarily unavailable",
		})

		return
	}

	if err != nil {

		log.Printf(
			"Failed to generate job recommendations: %v",
			err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to generate job recommendations",
		})

		return
	}

	c.JSON(http.StatusOK, result)
}
