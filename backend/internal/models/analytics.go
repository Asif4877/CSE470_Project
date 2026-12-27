package models

// MODEL layer - recruitment analytics shapes.

// JobStageCounts is one row of the per-vacancy analytics table.
type JobStageCounts struct {
	JobID       string `json:"job_id"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	Total       int    `json:"total"`
	Submitted   int    `json:"submitted"`
	UnderReview int    `json:"under_review"`
	Shortlisted int    `json:"shortlisted"`
	Rejected    int    `json:"rejected"`
	Other       int    `json:"other"`
}

// DailyApplicationCount is the number of applications received on one day.
type DailyApplicationCount struct {
	Date  string `json:"date"` // YYYY-MM-DD
	Count int    `json:"count"`
}

// StageTotals are application totals per current stage.
type StageTotals struct {
	Submitted   int `json:"submitted"`
	UnderReview int `json:"under_review"`
	Shortlisted int `json:"shortlisted"`
	Rejected    int `json:"rejected"`
	Other       int `json:"other"`
}

// RecruitmentAnalytics is the dashboard payload for one recruiter's company.
type RecruitmentAnalytics struct {
	JobID             string                  `json:"job_id"`
	VacanciesByStatus map[string]int          `json:"vacancies_by_status"`
	TotalVacancies    int                     `json:"total_vacancies"`
	TotalApplications int                     `json:"total_applications"`
	ByStage           StageTotals             `json:"applications_by_stage"`
	ShortlistRate     *float64                `json:"shortlist_rate"`
	PerJob            []JobStageCounts        `json:"per_job"`
	Daily             []DailyApplicationCount `json:"applications_per_day"`
}
