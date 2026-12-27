// MVC layer: CONTROLLER - suspicious job reports (candidate) and job
// moderation (administrator). Binds HTTP input; rules live in ModerationService.
package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

type ModerationController struct {
	service *services.ModerationService
}

func NewModerationController(service *services.ModerationService) *ModerationController {
	return &ModerationController{service: service}
}

// ---- page (view) ----

func (mc *ModerationController) ReportsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "admin-reports.html", gin.H{"Title": "Job reports"})
}

// ---- candidate API ----

// SubmitReport: POST /api/v1/candidate/jobs/:jobID/report
func (mc *ModerationController) SubmitReport(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.SubmitJobReportRequest
	if !bindJSON(c, &input) {
		return
	}

	if err := mc.service.SubmitReport(c.Request.Context(), userID, c.Param("jobID"), input); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Thank you. Your report was sent to the administrators."})
}

// MyReports: GET /api/v1/candidate/reports
func (mc *ModerationController) MyReports(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	reports, err := mc.service.MyReports(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, reports)
}

// ---- administrator API ----

// ListReports: GET /api/v1/admin/reports?status=&page=&page_size=
func (mc *ModerationController) ListReports(c *gin.Context) {
	page, err := mc.service.ListReports(
		c.Request.Context(), c.Query("status"),
		queryIntDefault(c, "page", 1), queryIntDefault(c, "page_size", services.DefaultPageSize),
	)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

// Dismiss: POST /api/v1/admin/reports/:reportID/dismiss
func (mc *ModerationController) Dismiss(c *gin.Context) {
	adminID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.DismissReportRequest
	if !bindJSON(c, &input) {
		return
	}

	if err := mc.service.Dismiss(c.Request.Context(), adminID, c.Param("reportID"), input); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Report dismissed."})
}

// HideJob: POST /api/v1/admin/reports/:reportID/hide-job
func (mc *ModerationController) HideJob(c *gin.Context) {
	adminID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.HideJobRequest
	if !bindJSON(c, &input) {
		return
	}

	if err := mc.service.HideJob(c.Request.Context(), adminID, c.Param("reportID"), input); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Vacancy hidden."})
}

// HiddenJobs: GET /api/v1/admin/jobs/hidden
func (mc *ModerationController) HiddenJobs(c *gin.Context) {
	jobs, err := mc.service.HiddenJobs(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, jobs)
}

// RestoreJob: POST /api/v1/admin/jobs/:jobID/restore
func (mc *ModerationController) RestoreJob(c *gin.Context) {
	adminID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.RestoreJobRequest
	if !bindJSON(c, &input) {
		return
	}

	if err := mc.service.RestoreJob(c.Request.Context(), adminID, c.Param("jobID"), input); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Vacancy restored."})
}

// History: GET /api/v1/admin/jobs/:jobID/moderation-history
func (mc *ModerationController) History(c *gin.Context) {
	actions, err := mc.service.History(c.Request.Context(), c.Param("jobID"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, actions)
}
