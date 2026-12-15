package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

// GetRecommendationData retrieves the authenticated candidate's profile,
// skills, previous application patterns, and currently available jobs.
// Jobs already applied to are excluded because applications are unique
// per candidate and job in this project's database schema.
func (r *JobRepository) GetRecommendationData(
	ctx context.Context,
	candidateID string,
) (models.CandidateRecommendationData, error) {

	data := models.CandidateRecommendationData{
		Skills:              make([]models.CandidateSkill, 0),
		ApplicationPatterns: make([]models.PreviousApplicationPattern, 0),
		Jobs:                make([]models.RecommendationJobData, 0),
	}

	// ------------------------------------------------------------
	// 1. CANDIDATE DEPARTMENT AND GRADUATION YEAR
	// ------------------------------------------------------------

	err := r.pool.QueryRow(ctx, `
		SELECT
			COALESCE(cp.department_id::text, ''),
			COALESCE(d.name, ''),
			COALESCE(cp.graduation_year, 0)::smallint

		FROM public.profiles AS p

		LEFT JOIN public.candidate_profiles AS cp
			ON cp.user_id = p.id

		LEFT JOIN public.departments AS d
			ON d.id = cp.department_id

		WHERE p.id = $1
	`, candidateID).Scan(
		&data.DepartmentID,
		&data.DepartmentName,
		&data.GraduationYear,
	)

	if err != nil {
		return data, fmt.Errorf(
			"load candidate recommendation profile: %w",
			err,
		)
	}

	// ------------------------------------------------------------
	// 2. CANDIDATE SKILLS
	// ------------------------------------------------------------

	skillRows, err := r.pool.Query(ctx, `
		SELECT
			cs.skill_id::text,
			s.name,
			COALESCE(s.category, ''),
			COALESCE(cs.proficiency_level, ''),
			COALESCE(cs.years_experience, 0)::double precision

		FROM public.candidate_skills AS cs

		INNER JOIN public.skills AS s
			ON s.id = cs.skill_id

		WHERE cs.candidate_id = $1

		ORDER BY s.name
	`, candidateID)

	if err != nil {
		return data, fmt.Errorf(
			"load candidate recommendation skills: %w",
			err,
		)
	}

	for skillRows.Next() {

		var skill models.CandidateSkill

		if err := skillRows.Scan(
			&skill.SkillID,
			&skill.Name,
			&skill.Category,
			&skill.ProficiencyLevel,
			&skill.YearsExperience,
		); err != nil {

			skillRows.Close()

			return data, fmt.Errorf(
				"scan candidate recommendation skill: %w",
				err,
			)
		}

		data.Skills = append(data.Skills, skill)
	}

	if err := skillRows.Err(); err != nil {

		skillRows.Close()

		return data, fmt.Errorf(
			"iterate candidate recommendation skills: %w",
			err,
		)
	}

	skillRows.Close()

	// ------------------------------------------------------------
	// 3. PREVIOUS APPLICATION PATTERNS
	// ------------------------------------------------------------

	// Each row groups previous applications by the department
	// and employment type of the jobs the candidate applied to.

	patternRows, err := r.pool.Query(ctx, `
		SELECT
			COALESCE(j.department_id::text, ''),
			j.employment_type::text,
			COUNT(*)::bigint

		FROM public.applications AS a

		INNER JOIN public.jobs AS j
			ON j.id = a.job_id

		WHERE a.candidate_id = $1

		GROUP BY
			j.department_id,
			j.employment_type

		ORDER BY
			COALESCE(j.department_id::text, ''),
			j.employment_type::text
	`, candidateID)

	if err != nil {
		return data, fmt.Errorf(
			"load previous application patterns: %w",
			err,
		)
	}

	for patternRows.Next() {

		var pattern models.PreviousApplicationPattern

		if err := patternRows.Scan(
			&pattern.DepartmentID,
			&pattern.EmploymentType,
			&pattern.Count,
		); err != nil {

			patternRows.Close()

			return data, fmt.Errorf(
				"scan previous application pattern: %w",
				err,
			)
		}

		data.ApplicationPatterns = append(
			data.ApplicationPatterns,
			pattern,
		)

		data.TotalPreviousApplications += pattern.Count
	}

	if err := patternRows.Err(); err != nil {

		patternRows.Close()

		return data, fmt.Errorf(
			"iterate previous application patterns: %w",
			err,
		)
	}

	patternRows.Close()

	// ------------------------------------------------------------
	// 4. AVAILABLE JOBS AND THEIR SKILL TAGS
	// ------------------------------------------------------------

	// These conditions match the availability rules used by Job Search:
	//
	// - Published jobs only.
	// - Visible jobs only.
	// - Verified companies only.
	// - Application deadline must still be in the future.
	// - Jobs already applied to are excluded.

	jobRows, err := r.pool.Query(ctx, `
		SELECT
			j.id::text,
			j.company_id::text,
			c.name,
			j.title,
			j.description,
			j.employment_type::text,
			j.workplace_type::text,
			COALESCE(j.city, ''),
			COALESCE(j.country, ''),
			COALESCE(j.department_id::text, ''),
			COALESCE(d.name, ''),

			COALESCE(
				ARRAY(
					SELECT required_skill.name

					FROM public.job_skills AS required_tag

					INNER JOIN public.skills AS required_skill
						ON required_skill.id = required_tag.skill_id

					WHERE required_tag.job_id = j.id
						AND required_tag.is_required = TRUE

					ORDER BY required_skill.name
				),
				ARRAY[]::text[]
			),

			j.application_deadline,
			COALESCE(j.published_at, j.created_at),

			j.eligible_graduation_year_from,
			j.eligible_graduation_year_to,

			js.skill_id::text,
			s.name,
			COALESCE(js.is_required, FALSE),
			COALESCE(js.match_weight, 1.0)::double precision

		FROM public.jobs AS j

		INNER JOIN public.companies AS c
			ON c.id = j.company_id

		LEFT JOIN public.departments AS d
			ON d.id = j.department_id

		LEFT JOIN public.job_skills AS js
			ON js.job_id = j.id

		LEFT JOIN public.skills AS s
			ON s.id = js.skill_id

		WHERE
			j.status = 'published'
			AND j.moderation_status = 'visible'
			AND c.verification_status = 'verified'
			AND j.application_deadline > NOW()

			AND NOT EXISTS (
				SELECT 1

				FROM public.applications AS a

				WHERE a.job_id = j.id
					AND a.candidate_id = $1
			)

		ORDER BY
			COALESCE(j.published_at, j.created_at) DESC,
			j.id,
			s.name
	`, candidateID)

	if err != nil {
		return data, fmt.Errorf(
			"load recommendation jobs: %w",
			err,
		)
	}

	defer jobRows.Close()

	// A job may have multiple skill rows. Group them into one job.

	jobIndexes := make(map[string]int)

	for jobRows.Next() {

		var job models.RecommendationJobData

		// These database fields are nullable.
		var eligibleFrom pgtype.Int2
		var eligibleTo pgtype.Int2

		var skillID pgtype.Text
		var skillName pgtype.Text

		var isRequired bool
		var matchWeight float64

		err := jobRows.Scan(
			&job.ID,
			&job.CompanyID,
			&job.CompanyName,
			&job.Title,
			&job.Description,
			&job.EmploymentType,
			&job.WorkplaceType,
			&job.City,
			&job.Country,
			&job.DepartmentID,
			&job.DepartmentName,
			&job.RequiredSkills,
			&job.ApplicationDeadline,
			&job.PublishedAt,
			&eligibleFrom,
			&eligibleTo,
			&skillID,
			&skillName,
			&isRequired,
			&matchWeight,
		)

		if err != nil {
			return data, fmt.Errorf(
				"scan recommendation job: %w",
				err,
			)
		}

		index, exists := jobIndexes[job.ID]

		if !exists {

			job.Skills = make(
				[]models.RecommendationSkill,
				0,
			)

			if eligibleFrom.Valid {

				value := eligibleFrom.Int16

				job.EligibleGraduationYearFrom = &value
			}

			if eligibleTo.Valid {

				value := eligibleTo.Int16

				job.EligibleGraduationYearTo = &value
			}

			data.Jobs = append(data.Jobs, job)

			index = len(data.Jobs) - 1

			jobIndexes[job.ID] = index
		}

		// LEFT JOIN produces NULL skill fields for a job without
		// skill tags. Such jobs are still retained.

		if skillID.Valid && skillName.Valid {

			data.Jobs[index].Skills = append(
				data.Jobs[index].Skills,
				models.RecommendationSkill{
					SkillID:     skillID.String,
					Name:        skillName.String,
					IsRequired:  isRequired,
					MatchWeight: matchWeight,
				},
			)
		}
	}

	if err := jobRows.Err(); err != nil {
		return data, fmt.Errorf(
			"iterate recommendation jobs: %w",
			err,
		)
	}

	return data, nil
}
