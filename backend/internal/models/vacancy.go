package models

// MODEL layer - recruiter vacancy management (create, edit, lifecycle,
// screening questions, dashboard). Plain data structures only.

import "time"

// Vacancy lifecycle states (database enum job_status).
const (
	VacancyStatusDraft     = "draft"
	VacancyStatusPublished = "published"
	VacancyStatusClosed    = "closed"
	VacancyStatusArchived  = "archived"
)

// VacancySkillInput links a skill to a vacancy.
type VacancySkillInput struct {
	SkillID    string `json:"skill_id"`
	IsRequired bool   `json:"is_required"`
}

// VacancyInput is the request body for creating or editing a vacancy.
type VacancyInput struct {
	Title                      string              `json:"title"`
	Description                string              `json:"description"`
	Requirements               string              `json:"requirements"`
	EmploymentType             string              `json:"employment_type"`
	WorkplaceType              string              `json:"workplace_type"`
	City                       string              `json:"city"`
	Country                    string              `json:"country"`
	DepartmentID               string              `json:"department_id"`
	SalaryMin                  *float64            `json:"salary_min"`
	SalaryMax                  *float64            `json:"salary_max"`
	SalaryCurrency             string              `json:"salary_currency"`
	ApplicationDeadline        time.Time           `json:"application_deadline"`
	EligibleGraduationYearFrom *int                `json:"eligible_graduation_year_from"`
	EligibleGraduationYearTo   *int                `json:"eligible_graduation_year_to"`
	Skills                     []VacancySkillInput `json:"skills"`
}

// VacancySkill is a skill attached to a stored vacancy.
type VacancySkill struct {
	SkillID    string `json:"skill_id"`
	Name       string `json:"name"`
	IsRequired bool   `json:"is_required"`
}

// VacancyScreeningQuestionInput is one question in the editor.
type VacancyScreeningQuestionInput struct {
	QuestionText string   `json:"question_text"`
	QuestionType string   `json:"question_type"`
	Options      []string `json:"options"`
	IsRequired   bool     `json:"is_required"`
	DisplayOrder int      `json:"display_order"`
}

// VacancyScreeningQuestionsRequest replaces a vacancy's question list.
type VacancyScreeningQuestionsRequest struct {
	Questions []VacancyScreeningQuestionInput `json:"questions"`
}

// VacancyScreeningQuestion is a stored screening question.
type VacancyScreeningQuestion struct {
	ID           string   `json:"id"`
	QuestionText string   `json:"question_text"`
	QuestionType string   `json:"question_type"`
	Options      []string `json:"options"`
	IsRequired   bool     `json:"is_required"`
	DisplayOrder int      `json:"display_order"`
}

// VacancyDetail is the full stored vacancy.
type VacancyDetail struct {
	ID                         string                     `json:"id"`
	CompanyID                  string                     `json:"company_id"`
	Title                      string                     `json:"title"`
	Description                string                     `json:"description"`
	Requirements               string                     `json:"requirements"`
	EmploymentType             string                     `json:"employment_type"`
	WorkplaceType              string                     `json:"workplace_type"`
	City                       string                     `json:"city"`
	Country                    string                     `json:"country"`
	DepartmentID               string                     `json:"department_id"`
	DepartmentName             string                     `json:"department_name"`
	SalaryMin                  *float64                   `json:"salary_min"`
	SalaryMax                  *float64                   `json:"salary_max"`
	SalaryCurrency             string                     `json:"salary_currency"`
	ApplicationDeadline        time.Time                  `json:"application_deadline"`
	EligibleGraduationYearFrom *int                       `json:"eligible_graduation_year_from"`
	EligibleGraduationYearTo   *int                       `json:"eligible_graduation_year_to"`
	Status                     string                     `json:"status"`
	ModerationStatus           string                     `json:"moderation_status"`
	PublishedAt                *time.Time                 `json:"published_at"`
	ClosedAt                   *time.Time                 `json:"closed_at"`
	ArchivedAt                 *time.Time                 `json:"archived_at"`
	CreatedAt                  time.Time                  `json:"created_at"`
	UpdatedAt                  time.Time                  `json:"updated_at"`
	ApplicationCount           int                        `json:"application_count"`
	Skills                     []VacancySkill             `json:"skills"`
	ScreeningQuestions         []VacancyScreeningQuestion `json:"screening_questions"`
	QuestionsLocked            bool                       `json:"questions_locked"`
}

// VacancyListItem is one row of the recruiter vacancy dashboard.
type VacancyListItem struct {
	ID                    string     `json:"id"`
	Title                 string     `json:"title"`
	Status                string     `json:"status"`
	ModerationStatus      string     `json:"moderation_status"`
	EmploymentType        string     `json:"employment_type"`
	City                  string     `json:"city"`
	Country               string     `json:"country"`
	ApplicationDeadline   time.Time  `json:"application_deadline"`
	CreatedAt             time.Time  `json:"created_at"`
	PublishedAt           *time.Time `json:"published_at"`
	ApplicationCount      int        `json:"application_count"`
	AcceptingApplications bool       `json:"accepting_applications"`
}

// VacancyListFilters are the dashboard filters. Empty values mean "no filter".
type VacancyListFilters struct {
	Status              string // draft, published, closed, archived or "" for all
	Keyword             string
	DeadlineFrom        *time.Time
	DeadlineToExclusive *time.Time
}

// VacancyStatusCounts counts a company's vacancies per lifecycle state.
type VacancyStatusCounts struct {
	Draft     int `json:"draft"`
	Published int `json:"published"`
	Closed    int `json:"closed"`
	Archived  int `json:"archived"`
}

// VacancyCompanySummary is shown on the dashboard (verification notice).
type VacancyCompanySummary struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	VerificationStatus string `json:"verification_status"`
}

// VacancyListResult is the dashboard response.
type VacancyListResult struct {
	HasCompany   bool                   `json:"has_company"`
	Company      *VacancyCompanySummary `json:"company"`
	Data         []VacancyListItem      `json:"data"`
	StatusCounts VacancyStatusCounts    `json:"status_counts"`
	Page         int                    `json:"page"`
	PageSize     int                    `json:"page_size"`
	HasMore      bool                   `json:"has_more"`
}

// VacancyStatusRequest is the body of the lifecycle endpoint.
type VacancyStatusRequest struct {
	Status string `json:"status"`
}
