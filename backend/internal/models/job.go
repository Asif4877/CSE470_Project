package models

import "time"

type JobListItem struct {
	ID                  string    `json:"id"`
	CompanyID           string    `json:"company_id"`
	CompanyName         string    `json:"company_name"`
	Title               string    `json:"title"`
	Description         string    `json:"description"`
	EmploymentType      string    `json:"employment_type"`
	WorkplaceType       string    `json:"workplace_type"`
	City                string    `json:"city"`
	Country             string    `json:"country"`
	DepartmentID        string    `json:"department_id"`
	DepartmentName      string    `json:"department_name"`
	RequiredSkills      []string  `json:"required_skills"`
	ApplicationDeadline time.Time `json:"application_deadline"`
	PublishedAt         time.Time `json:"published_at"`

	// Shown on the public listing when the recruiter provided them.
	Requirements   string   `json:"requirements"`
	SalaryMin      *float64 `json:"salary_min"`
	SalaryMax      *float64 `json:"salary_max"`
	SalaryCurrency string   `json:"salary_currency"`
}

// JobSearchFilters contains the optional filters submitted
// through the public job-search endpoint.
type JobSearchFilters struct {
	Keyword             string
	Location            string
	EmploymentType      string
	SkillID             string
	DeadlineFrom        *time.Time
	DeadlineToExclusive *time.Time
}

// SavedJobListItem represents a saved job together with
// its current availability information.
type SavedJobListItem struct {
	JobListItem

	JobStatus                 string    `json:"job_status"`
	ModerationStatus          string    `json:"moderation_status"`
	CompanyVerificationStatus string    `json:"company_verification_status"`
	IsOpen                    bool      `json:"is_open"`
	SavedAt                   time.Time `json:"saved_at"`
}
