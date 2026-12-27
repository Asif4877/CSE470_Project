// MVC layer: CONTROLLER - applicant management, status workflow and analytics.
// It binds HTTP input and delegates every rule to the services.
package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

type RecruiterApplicationController struct {
	applications *services.RecruiterApplicationService
	analytics    *services.AnalyticsService
}

func NewRecruiterApplicationController(
	applications *services.RecruiterApplicationService,
	analytics *services.AnalyticsService,
) *RecruiterApplicationController {
	return &RecruiterApplicationController{applications: applications, analytics: analytics}
}

// ---- pages (views) ----

func (rc *RecruiterApplicationController) ApplicantsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "recruiter-applicants.html", gin.H{"Title": "Applicants"})
}

func (rc *RecruiterApplicationController) AnalyticsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "recruiter-analytics.html", gin.H{"Title": "Analytics"})
}

// ---- API ----

// List: GET /api/v1/recruiter/applications
func (rc *RecruiterApplicationController) List(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	page, err := rc.applications.List(c.Request.Context(), userID, models.RecruiterApplicationQuery{
		JobID:         c.Query("job_id"),
		Status:        c.Query("status"),
		SubmittedFrom: c.Query("submitted_from"),
		SubmittedTo:   c.Query("submitted_to"),
		Keyword:       c.Query("q"),
		Sort:          c.Query("sort"),
		Page:          queryIntDefault(c, "page", 1),
		PageSize:      queryIntDefault(c, "page_size", services.DefaultPageSize),
	})
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

// Get: GET /api/v1/recruiter/applications/:applicationID
func (rc *RecruiterApplicationController) Get(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	detail, err := rc.applications.Get(c.Request.Context(), userID, c.Param("applicationID"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, detail)
}

// Resume: GET /api/v1/recruiter/applications/:applicationID/resume
func (rc *RecruiterApplicationController) Resume(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	url, err := rc.applications.ResumeURL(
		c.Request.Context(), userID, authAccessToken(c), c.Param("applicationID"),
	)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, gin.H{"url": url, "expires_in": 300})
}

// ChangeStatus: POST /api/v1/recruiter/applications/:applicationID/status
func (rc *RecruiterApplicationController) ChangeStatus(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.ChangeStatusRequest
	if !bindJSON(c, &input) {
		return
	}

	detail, err := rc.applications.ChangeStatus(c.Request.Context(), userID, c.Param("applicationID"), input)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, detail)
}

// BulkChangeStatus: POST /api/v1/recruiter/applications/bulk-status
func (rc *RecruiterApplicationController) BulkChangeStatus(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.BulkStatusRequest
	if !bindJSON(c, &input) {
		return
	}

	result, err := rc.applications.BulkChangeStatus(c.Request.Context(), userID, input)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, result)
}

// Analytics: GET /api/v1/recruiter/analytics?job_id=
func (rc *RecruiterApplicationController) Analytics(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	result, err := rc.analytics.Get(c.Request.Context(), userID, c.Query("job_id"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, result)
}
