package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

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

func (jc *JobController) ListJobs(c *gin.Context) {

	// Read pagination parameters.
	page, err := getQueryInt(
		c,
		"page",
		1,
	)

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

	// Call the service.
	result, err := jc.service.ListPublished(
		c.Request.Context(),
		page,
		pageSize,
	)

	if errors.Is(err, services.ErrInvalidPagination) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid pagination parameters",
		})
		return
	}

	if err != nil {
		log.Printf("Failed to retrieve jobs: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to retrieve job listings",
		})
		return
	}

	// Return successful JSON response.
	c.JSON(http.StatusOK, result)
}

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
