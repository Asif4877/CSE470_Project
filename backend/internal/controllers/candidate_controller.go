package controllers

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

const maxResumeRequestSize = 10*1024*1024 + 1024*1024

type CandidateController struct {
	service *services.CandidateService
}

func NewCandidateController(
	service *services.CandidateService,
) *CandidateController {
	return &CandidateController{
		service: service,
	}
}

// -----------------------------------------------------------------------------
// Common helpers
// -----------------------------------------------------------------------------

func candidateIdentity(c *gin.Context) (string, string, bool) {
	candidateID := c.GetString("authUserID")
	accessToken := c.GetString("authAccessToken")

	if candidateID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication is required.",
		})
		return "", "", false
	}

	if accessToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Your authenticated session is unavailable. Please sign in again.",
		})
		return "", "", false
	}

	return candidateID, accessToken, true
}

func candidateIDOnly(c *gin.Context) (string, bool) {
	candidateID := c.GetString("authUserID")

	if candidateID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication is required.",
		})
		return "", false
	}

	return candidateID, true
}

func candidateError(c *gin.Context, err error) {
	var validationErr *services.ValidationError

	switch {
	case errors.As(err, &validationErr):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": validationErr.Error(),
		})

	case errors.Is(err, pgx.ErrNoRows):
		c.JSON(http.StatusNotFound, gin.H{
			"error": "The requested record was not found.",
		})

	default:
		// Avoid returning internal SQL, configuration, or Storage details
		// to the browser.
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "The operation could not be completed. Please try again.",
		})
	}
}

func bindCandidateJSON(c *gin.Context, destination any) bool {
	if err := c.ShouldBindJSON(destination); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON request body.",
		})
		return false
	}

	return true
}

// -----------------------------------------------------------------------------
// Public lookup endpoints
// -----------------------------------------------------------------------------

func (cc *CandidateController) ListDepartments(c *gin.Context) {
	departments, err := cc.service.ListDepartments(c.Request.Context())
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": departments,
	})
}

func (cc *CandidateController) ListSkills(c *gin.Context) {
	search := c.Query("q")

	limit := 30
	if rawLimit := c.Query("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid skill search limit.",
			})
			return
		}
		limit = parsed
	}

	skills, err := cc.service.ListSkills(
		c.Request.Context(),
		search,
		limit,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": skills,
	})
}

// -----------------------------------------------------------------------------
// Candidate profile
// -----------------------------------------------------------------------------

func (cc *CandidateController) GetProfile(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	profile, err := cc.service.GetProfile(
		c.Request.Context(),
		candidateID,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": profile,
	})
}

func (cc *CandidateController) UpdateProfile(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	var input models.CandidateProfileInput
	if !bindCandidateJSON(c, &input) {
		return
	}

	profile, err := cc.service.UpdateProfile(
		c.Request.Context(),
		candidateID,
		input,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Candidate profile updated successfully.",
		"data":    profile,
	})
}

// -----------------------------------------------------------------------------
// Education
// -----------------------------------------------------------------------------

func (cc *CandidateController) ListEducation(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	items, err := cc.service.ListEducation(
		c.Request.Context(),
		candidateID,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": items,
	})
}

func (cc *CandidateController) CreateEducation(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	var input models.EducationInput
	if !bindCandidateJSON(c, &input) {
		return
	}

	item, err := cc.service.CreateEducation(
		c.Request.Context(),
		candidateID,
		input,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Education record created successfully.",
		"data":    item,
	})
}

func (cc *CandidateController) UpdateEducation(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	var input models.EducationInput
	if !bindCandidateJSON(c, &input) {
		return
	}

	item, err := cc.service.UpdateEducation(
		c.Request.Context(),
		candidateID,
		c.Param("id"),
		input,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Education record updated successfully.",
		"data":    item,
	})
}

func (cc *CandidateController) DeleteEducation(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	err := cc.service.DeleteEducation(
		c.Request.Context(),
		candidateID,
		c.Param("id"),
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Education record deleted successfully.",
	})
}

// -----------------------------------------------------------------------------
// Experience
// -----------------------------------------------------------------------------

func (cc *CandidateController) ListExperience(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	items, err := cc.service.ListExperience(
		c.Request.Context(),
		candidateID,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": items,
	})
}

func (cc *CandidateController) CreateExperience(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	var input models.ExperienceInput
	if !bindCandidateJSON(c, &input) {
		return
	}

	item, err := cc.service.CreateExperience(
		c.Request.Context(),
		candidateID,
		input,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Experience record created successfully.",
		"data":    item,
	})
}

func (cc *CandidateController) UpdateExperience(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	var input models.ExperienceInput
	if !bindCandidateJSON(c, &input) {
		return
	}

	item, err := cc.service.UpdateExperience(
		c.Request.Context(),
		candidateID,
		c.Param("id"),
		input,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Experience record updated successfully.",
		"data":    item,
	})
}

func (cc *CandidateController) DeleteExperience(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	err := cc.service.DeleteExperience(
		c.Request.Context(),
		candidateID,
		c.Param("id"),
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Experience record deleted successfully.",
	})
}

// -----------------------------------------------------------------------------
// Candidate skills
// -----------------------------------------------------------------------------

func (cc *CandidateController) ListCandidateSkills(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	items, err := cc.service.ListCandidateSkills(
		c.Request.Context(),
		candidateID,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": items,
	})
}

func (cc *CandidateController) AddCandidateSkill(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	var input models.CandidateSkillInput
	if !bindCandidateJSON(c, &input) {
		return
	}

	if err := cc.service.AddCandidateSkill(
		c.Request.Context(),
		candidateID,
		input,
	); err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Skill added to candidate profile successfully.",
	})
}

func (cc *CandidateController) DeleteCandidateSkill(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	err := cc.service.DeleteCandidateSkill(
		c.Request.Context(),
		candidateID,
		c.Param("skillID"),
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Skill removed from candidate profile successfully.",
	})
}

// -----------------------------------------------------------------------------
// Portfolio links
// -----------------------------------------------------------------------------

func (cc *CandidateController) ListPortfolioLinks(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	items, err := cc.service.ListPortfolioLinks(
		c.Request.Context(),
		candidateID,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": items,
	})
}

func (cc *CandidateController) CreatePortfolioLink(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	var input models.PortfolioLinkInput
	if !bindCandidateJSON(c, &input) {
		return
	}

	item, err := cc.service.CreatePortfolioLink(
		c.Request.Context(),
		candidateID,
		input,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Portfolio link created successfully.",
		"data":    item,
	})
}

func (cc *CandidateController) UpdatePortfolioLink(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	var input models.PortfolioLinkInput
	if !bindCandidateJSON(c, &input) {
		return
	}

	item, err := cc.service.UpdatePortfolioLink(
		c.Request.Context(),
		candidateID,
		c.Param("id"),
		input,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolio link updated successfully.",
		"data":    item,
	})
}

func (cc *CandidateController) DeletePortfolioLink(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	err := cc.service.DeletePortfolioLink(
		c.Request.Context(),
		candidateID,
		c.Param("id"),
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolio link deleted successfully.",
	})
}

// -----------------------------------------------------------------------------
// Résumés
// -----------------------------------------------------------------------------

func readResumeUpload(c *gin.Context) (string, string, []byte, error) {
	// Permit a small amount of multipart overhead in addition to the file size.
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxResumeRequestSize,
	)

	fileHeader, err := c.FormFile("resume")
	if err != nil {
		return "", "", nil, errors.New("select a résumé file using the resume field")
	}

	if fileHeader.Size <= 0 {
		return "", "", nil, errors.New("the selected résumé file is empty")
	}

	if fileHeader.Size > 10*1024*1024 {
		return "", "", nil, errors.New("the résumé file must not exceed 10 MiB")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return "", "", nil, errors.New("could not open the uploaded résumé")
	}
	defer file.Close()

	fileData, err := io.ReadAll(
		io.LimitReader(file, 10*1024*1024+1),
	)
	if err != nil {
		return "", "", nil, errors.New("could not read the uploaded résumé")
	}

	if len(fileData) > 10*1024*1024 {
		return "", "", nil, errors.New("the résumé file must not exceed 10 MiB")
	}

	contentType := fileHeader.Header.Get("Content-Type")

	return fileHeader.Filename, contentType, fileData, nil
}

func (cc *CandidateController) ListResumes(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	items, err := cc.service.ListResumes(
		c.Request.Context(),
		candidateID,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": items,
	})
}

func (cc *CandidateController) UploadResume(c *gin.Context) {
	candidateID, accessToken, ok := candidateIdentity(c)
	if !ok {
		return
	}

	filename, contentType, fileData, err := readResumeUpload(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	record, err := cc.service.UploadResume(
		c.Request.Context(),
		candidateID,
		accessToken,
		filename,
		contentType,
		fileData,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Résumé uploaded successfully.",
		"data":    record,
	})
}

func (cc *CandidateController) ReplaceResume(c *gin.Context) {
	candidateID, accessToken, ok := candidateIdentity(c)
	if !ok {
		return
	}

	filename, contentType, fileData, err := readResumeUpload(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	record, err := cc.service.ReplaceResume(
		c.Request.Context(),
		candidateID,
		accessToken,
		c.Param("id"),
		filename,
		contentType,
		fileData,
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Résumé replaced successfully.",
		"data":    record,
	})
}

func (cc *CandidateController) SetDefaultResume(c *gin.Context) {
	candidateID, ok := candidateIDOnly(c)
	if !ok {
		return
	}

	err := cc.service.SetDefaultResume(
		c.Request.Context(),
		candidateID,
		c.Param("id"),
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Default résumé updated successfully.",
	})
}

func (cc *CandidateController) GetResumeDownloadURL(c *gin.Context) {
	candidateID, accessToken, ok := candidateIdentity(c)
	if !ok {
		return
	}

	signedURL, err := cc.service.GetResumeDownloadURL(
		c.Request.Context(),
		candidateID,
		accessToken,
		c.Param("id"),
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"url": signedURL,
		},
	})
}

func (cc *CandidateController) DeleteResume(c *gin.Context) {
	candidateID, accessToken, ok := candidateIdentity(c)
	if !ok {
		return
	}

	err := cc.service.DeleteResume(
		c.Request.Context(),
		candidateID,
		accessToken,
		c.Param("id"),
	)
	if err != nil {
		candidateError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Résumé archived successfully.",
	})
}
