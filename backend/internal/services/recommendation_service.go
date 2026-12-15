package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

const maxJobRecommendations = 20

var (
	ErrInvalidRecommendationCandidateID = errors.New(
		"invalid candidate ID",
	)

	ErrRecommendationRepositoryUnavailable = errors.New(
		"job recommendation repository is unavailable",
	)
)

// jobRecommendationRepository is an optional extension of jobRepository.
// Keeping it separate preserves the existing JobService interface and
// existing fake repositories used by JobService tests.
type jobRecommendationRepository interface {
	GetRecommendationData(
		ctx context.Context,
		candidateID string,
	) (models.CandidateRecommendationData, error)
}

type recommendationFactor struct {
	score  float64
	weight float64
}

type scoredJobRecommendation struct {
	recommendation models.JobRecommendation
	score          float64
}

// GetRecommendations ranks currently available jobs for an authenticated
// candidate and returns explanations for each match percentage.
func (s *JobService) GetRecommendations(
	ctx context.Context,
	candidateID string,
) (models.JobRecommendationsResult, error) {

	if !validateUUID(candidateID) {
		return models.JobRecommendationsResult{},
			ErrInvalidRecommendationCandidateID
	}

	repo, ok := s.repository.(jobRecommendationRepository)

	if !ok {
		return models.JobRecommendationsResult{},
			ErrRecommendationRepositoryUnavailable
	}

	data, err := repo.GetRecommendationData(
		ctx,
		candidateID,
	)

	if err != nil {
		return models.JobRecommendationsResult{}, err
	}

	return rankJobRecommendations(data), nil
}

// rankJobRecommendations calculates the scores, removes ineligible jobs,
// and returns the highest-ranked recommendations.
func rankJobRecommendations(
	data models.CandidateRecommendationData,
) models.JobRecommendationsResult {

	// The repository normally supplies this total. Reconstruct it
	// defensively from grouped application patterns when necessary.

	previousApplicationCount := data.TotalPreviousApplications

	if previousApplicationCount <= 0 {

		for _, pattern := range data.ApplicationPatterns {

			if pattern.Count > 0 {
				previousApplicationCount += pattern.Count
			}
		}
	}

	// ------------------------------------------------------------
	// PROFILE COMPLETENESS
	// ------------------------------------------------------------

	result := models.JobRecommendationsResult{
		Data: make([]models.JobRecommendation, 0),

		Profile: models.RecommendationProfileSummary{
			HasDepartment:            data.DepartmentID != "",
			HasGraduationYear:        data.GraduationYear > 0,
			SkillCount:               len(data.Skills),
			PreviousApplicationCount: previousApplicationCount,
			MissingInformation:       make([]string, 0),
		},
	}

	if !result.Profile.HasDepartment {

		result.Profile.MissingInformation = append(
			result.Profile.MissingInformation,
			"Add your academic department to your candidate profile to enable department matching.",
		)
	}

	if !result.Profile.HasGraduationYear {

		result.Profile.MissingInformation = append(
			result.Profile.MissingInformation,
			"Add your graduation year to your candidate profile so job eligibility can be checked.",
		)
	}

	if result.Profile.SkillCount == 0 {

		result.Profile.MissingInformation = append(
			result.Profile.MissingInformation,
			"Add skills to your candidate profile to enable skill matching.",
		)
	}

	if result.Profile.PreviousApplicationCount == 0 {

		result.Profile.MissingInformation = append(
			result.Profile.MissingInformation,
			"Your application history is currently empty. Previous applications will help personalize future recommendations.",
		)
	}

	// ------------------------------------------------------------
	// CANDIDATE SKILL LOOKUP
	// ------------------------------------------------------------

	candidateSkillIDs := make(
		map[string]struct{},
		len(data.Skills),
	)

	for _, skill := range data.Skills {
		candidateSkillIDs[skill.SkillID] = struct{}{}
	}

	// ------------------------------------------------------------
	// PREVIOUS APPLICATION LOOKUPS
	// ------------------------------------------------------------

	departmentApplicationCounts := make(map[string]int64)

	employmentTypeApplicationCounts := make(map[string]int64)

	for _, pattern := range data.ApplicationPatterns {

		if pattern.Count <= 0 {
			continue
		}

		if pattern.DepartmentID != "" {

			departmentApplicationCounts[pattern.DepartmentID] +=
				pattern.Count
		}

		if pattern.EmploymentType != "" {

			employmentTypeApplicationCounts[pattern.EmploymentType] +=
				pattern.Count
		}
	}

	// ------------------------------------------------------------
	// SCORE AVAILABLE JOBS
	// ------------------------------------------------------------

	scored := make(
		[]scoredJobRecommendation,
		0,
		len(data.Jobs),
	)

	for _, job := range data.Jobs {

		recommendation, score, eligible := scoreRecommendation(
			data,
			job,
			candidateSkillIDs,
			departmentApplicationCounts,
			employmentTypeApplicationCounts,
			previousApplicationCount,
		)

		if !eligible {
			continue
		}

		scored = append(
			scored,
			scoredJobRecommendation{
				recommendation: recommendation,
				score:          score,
			},
		)
	}

	// ------------------------------------------------------------
	// SORT RECOMMENDATIONS
	// ------------------------------------------------------------

	// Higher match first.
	// For equal scores, prefer recently published jobs.
	// Title is the final deterministic tie-breaker.

	sort.SliceStable(scored, func(i, j int) bool {

		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}

		if !scored[i].recommendation.PublishedAt.Equal(
			scored[j].recommendation.PublishedAt,
		) {

			return scored[i].recommendation.PublishedAt.After(
				scored[j].recommendation.PublishedAt,
			)
		}

		return scored[i].recommendation.Title <
			scored[j].recommendation.Title
	})

	// Return only the top 20 recommendations.

	if len(scored) > maxJobRecommendations {
		scored = scored[:maxJobRecommendations]
	}

	for _, item := range scored {
		result.Data = append(result.Data, item.recommendation)
	}

	return result
}

// ============================================================
// INDIVIDUAL JOB SCORING
// ============================================================

func scoreRecommendation(
	candidate models.CandidateRecommendationData,
	job models.RecommendationJobData,
	candidateSkillIDs map[string]struct{},
	departmentApplicationCounts map[string]int64,
	employmentTypeApplicationCounts map[string]int64,
	totalPreviousApplications int64,
) (models.JobRecommendation, float64, bool) {

	recommendation := models.JobRecommendation{
		JobListItem:   job.JobListItem,
		MatchedSkills: make([]string, 0),
		Reasons:       make([]string, 0),
	}

	factors := make([]recommendationFactor, 0, 4)

	// ------------------------------------------------------------
	// 1. GRADUATION-YEAR ELIGIBILITY: 20%
	// ------------------------------------------------------------

	hasGraduationRestriction :=
		job.EligibleGraduationYearFrom != nil ||
			job.EligibleGraduationYearTo != nil

	if candidate.GraduationYear > 0 &&
		hasGraduationRestriction {

		year := candidate.GraduationYear

		// A known graduation-year mismatch excludes the job.

		if job.EligibleGraduationYearFrom != nil &&
			year < *job.EligibleGraduationYearFrom {

			return recommendation, 0, false
		}

		if job.EligibleGraduationYearTo != nil &&
			year > *job.EligibleGraduationYearTo {

			return recommendation, 0, false
		}

		// The candidate satisfies the stated eligibility range.

		factors = append(
			factors,
			recommendationFactor{
				score:  1,
				weight: 20,
			},
		)

		recommendation.Reasons = append(
			recommendation.Reasons,
			graduationEligibilityExplanation(
				year,
				job.EligibleGraduationYearFrom,
				job.EligibleGraduationYearTo,
			),
		)

	} else if candidate.GraduationYear == 0 &&
		hasGraduationRestriction {

		// The year is unknown, not ineligible.
		// Do not exclude the job or award eligibility points.

		recommendation.Reasons = append(
			recommendation.Reasons,
			"Add your graduation year to your profile to check eligibility for this job.",
		)

	} else if !hasGraduationRestriction {

		recommendation.Reasons = append(
			recommendation.Reasons,
			"This job does not specify a graduation-year restriction.",
		)
	}

	// ------------------------------------------------------------
	// 2. SKILL MATCH: 50%
	// ------------------------------------------------------------

	if len(candidateSkillIDs) > 0 &&
		len(job.Skills) > 0 {

		totalWeight := 0.0
		matchedWeight := 0.0

		allWeightsZero := true

		matchedNames := make([]string, 0)

		// If every skill has a zero match weight, use equal weights
		// rather than dividing by zero.

		for _, skill := range job.Skills {

			if skill.MatchWeight > 0 {
				allWeightsZero = false
				break
			}
		}

		for _, skill := range job.Skills {

			weight := skill.MatchWeight

			if allWeightsZero {
				weight = 1
			}

			totalWeight += weight

			if _, exists := candidateSkillIDs[skill.SkillID]; exists {

				matchedWeight += weight

				matchedNames = append(
					matchedNames,
					skill.Name,
				)
			}
		}

		if totalWeight > 0 {

			skillScore := matchedWeight / totalWeight

			factors = append(
				factors,
				recommendationFactor{
					score:  skillScore,
					weight: 50,
				},
			)

			recommendation.MatchedSkills = matchedNames

			if len(matchedNames) > 0 {

				recommendation.Reasons = append(
					recommendation.Reasons,
					fmt.Sprintf(
						"Your profile matches %d of %d skills tagged for this job: %s.",
						len(matchedNames),
						len(job.Skills),
						joinRecommendationSkillNames(matchedNames),
					),
				)

			} else {

				recommendation.Reasons = append(
					recommendation.Reasons,
					fmt.Sprintf(
						"None of the %d skills tagged for this job match skills in your profile.",
						len(job.Skills),
					),
				)
			}
		}

	} else if len(candidateSkillIDs) > 0 &&
		len(job.Skills) == 0 {

		recommendation.Reasons = append(
			recommendation.Reasons,
			"This job has no skill tags, so skill matching could not be evaluated.",
		)

	} else if len(candidateSkillIDs) == 0 &&
		len(job.Skills) > 0 {

		recommendation.Reasons = append(
			recommendation.Reasons,
			"Add skills to your profile to evaluate how well you match this job's skill requirements.",
		)
	}

	// ------------------------------------------------------------
	// 3. DEPARTMENT MATCH: 20%
	// ------------------------------------------------------------

	if candidate.DepartmentID != "" &&
		job.DepartmentID != "" {

		departmentScore := 0.0

		if candidate.DepartmentID == job.DepartmentID {

			departmentScore = 1

			recommendation.Reasons = append(
				recommendation.Reasons,
				"This job belongs to your profile department: "+
					job.DepartmentName+".",
			)

		} else {

			recommendation.Reasons = append(
				recommendation.Reasons,
				"This job is in the "+job.DepartmentName+
					" department, while your profile department is "+
					candidate.DepartmentName+".",
			)
		}

		factors = append(
			factors,
			recommendationFactor{
				score:  departmentScore,
				weight: 20,
			},
		)

	} else if candidate.DepartmentID == "" &&
		job.DepartmentID != "" {

		recommendation.Reasons = append(
			recommendation.Reasons,
			"Add your academic department to assess department relevance for this job.",
		)
	}

	// ------------------------------------------------------------
	// 4. PREVIOUS APPLICATION PATTERN: 10%
	// ------------------------------------------------------------

	if totalPreviousApplications > 0 {

		historyNumerator := 0.0
		historyWeight := 0.0

		// 60% of the application-history factor:
		// previous applications in the same department.

		if job.DepartmentID != "" {

			departmentCount :=
				departmentApplicationCounts[job.DepartmentID]

			departmentShare :=
				float64(departmentCount) /
					float64(totalPreviousApplications)

			historyNumerator += 0.6 * departmentShare
			historyWeight += 0.6

			if departmentCount > 0 {

				recommendation.Reasons = append(
					recommendation.Reasons,
					fmt.Sprintf(
						"You previously applied to %d job(s) in this department.",
						departmentCount,
					),
				)
			}
		}

		// 40% of the application-history factor:
		// previous applications with the same employment type.

		if job.EmploymentType != "" {

			employmentCount :=
				employmentTypeApplicationCounts[job.EmploymentType]

			employmentShare :=
				float64(employmentCount) /
					float64(totalPreviousApplications)

			historyNumerator += 0.4 * employmentShare
			historyWeight += 0.4

			if employmentCount > 0 {

				recommendation.Reasons = append(
					recommendation.Reasons,
					fmt.Sprintf(
						"You previously applied to %d job(s) with this employment type (%s).",
						employmentCount,
						formatRecommendationEmploymentType(job.EmploymentType),
					),
				)
			}
		}

		if historyWeight > 0 {

			historyScore :=
				historyNumerator / historyWeight

			factors = append(
				factors,
				recommendationFactor{
					score:  historyScore,
					weight: 10,
				},
			)

			if historyScore == 0 {

				recommendation.Reasons = append(
					recommendation.Reasons,
					"Your previous applications were in other departments or employment types.",
				)
			}
		}

	} else {

		recommendation.Reasons = append(
			recommendation.Reasons,
			"Your application history is empty; this factor will become useful as you apply to jobs.",
		)
	}

	// ------------------------------------------------------------
	// 5. NORMALIZE AVAILABLE FACTORS
	// ------------------------------------------------------------

	weightedScore := 0.0
	availableWeight := 0.0

	for _, factor := range factors {

		weightedScore += factor.score * factor.weight

		availableWeight += factor.weight
	}

	finalScore := 0.0

	if availableWeight > 0 {

		finalScore = weightedScore / availableWeight
	}

	percentage := int(math.Round(finalScore * 100))

	if percentage < 0 {
		percentage = 0
	}

	if percentage > 100 {
		percentage = 100
	}

	recommendation.MatchPercentage = percentage

	if availableWeight == 0 {

		recommendation.Reasons = append(
			recommendation.Reasons,
			"There is not enough matching information to calculate a personalized score. Complete your profile to improve these recommendations.",
		)
	}

	return recommendation, finalScore, true
}

// ============================================================
// EXPLANATION HELPERS
// ============================================================

func graduationEligibilityExplanation(
	year int16,
	from *int16,
	to *int16,
) string {

	switch {

	case from != nil && to != nil:

		return fmt.Sprintf(
			"Your graduation year (%d) is within the eligible range (%d–%d).",
			year,
			*from,
			*to,
		)

	case from != nil:

		return fmt.Sprintf(
			"Your graduation year (%d) meets the minimum eligible year (%d).",
			year,
			*from,
		)

	default:

		return fmt.Sprintf(
			"Your graduation year (%d) is not later than the maximum eligible year (%d).",
			year,
			*to,
		)
	}
}

func joinRecommendationSkillNames(names []string) string {

	result := ""

	for i, name := range names {

		if i > 0 {
			result += ", "
		}

		result += name
	}

	return result
}

func formatRecommendationEmploymentType(value string) string {

	switch value {

	case "full_time":
		return "full-time"

	case "part_time":
		return "part-time"

	default:
		return value
	}
}
