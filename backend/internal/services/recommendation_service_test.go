package services

import (
	"context"
	"testing"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

func TestScoreRecommendationUsesAllAvailableFactors(t *testing.T) {

	minimumYear := int16(2025)
	maximumYear := int16(2028)

	candidate := models.CandidateRecommendationData{
		DepartmentID:              "department-1",
		DepartmentName:            "Computer Science and Engineering",
		GraduationYear:            2027,
		TotalPreviousApplications: 4,

		Skills: []models.CandidateSkill{
			{
				SkillID: "skill-go",
				Name:    "Go",
			},
			{
				SkillID: "skill-postgres",
				Name:    "PostgreSQL",
			},
		},
	}

	job := models.RecommendationJobData{

		JobListItem: models.JobListItem{
			ID:             "job-1",
			Title:          "Backend Developer Intern",
			DepartmentID:   "department-1",
			DepartmentName: "Computer Science and Engineering",
			EmploymentType: "internship",
		},

		EligibleGraduationYearFrom: &minimumYear,
		EligibleGraduationYearTo:   &maximumYear,

		Skills: []models.RecommendationSkill{

			{
				SkillID:     "skill-go",
				Name:        "Go",
				MatchWeight: 1.0,
			},

			{
				SkillID:     "skill-postgres",
				Name:        "PostgreSQL",
				MatchWeight: 0.5,
			},

			{
				SkillID:     "skill-docker",
				Name:        "Docker",
				MatchWeight: 0.5,
			},
		},
	}

	departmentCounts := map[string]int64{
		"department-1": 2,
	}

	employmentCounts := map[string]int64{
		"internship": 2,
	}

	item, score, eligible := scoreRecommendation(
		candidate,
		job,
		map[string]struct{}{
			"skill-go":       {},
			"skill-postgres": {},
		},
		departmentCounts,
		employmentCounts,
		4,
	)

	if !eligible {
		t.Fatal("expected candidate to satisfy graduation-year eligibility")
	}

	// Skill:
	// (1.0 + 0.5) / (1.0 + 0.5 + 0.5) = 0.75
	// Contribution: 0.75 * 50 = 37.5
	//
	// Department:
	// 1.0 * 20 = 20
	//
	// Graduation eligibility:
	// 1.0 * 20 = 20
	//
	// Previous applications:
	// (0.6 * 2/4) + (0.4 * 2/4) = 0.5
	// Contribution: 0.5 * 10 = 5
	//
	// Final score = 82.5%, rounded to 83%.

	if item.MatchPercentage != 83 {
		t.Fatalf(
			"expected 83%% match, got %d%% (raw score %.4f)",
			item.MatchPercentage,
			score,
		)
	}

	if len(item.MatchedSkills) != 2 {
		t.Fatalf(
			"expected 2 matched skills, got %d",
			len(item.MatchedSkills),
		)
	}

	if len(item.Reasons) < 3 {
		t.Fatalf(
			"expected explanatory reasons, got %d",
			len(item.Reasons),
		)
	}
}

func TestScoreRecommendationExcludesGraduationIneligibleJob(t *testing.T) {

	minimumYear := int16(2025)
	maximumYear := int16(2028)

	candidate := models.CandidateRecommendationData{
		GraduationYear: 2024,
	}

	job := models.RecommendationJobData{
		EligibleGraduationYearFrom: &minimumYear,
		EligibleGraduationYearTo:   &maximumYear,
	}

	_, _, eligible := scoreRecommendation(
		candidate,
		job,
		map[string]struct{}{},
		map[string]int64{},
		map[string]int64{},
		0,
	)

	if eligible {
		t.Fatal(
			"expected job to be excluded because the candidate is outside the graduation-year range",
		)
	}
}

func TestScoreRecommendationNormalizesAvailableFactors(t *testing.T) {

	candidate := models.CandidateRecommendationData{
		Skills: []models.CandidateSkill{
			{
				SkillID: "skill-go",
				Name:    "Go",
			},
		},
	}

	job := models.RecommendationJobData{
		Skills: []models.RecommendationSkill{
			{
				SkillID:     "skill-go",
				Name:        "Go",
				MatchWeight: 1,
			},
			{
				SkillID:     "skill-sql",
				Name:        "SQL",
				MatchWeight: 1,
			},
		},
	}

	item, _, eligible := scoreRecommendation(
		candidate,
		job,
		map[string]struct{}{
			"skill-go": {},
		},
		map[string]int64{},
		map[string]int64{},
		0,
	)

	if !eligible {
		t.Fatal("expected job to remain eligible")
	}

	if item.MatchPercentage != 50 {
		t.Fatalf(
			"expected a 50%% skill match, got %d%%",
			item.MatchPercentage,
		)
	}
}

func TestRankJobRecommendationsExcludesIneligibleJobsAndSorts(t *testing.T) {

	minimumYear := int16(2026)
	maximumYear := int16(2028)

	oldMinimumYear := int16(2020)
	oldMaximumYear := int16(2024)

	data := models.CandidateRecommendationData{

		DepartmentID:   "department-1",
		DepartmentName: "Computer Science and Engineering",
		GraduationYear: 2027,

		Skills: []models.CandidateSkill{
			{
				SkillID: "skill-go",
				Name:    "Go",
			},
		},

		Jobs: []models.RecommendationJobData{

			{
				JobListItem: models.JobListItem{
					ID:    "job-lower",
					Title: "A General Internship",
				},

				Skills: []models.RecommendationSkill{
					{
						SkillID:     "skill-python",
						Name:        "Python",
						MatchWeight: 1,
					},
				},
			},

			{
				JobListItem: models.JobListItem{
					ID:    "job-higher",
					Title: "Go Internship",
				},

				EligibleGraduationYearFrom: &minimumYear,
				EligibleGraduationYearTo:   &maximumYear,

				Skills: []models.RecommendationSkill{
					{
						SkillID:     "skill-go",
						Name:        "Go",
						MatchWeight: 1,
					},
				},
			},

			{
				JobListItem: models.JobListItem{
					ID:    "job-ineligible",
					Title: "Ineligible Internship",
				},

				EligibleGraduationYearFrom: &oldMinimumYear,
				EligibleGraduationYearTo:   &oldMaximumYear,
			},
		},
	}

	result := rankJobRecommendations(data)

	if len(result.Data) != 2 {
		t.Fatalf(
			"expected 2 eligible recommendations, got %d",
			len(result.Data),
		)
	}

	if result.Data[0].ID != "job-higher" {
		t.Fatalf(
			"expected strongest match first, got %s",
			result.Data[0].ID,
		)
	}

	if result.Data[1].ID != "job-lower" {
		t.Fatalf(
			"expected weaker match second, got %s",
			result.Data[1].ID,
		)
	}
}

// fakeRecommendationRepository implements the existing minimum
// JobService interface plus the optional recommendation interface.

type fakeRecommendationRepository struct {
	data models.CandidateRecommendationData
}

func (f *fakeRecommendationRepository) ListPublished(
	ctx context.Context,
	limit int32,
	offset int64,
) ([]models.JobListItem, error) {

	return nil, nil
}

func (f *fakeRecommendationRepository) GetRecommendationData(
	ctx context.Context,
	candidateID string,
) (models.CandidateRecommendationData, error) {

	return f.data, nil
}

func TestGetRecommendationsValidatesCandidateID(t *testing.T) {

	repository := &fakeRecommendationRepository{}

	service := NewJobService(repository)

	_, err := service.GetRecommendations(
		context.Background(),
		"not-a-uuid",
	)

	if err != ErrInvalidRecommendationCandidateID {
		t.Fatalf(
			"expected invalid candidate ID error, got %v",
			err,
		)
	}
}
