// MVC layer: CONTROLLER - interview slots, booking, notes and the room info.
// Binds HTTP input; every rule lives in InterviewService.
package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

type InterviewController struct {
	service *services.InterviewService
}

func NewInterviewController(service *services.InterviewService) *InterviewController {
	return &InterviewController{service: service}
}

// ---- pages (views) ----

func (ic *InterviewController) RecruiterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "recruiter-interviews.html", gin.H{"Title": "Interviews"})
}

func (ic *InterviewController) CandidatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "candidate-interviews.html", gin.H{"Title": "My interviews"})
}

func (ic *InterviewController) RoomPage(c *gin.Context) {
	c.HTML(http.StatusOK, "interview-room.html", gin.H{"Title": "Video interview", "InterviewID": c.Param("interviewID")})
}

// ---- recruiter API ----

func (ic *InterviewController) CreateSlots(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.CreateSlotsRequest
	if !bindJSON(c, &input) {
		return
	}

	if err := ic.service.CreateSlots(c.Request.Context(), userID, c.Param("jobID"), input); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Interview slots offered."})
}

func (ic *InterviewController) ListSlots(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	slots, err := ic.service.ListSlots(c.Request.Context(), userID, c.Param("jobID"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, slots)
}

func (ic *InterviewController) DeleteSlot(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	if err := ic.service.DeleteSlot(c.Request.Context(), userID, c.Param("slotID")); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Slot removed."})
}

func (ic *InterviewController) RecruiterInterviews(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	items, err := ic.service.RecruiterInterviews(c.Request.Context(), userID, c.Query("status"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, items)
}

func (ic *InterviewController) SaveNotes(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.InterviewNotesRequest
	if !bindJSON(c, &input) {
		return
	}

	if err := ic.service.SaveNotes(c.Request.Context(), userID, c.Param("interviewID"), input); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Interview notes saved."})
}

func (ic *InterviewController) RecruiterCancel(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	if err := ic.service.RecruiterCancel(c.Request.Context(), userID, c.Param("interviewID")); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Interview cancelled."})
}

// ---- candidate API ----

func (ic *InterviewController) CandidateView(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	view, err := ic.service.CandidateView(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, view)
}

func (ic *InterviewController) Book(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input models.BookSlotRequest
	if !bindJSON(c, &input) {
		return
	}

	id, err := ic.service.Book(c.Request.Context(), userID, input)
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusCreated, gin.H{"interview_id": id})
}

func (ic *InterviewController) CandidateCancel(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	if err := ic.service.CandidateCancel(c.Request.Context(), userID, c.Param("interviewID")); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Interview cancelled."})
}

// ---- shared API ----

// RoomInfo: GET /api/v1/interviews/:interviewID (candidate or recruiter of it)
func (ic *InterviewController) RoomInfo(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	info, err := ic.service.RoomInfo(c.Request.Context(), userID, c.Param("interviewID"))
	if err != nil {
		respondError(c, err)
		return
	}

	respondData(c, http.StatusOK, info)
}
