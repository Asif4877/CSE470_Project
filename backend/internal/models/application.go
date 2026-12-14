package models

import (
	"encoding/json"
	"time"
)

// ApplicationScreeningQuestion represents a question
// configured by a recruiter for a particular job.
type ApplicationScreeningQuestion struct {
	ID           string   `json:"id"`
	JobID        string   `json:"job_id"`
	QuestionText string   `json:"question_text"`
	QuestionType string   `json:"question_type"`
	Options      []string `json:"options"`
	IsRequired   bool     `json:"is_required"`
	DisplayOrder int      `json:"display_order"`
}

// ApplicationAnswerInput represents an answer submitted
// by a candidate.
//
// Text-based questions use AnswerText.
// Multiple-choice questions use AnswerJSON.
type ApplicationAnswerInput struct {
	QuestionID string          `json:"question_id"`
	AnswerText *string         `json:"answer_text"`
	AnswerJSON json.RawMessage `json:"answer_json"`
}

// SubmitApplicationRequest is the request body sent
// when a candidate applies for a job.
type SubmitApplicationRequest struct {
	ResumeID    string                   `json:"resume_id"`
	CoverLetter string                   `json:"cover_letter"`
	Answers     []ApplicationAnswerInput `json:"answers"`
}

// ValidatedApplicationAnswer represents an answer
// that has passed screening-question validation.
type ValidatedApplicationAnswer struct {
	QuestionID string
	AnswerText *string
	AnswerJSON json.RawMessage
}

// ApplicationSubmissionResult represents a successful
// application submission.
type ApplicationSubmissionResult struct {
	ID          string    `json:"id"`
	JobID       string    `json:"job_id"`
	ResumeID    string    `json:"resume_id"`
	Status      string    `json:"status"`
	SubmittedAt time.Time `json:"submitted_at"`
}

// CandidateApplicationTrackerItem represents one application owned by the
// authenticated candidate, together with its recorded status timeline.
type CandidateApplicationTrackerItem struct {
	ID             string                         `json:"id"`
	JobID          string                         `json:"job_id"`
	JobTitle       string                         `json:"job_title"`
	CompanyName    string                         `json:"company_name"`
	City           string                         `json:"city,omitempty"`
	Country        string                         `json:"country,omitempty"`
	EmploymentType string                         `json:"employment_type"`
	WorkplaceType  string                         `json:"workplace_type"`
	Status         string                         `json:"status"`
	SubmittedAt    time.Time                      `json:"submitted_at"`
	UpdatedAt      time.Time                      `json:"updated_at"`
	History        []ApplicationStatusHistoryItem `json:"history"`
}

// ApplicationStatusHistoryItem represents one actual status-change record
// stored in application_status_history.
type ApplicationStatusHistoryItem struct {
	ID             string    `json:"id"`
	PreviousStatus *string   `json:"previous_status"`
	NewStatus      string    `json:"new_status"`
	ChangeSource   string    `json:"change_source"`
	ChangedAt      time.Time `json:"changed_at"`
}
