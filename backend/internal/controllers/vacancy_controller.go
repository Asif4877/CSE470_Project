// MVC layer: CONTROLLER - binds HTTP input, calls VacancyService, returns JSON/HTML.
package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

type VacancyController struct {
	service *services.VacancyService
}

func NewVacancyController(service *services.VacancyService) *VacancyController {
	return &VacancyController{service: service}
}

// ---- pages (views) ----

func (vc *VacancyController) DashboardPage(c *gin.Context) {
	c.HTML(http.StatusOK, "recruiter-jobs.html", gin.H{"Title": "Vacancies"})
}

func (vc *VacancyController) FormPage(c *gin.Context) {
	c.HTML(http.StatusOK, "recruiter-job-form.html", gin.H{"Title": "Vacancy", "JobID": c.Param("jobID")})
}

// ---- API ----

// List: GET /api/v1/recruiter/jobs?status=&q=&deadline_from=&deadline_to=&page=&page_size=
func (vc *VacancyController) List(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	result, err := vc.service.List(
		c.Request.Context(), userID,
		c.Query("status"), c.Query("q"), c.Query("deadline_from"), c.Query("deadline_to"),
		queryIntDefault(c, "page", 1),
		queryIntDefault(c, "page_size", services.DefaultPageSize),
	)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// Get: GET /api/v1/recruiter/jobs/:jobID
func (vc *VacancyController) Get(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	vacancy, err := vc.service.Get(c.Request.Context(), userID, c.Param("jobID"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, vacancy)
}

// Create: POST /api/v1/recruiter/jobs
func (vc *VacancyController) Create(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.VacancyInput
	if !bindJSON(c, &input) {
		return
	}

	vacancy, err := vc.service.Create(c.Request.Context(), userID, input)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusCreated, vacancy)
}

// Update: PUT /api/v1/recruiter/jobs/:jobID
func (vc *VacancyController) Update(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.VacancyInput
	if !bindJSON(c, &input) {
		return
	}

	vacancy, err := vc.service.Update(c.Request.Context(), userID, c.Param("jobID"), input)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, vacancy)
}

// ChangeStatus: POST /api/v1/recruiter/jobs/:jobID/status
func (vc *VacancyController) ChangeStatus(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.VacancyStatusRequest
	if !bindJSON(c, &input) {
		return
	}

	vacancy, err := vc.service.ChangeStatus(c.Request.Context(), userID, c.Param("jobID"), input.Status)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, vacancy)
}

// GetQuestions: GET /api/v1/recruiter/jobs/:jobID/screening-questions
func (vc *VacancyController) GetQuestions(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	questions, err := vc.service.GetQuestions(c.Request.Context(), userID, c.Param("jobID"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, questions)
}

// ReplaceQuestions: PUT /api/v1/recruiter/jobs/:jobID/screening-questions
func (vc *VacancyController) ReplaceQuestions(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.VacancyScreeningQuestionsRequest
	if !bindJSON(c, &input) {
		return
	}

	questions, err := vc.service.ReplaceQuestions(c.Request.Context(), userID, c.Param("jobID"), input.Questions)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, questions)
}
