package models

import "time"

// MODEL layer - interview scheduling, booking and video-room data shapes.

const (
	InterviewModeVideo  = "video"
	VideoProviderWebRTC = "webrtc"
)

// SlotTime is one proposed interview time.
type SlotTime struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

// CreateSlotsRequest offers one or more interview times for a vacancy.
type CreateSlotsRequest struct {
	Slots        []SlotTime `json:"slots"`
	Mode         string     `json:"mode"`
	Instructions string     `json:"instructions"`
}

// InterviewSlot is an offered time with its booking state (recruiter view).
type InterviewSlot struct {
	ID            string    `json:"id"`
	JobID         string    `json:"job_id"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	Mode          string    `json:"mode"`
	Instructions  string    `json:"instructions"`
	State         string    `json:"state"` // open | booked | cancelled
	InterviewID   string    `json:"interview_id"`
	CandidateName string    `json:"candidate_name"`
}

// RecruiterInterview is a booked interview in the recruiter's list.
type RecruiterInterview struct {
	ID             string     `json:"id"`
	JobID          string     `json:"job_id"`
	JobTitle       string     `json:"job_title"`
	ApplicationID  string     `json:"application_id"`
	CandidateName  string     `json:"candidate_name"`
	CandidateEmail string     `json:"candidate_email"`
	StartsAt       time.Time  `json:"starts_at"`
	EndsAt         time.Time  `json:"ends_at"`
	Mode           string     `json:"mode"`
	Instructions   string     `json:"instructions"`
	Status         string     `json:"status"`
	Notes          string     `json:"notes"`
	Outcome        string     `json:"outcome"`
	CompletedAt    *time.Time `json:"completed_at"`
	VideoProvider  string     `json:"video_provider"`
	CanJoin        bool       `json:"can_join"`
}

// CandidateInterview is a booked interview in the candidate's list.
type CandidateInterview struct {
	ID            string    `json:"id"`
	JobTitle      string    `json:"job_title"`
	CompanyName   string    `json:"company_name"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	Mode          string    `json:"mode"`
	Instructions  string    `json:"instructions"`
	Status        string    `json:"status"`
	VideoProvider string    `json:"video_provider"`
	CanJoin       bool      `json:"can_join"`
}

// OfferedSlot is a slot a shortlisted candidate may choose.
type OfferedSlot struct {
	ID           string    `json:"id"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
	Mode         string    `json:"mode"`
	Instructions string    `json:"instructions"`
}

// InterviewOffer groups the open slots offered for one shortlisted application.
type InterviewOffer struct {
	ApplicationID string        `json:"application_id"`
	JobID         string        `json:"job_id"`
	JobTitle      string        `json:"job_title"`
	CompanyName   string        `json:"company_name"`
	Slots         []OfferedSlot `json:"slots"`
}

// CandidateInterviewsView is the candidate page payload.
type CandidateInterviewsView struct {
	Interviews []CandidateInterview `json:"interviews"`
	Offers     []InterviewOffer     `json:"offers"`
}

// BookSlotRequest is a candidate choosing an offered slot.
type BookSlotRequest struct {
	ApplicationID string `json:"application_id"`
	SlotID        string `json:"slot_id"`
}

// InterviewNotesRequest records notes (and optionally the result) after an interview.
type InterviewNotesRequest struct {
	Notes   string `json:"notes"`
	Outcome string `json:"outcome"`
	Result  string `json:"result"` // "", completed or no_show
}

// InterviewAccess is what the room page and the signalling socket need to
// decide who may join.
type InterviewAccess struct {
	ID            string    `json:"id"`
	JobTitle      string    `json:"job_title"`
	CompanyName   string    `json:"company_name"`
	CandidateName string    `json:"candidate_name"`
	Status        string    `json:"status"`
	Mode          string    `json:"mode"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	VideoProvider string    `json:"video_provider"`
	VideoRoomID   string    `json:"-"`
	IsCandidate   bool      `json:"-"`
	IsMember      bool      `json:"-"`
}

// InterviewRoomInfo is the room-page payload.
type InterviewRoomInfo struct {
	InterviewAccess
	Role         string    `json:"role"` // candidate | recruiter
	Counterpart  string    `json:"counterpart"`
	CanJoin      bool      `json:"can_join"`
	JoinOpensAt  time.Time `json:"join_opens_at"`
	JoinClosesAt time.Time `json:"join_closes_at"`
}
