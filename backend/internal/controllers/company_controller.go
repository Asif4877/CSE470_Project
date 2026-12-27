// MVC layer: CONTROLLER - binds HTTP input, calls CompanyService, returns JSON/HTML.
package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

type CompanyController struct {
	service *services.CompanyService
}

func NewCompanyController(service *services.CompanyService) *CompanyController {
	return &CompanyController{service: service}
}

// ---- pages (views) ----

func (cc *CompanyController) RecruiterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "recruiter-company.html", gin.H{"Title": "Company Profile"})
}

func (cc *CompanyController) AdminPage(c *gin.Context) {
	c.HTML(http.StatusOK, "admin-companies.html", gin.H{"Title": "Company Verification"})
}

// ---- recruiter API ----

// Get: GET /api/v1/recruiter/company ({"data": null} until the company exists)
func (cc *CompanyController) Get(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	company, err := cc.service.Get(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, company)
}

// Create: POST /api/v1/recruiter/company
func (cc *CompanyController) Create(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.CompanyInput
	if !bindJSON(c, &input) {
		return
	}

	company, err := cc.service.Create(c.Request.Context(), userID, input)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusCreated, company)
}

// Update: PUT /api/v1/recruiter/company
func (cc *CompanyController) Update(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.CompanyInput
	if !bindJSON(c, &input) {
		return
	}

	company, err := cc.service.Update(c.Request.Context(), userID, input)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, company)
}

// RequestVerification: POST /api/v1/recruiter/company/verification-request
func (cc *CompanyController) RequestVerification(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var body struct {
		Note string `json:"note"`
	}
	if !bindJSON(c, &body) {
		return
	}

	company, err := cc.service.RequestVerification(c.Request.Context(), userID, body.Note)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusCreated, company)
}

// ---- admin API ----

// AdminList: GET /api/v1/admin/companies?status=&q=&page=&page_size=
func (cc *CompanyController) AdminList(c *gin.Context) {
	result, err := cc.service.ListForAdmin(
		c.Request.Context(),
		c.Query("status"),
		c.Query("q"),
		queryIntDefault(c, "page", 1),
		queryIntDefault(c, "page_size", services.DefaultPageSize),
	)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

// AdminGet: GET /api/v1/admin/companies/:companyID
func (cc *CompanyController) AdminGet(c *gin.Context) {
	detail, err := cc.service.GetForAdmin(c.Request.Context(), c.Param("companyID"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, detail)
}

// AdminDecide: POST /api/v1/admin/companies/:companyID/verification
func (cc *CompanyController) AdminDecide(c *gin.Context) {
	adminID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.VerificationDecisionInput
	if !bindJSON(c, &input) {
		return
	}

	if err := cc.service.Decide(c.Request.Context(), adminID, c.Param("companyID"), input); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "decision recorded"})
}
