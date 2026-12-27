package models

import "time"

// MODEL layer: data shapes for suspicious-job reporting and admin moderation.

// Report statuses (database enum job_report_status).
const (
	ReportStatusPending   = "pending"
	ReportStatusDismissed = "dismissed"
	ReportStatusJobHidden = "job_hidden"
)

// Moderation actions (database enum moderation_action_type).
const (
	ModerationActionHideJob       = "hide_job"
	ModerationActionRestoreJob    = "restore_job"
	ModerationActionDismissReport = "dismiss_report"
)

// SubmitJobReportRequest is the body a candidate sends to report a vacancy.
type SubmitJobReportRequest struct {
	Reason  string `json:"reason"`
	Details string `json:"details"`
}

// DismissReportRequest is the body of the "dismiss report" action.
type DismissReportRequest struct {
	Note string `json:"note"`
}

// HideJobRequest is the body of the "hide vacancy" action.
type HideJobRequest struct {
	Reason string `json:"reason"`
}

// RestoreJobRequest is the body of the "restore vacancy" action.
type RestoreJobRequest struct {
	Reason string `json:"reason"`
}

// CandidateJobReport is one report as seen by the candidate who filed it.
type CandidateJobReport struct {
	ID          string    `json:"id"`
	JobID       string    `json:"job_id"`
	JobTitle    string    `json:"job_title"`
	CompanyName string    `json:"company_name"`
	Reason      string    `json:"reason"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// AdminJobReport is one report in the administrator's review queue.
type AdminJobReport struct {
	ID                        string     `json:"id"`
	JobID                     string     `json:"job_id"`
	JobTitle                  string     `json:"job_title"`
	JobStatus                 string     `json:"job_status"`
	JobModerationStatus       string     `json:"job_moderation_status"`
	CompanyID                 string     `json:"company_id"`
	CompanyName               string     `json:"company_name"`
	CompanyVerificationStatus string     `json:"company_verification_status"`
	ReporterID                string     `json:"reporter_id"`
	ReporterName              string     `json:"reporter_name"`
	Reason                    string     `json:"reason"`
	Details                   string     `json:"details"`
	Status                    string     `json:"status"`
	ResolutionNote            string     `json:"resolution_note"`
	ReviewedAt                *time.Time `json:"reviewed_at"`
	CreatedAt                 time.Time  `json:"created_at"`
	PendingReportsForJob      int        `json:"pending_reports_for_job"`
}

// AdminJobReportPage is one page of the review queue.
type AdminJobReportPage struct {
	Data     []AdminJobReport `json:"data"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	HasMore  bool             `json:"has_more"`
}

// ModeratedJobSummary is the small job description needed to compose
// moderation notifications.
type ModeratedJobSummary struct {
	JobID            string
	Title            string
	CompanyID        string
	ModerationStatus string
}

// HiddenJob is a vacancy currently hidden by a moderator.
type HiddenJob struct {
	JobID       string     `json:"job_id"`
	Title       string     `json:"title"`
	CompanyName string     `json:"company_name"`
	JobStatus   string     `json:"job_status"`
	HiddenAt    *time.Time `json:"hidden_at"`
	Reason      string     `json:"reason"`
}

// ModerationAction is one retained moderation decision about a vacancy.
type ModerationAction struct {
	ID         string    `json:"id"`
	Action     string    `json:"action"`
	Reason     string    `json:"reason"`
	ReportID   string    `json:"report_id"`
	AdminName  string    `json:"admin_name"`
	AdminEmail string    `json:"admin_email"`
	CreatedAt  time.Time `json:"created_at"`
}
