package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
)

// RegisterInterviewRoutes registers interview scheduling, booking, notes and
// the video-room page/signalling socket.
func RegisterInterviewRoutes(
	router *gin.Engine,
	auth *middleware.Authenticator,
	ic *controllers.InterviewController,
	sc *controllers.InterviewSignalingController,
) {
	router.GET("/recruiter/interviews", ic.RecruiterPage)
	router.GET("/candidate/interviews", ic.CandidatePage)
	router.GET("/interviews/:interviewID/room", ic.RoomPage)

	recruiter := router.Group("/api/v1/recruiter", auth.RequireAuthentication(), middleware.RequireRole("recruiter"))

	recruiter.POST("/jobs/:jobID/interview-slots", ic.CreateSlots)
	recruiter.GET("/jobs/:jobID/interview-slots", ic.ListSlots)
	recruiter.DELETE("/interview-slots/:slotID", ic.DeleteSlot)
	recruiter.GET("/interviews", ic.RecruiterInterviews)
	recruiter.PUT("/interviews/:interviewID/notes", ic.SaveNotes)
	recruiter.POST("/interviews/:interviewID/cancel", ic.RecruiterCancel)

	candidate := router.Group("/api/v1/candidate", auth.RequireAuthentication(), middleware.RequireRole("candidate"))

	candidate.GET("/interviews", ic.CandidateView)
	candidate.POST("/interviews/book", ic.Book)
	candidate.POST("/interviews/:interviewID/cancel", ic.CandidateCancel)

	shared := router.Group("", auth.RequireAuthentication())

	shared.GET("/api/v1/interviews/:interviewID", ic.RoomInfo)
	shared.GET("/ws/interviews/:interviewID", sc.Connect)
}
