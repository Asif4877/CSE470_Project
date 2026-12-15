package models

// RecommendationSkill is a skill attached to a job, including the weight
// assigned to that skill by the recruiter.
type RecommendationSkill struct {
	SkillID     string
	Name        string
	IsRequired  bool
	MatchWeight float64
}

// RecommendationJobData contains a published job and all of its skill tags.
type RecommendationJobData struct {
	JobListItem
	EligibleGraduationYearFrom *int16
	EligibleGraduationYearTo   *int16
	Skills                     []RecommendationSkill
}

// PreviousApplicationPattern aggregates the candidate's applications
// by the job department and employment type.
type PreviousApplicationPattern struct {
	DepartmentID   string
	EmploymentType string
	Count          int64
}

// CandidateRecommendationData contains the profile and history signals
// used by the recommendation service.
type CandidateRecommendationData struct {
	DepartmentID              string
	DepartmentName            string
	GraduationYear            int16
	Skills                    []CandidateSkill
	TotalPreviousApplications int64
	ApplicationPatterns       []PreviousApplicationPattern
	Jobs                      []RecommendationJobData
}

// JobRecommendation is a job enriched with its calculated match score
// and the evidence used to explain that score.
type JobRecommendation struct {
	JobListItem
	MatchPercentage int      `json:"match_percentage"`
	MatchedSkills   []string `json:"matched_skills"`
	Reasons         []string `json:"reasons"`
}

// RecommendationProfileSummary describes which candidate profile signals
// are available to the recommendation engine.
type RecommendationProfileSummary struct {
	HasDepartment            bool     `json:"has_department"`
	HasGraduationYear        bool     `json:"has_graduation_year"`
	SkillCount               int      `json:"skill_count"`
	PreviousApplicationCount int64    `json:"previous_application_count"`
	MissingInformation       []string `json:"missing_information"`
}

// JobRecommendationsResult is returned by the Jobs For You API.
type JobRecommendationsResult struct {
	Data    []JobRecommendation          `json:"data"`
	Profile RecommendationProfileSummary `json:"profile"`
}
