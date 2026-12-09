package models

// CandidateProfile represents a candidate's
// account information and professional profile.
type CandidateProfile struct {
	UserID          string  `json:"user_id"`
	FullName        string  `json:"full_name"`
	Phone           string  `json:"phone"`
	Headline        string  `json:"headline"`
	Summary         string  `json:"summary"`
	DepartmentID    string  `json:"department_id"`
	DepartmentName  string  `json:"department_name"`
	GraduationYear  int16   `json:"graduation_year"`
	City            string  `json:"city"`
	Country         string  `json:"country"`
	YearsExperience float64 `json:"years_experience"`
}

// CandidateProfileInput represents data
// received when a candidate updates their profile.
type CandidateProfileInput struct {
	FullName        string  `json:"full_name"`
	Phone           string  `json:"phone"`
	Headline        string  `json:"headline"`
	Summary         string  `json:"summary"`
	DepartmentID    string  `json:"department_id"`
	GraduationYear  int16   `json:"graduation_year"`
	City            string  `json:"city"`
	Country         string  `json:"country"`
	YearsExperience float64 `json:"years_experience"`
}

// Department represents an academic department.
type Department struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Education represents one candidate education record.
type Education struct {
	ID             string `json:"id"`
	Institution    string `json:"institution"`
	Degree         string `json:"degree"`
	FieldOfStudy   string `json:"field_of_study"`
	DepartmentID   string `json:"department_id"`
	DepartmentName string `json:"department_name"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	GraduationYear int16  `json:"graduation_year"`
	Grade          string `json:"grade"`
	Description    string `json:"description"`
}

// EducationInput represents education submitted by a candidate.
type EducationInput struct {
	Institution    string `json:"institution"`
	Degree         string `json:"degree"`
	FieldOfStudy   string `json:"field_of_study"`
	DepartmentID   string `json:"department_id"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	GraduationYear int16  `json:"graduation_year"`
	Grade          string `json:"grade"`
	Description    string `json:"description"`
}

// Experience represents one work experience record.
type Experience struct {
	ID             string `json:"id"`
	Organization   string `json:"organization_name"`
	JobTitle       string `json:"job_title"`
	EmploymentType string `json:"employment_type"`
	City           string `json:"city"`
	Country        string `json:"country"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	IsCurrent      bool   `json:"is_current"`
	Description    string `json:"description"`
}

// ExperienceInput represents experience submitted by a candidate.
type ExperienceInput struct {
	Organization   string `json:"organization_name"`
	JobTitle       string `json:"job_title"`
	EmploymentType string `json:"employment_type"`
	City           string `json:"city"`
	Country        string `json:"country"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	IsCurrent      bool   `json:"is_current"`
	Description    string `json:"description"`
}

// Skill represents a standardized skill from the skills table.
type Skill struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

// CandidateSkill represents a skill associated with a candidate.
type CandidateSkill struct {
	SkillID          string  `json:"skill_id"`
	Name             string  `json:"name"`
	Category         string  `json:"category"`
	ProficiencyLevel string  `json:"proficiency_level"`
	YearsExperience  float64 `json:"years_experience"`
}

// CandidateSkillInput represents a candidate's skill selection.
type CandidateSkillInput struct {
	SkillID          string  `json:"skill_id"`
	ProficiencyLevel string  `json:"proficiency_level"`
	YearsExperience  float64 `json:"years_experience"`
}

// PortfolioLink represents one external portfolio URL.
type PortfolioLink struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	URL   string `json:"url"`
}

// PortfolioLinkInput represents submitted portfolio information.
type PortfolioLinkInput struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Resume represents résumé metadata returned to the browser.
type Resume struct {
	ID               string `json:"id"`
	OriginalFilename string `json:"original_filename"`
	MIMEType         string `json:"mime_type"`
	SizeBytes        int64  `json:"size_bytes"`
	IsDefault        bool   `json:"is_default"`
	CreatedAt        string `json:"created_at"`
}

// ResumeRecord contains internal Storage information.
// Do not expose this structure directly to the frontend.
type ResumeRecord struct {
	ID               string
	CandidateID      string
	StorageBucket    string
	StoragePath      string
	OriginalFilename string
	MIMEType         string
	SizeBytes        int64
	IsDefault        bool
	ArchivedAt       string
	CreatedAt        string
}
