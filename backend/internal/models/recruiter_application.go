package models

import "time"

// MODEL layer - data shapes used by the recruiter applicant-management feature.

// Application stages a recruiter may use (user decision: only these four).
const (
	StageSubmitted   = "submitted"
	StageUnderReview = "under_review"
	StageShortlisted = "shortlisted"
	StageRejected    = "rejected"
)

// RecruiterStages lists the recruiter-controlled stages in workflow order.
var RecruiterStages = []string{
	StageSubmitted, StageUnderReview, StageShortlisted, StageRejected,
}

// RecruiterApplicationQuery holds the raw (unvalidated) list parameters.
// The service validates and parses them.
type RecruiterApplicationQuery struct {
	JobID         string
	Status        string
	SubmittedFrom string // YYYY-MM-DD, inclusive
	SubmittedTo   string // YYYY-MM-DD, inclusive
	Keyword       string
	Sort          string // newest | oldest
	Page          int
	PageSize      int
}

// RecruiterApplicationFilters are the validated filters passed to the repository.
type RecruiterApplicationFilters struct {
	JobID           string
	Status          string
	Keyword         string
	SubmittedFrom   *time.Time
	SubmittedToExcl *time.Time
	OldestFirst     bool
}

// RecruiterApplicationListItem is one row of the applicants table.
type RecruiterApplicationListItem struct {
	ID             string    `json:"id"`
	JobID          string    `json:"job_id"`
	JobTitle       string    `json:"job_title"`
	CandidateID    string    `json:"candidate_id"`
	CandidateName  string    `json:"candidate_name"`
	CandidateEmail string    `json:"candidate_email"`
	University     string    `json:"university"`
	Department     string    `json:"department"`
	GraduationYear *int      `json:"graduation_year"`
	Status         string    `json:"status"`
	SubmittedAt    time.Time `json:"submitted_at"`
	HasResume      bool      `json:"has_resume"`
}

// RecruiterApplicationPage is one page of applicants plus per-stage counts.
type RecruiterApplicationPage struct {
	Data         []RecruiterApplicationListItem `json:"data"`
	StatusCounts map[string]int                 `json:"status_counts"`
	Page         int                            `json:"page"`
	PageSize     int                            `json:"page_size"`
	HasMore      bool                           `json:"has_more"`
}

type ApplicantEducation struct {
	Institution    string `json:"institution"`
	Degree         string `json:"degree"`
	FieldOfStudy   string `json:"field_of_study"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	GraduationYear *int   `json:"graduation_year"`
	Grade          string `json:"grade"`
}

type ApplicantExperience struct {
	Organization string `json:"organization_name"`
	JobTitle     string `json:"job_title"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	IsCurrent    bool   `json:"is_current"`
	Description  string `json:"description"`
}

type ApplicantSkill struct {
	Name             string `json:"name"`
	ProficiencyLevel string `json:"proficiency_level"`
}

type ApplicantPortfolioLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// ApplicantCandidateSummary is the candidate information a recruiter may see.
type ApplicantCandidateSummary struct {
	ID              string                   `json:"id"`
	Name            string                   `json:"name"`
	Email           string                   `json:"email"`
	Phone           string                   `json:"phone"`
	Headline        string                   `json:"headline"`
	Summary         string                   `json:"summary"`
	Department      string                   `json:"department"`
	GraduationYear  *int                     `json:"graduation_year"`
	City            string                   `json:"city"`
	Country         string                   `json:"country"`
	YearsExperience float64                  `json:"years_experience"`
	Education       []ApplicantEducation     `json:"education"`
	Experience      []ApplicantExperience    `json:"experience"`
	Skills          []ApplicantSkill         `json:"skills"`
	PortfolioLinks  []ApplicantPortfolioLink `json:"portfolio_links"`
}

// ApplicantScreeningAnswer is a screening answer joined with its question.
type ApplicantScreeningAnswer struct {
	QuestionText string `json:"question_text"`
	QuestionType string `json:"question_type"`
	IsRequired   bool   `json:"is_required"`
	AnswerText   string `json:"answer_text"`
	AnswerJSON   string `json:"answer_json"`
}

// ApplicantResumeInfo is résumé metadata (never the file itself).
type ApplicantResumeInfo struct {
	Filename  string `json:"filename"`
	SizeBytes int64  `json:"size_bytes"`
}

// RecruiterStatusHistoryItem is one recorded status change.
type RecruiterStatusHistoryItem struct {
	PreviousStatus *string   `json:"previous_status"`
	NewStatus      string    `json:"new_status"`
	ChangeSource   string    `json:"change_source"`
	Note           string    `json:"note"`
	ChangedAt      time.Time `json:"changed_at"`
}

// RecruiterApplicationDetail is the full applicant view.
type RecruiterApplicationDetail struct {
	ID          string                       `json:"id"`
	JobID       string                       `json:"job_id"`
	JobTitle    string                       `json:"job_title"`
	CompanyName string                       `json:"company_name"`
	Status      string                       `json:"status"`
	CoverLetter string                       `json:"cover_letter"`
	SubmittedAt time.Time                    `json:"submitted_at"`
	UpdatedAt   time.Time                    `json:"updated_at"`
	Candidate   ApplicantCandidateSummary    `json:"candidate"`
	Answers     []ApplicantScreeningAnswer   `json:"answers"`
	Resume      *ApplicantResumeInfo         `json:"resume"`
	History     []RecruiterStatusHistoryItem `json:"history"`
}

// ChangeStatusRequest is the body of the single status-change endpoint.
type ChangeStatusRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

// BulkStatusRequest is the body of the bulk status-change endpoint.
type BulkStatusRequest struct {
	ApplicationIDs []string `json:"application_ids"`
	Status         string   `json:"status"`
	Note           string   `json:"note"`
}

// SkippedApplication explains why a bulk move left an application unchanged.
type SkippedApplication struct {
	ApplicationID string `json:"application_id"`
	Reason        string `json:"reason"`
}

// BulkStatusResult is the response of the bulk endpoint.
type BulkStatusResult struct {
	Updated int                  `json:"updated"`
	Skipped []SkippedApplication `json:"skipped"`
}

// IsRecruiterStage reports whether status is one of the four recruiter stages.
func IsRecruiterStage(status string) bool {
	for _, stage := range RecruiterStages {
		if stage == status {
			return true
		}
	}

	return false
}
