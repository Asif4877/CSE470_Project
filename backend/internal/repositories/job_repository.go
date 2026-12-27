package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

var (
	ErrJobUnavailable   = errors.New("job is not available for saving")
	ErrSavedJobNotFound = errors.New("saved job not found")
)

type JobRepository struct {
	pool *pgxpool.Pool
}

func NewJobRepository(pool *pgxpool.Pool) *JobRepository {
	return &JobRepository{
		pool: pool,
	}
}

// ListPublished preserves the original repository method.
// Existing code and tests can continue using it.
func (r *JobRepository) ListPublished(
	ctx context.Context,
	limit int32,
	offset int64,
) ([]models.JobListItem, error) {

	return r.SearchPublished(
		ctx,
		models.JobSearchFilters{},
		limit,
		offset,
	)
}

// SearchPublished returns visible, published and non-expired
// jobs from verified companies, applying optional search filters.
func (r *JobRepository) SearchPublished(
	ctx context.Context,
	filters models.JobSearchFilters,
	limit int32,
	offset int64,
) ([]models.JobListItem, error) {

	const query = `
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
					SELECT s.name
					FROM public.job_skills AS js
					JOIN public.skills AS s
						ON s.id = js.skill_id
					WHERE js.job_id = j.id
						AND js.is_required = TRUE
					ORDER BY s.name
				),
				ARRAY[]::text[]
			),

			j.application_deadline,
			COALESCE(j.published_at, j.created_at),

			COALESCE(j.requirements, ''),
			j.salary_min::float8,
			j.salary_max::float8,
			COALESCE(j.salary_currency::text, '')

		FROM public.jobs AS j

		INNER JOIN public.companies AS c
			ON c.id = j.company_id

		LEFT JOIN public.departments AS d
			ON d.id = j.department_id

		WHERE
			j.status = 'published'
			AND j.moderation_status = 'visible'
			AND c.verification_status = 'verified'
			AND j.application_deadline > NOW()

			-- Keyword search.
			AND (
				$1 = ''
				OR to_tsvector(
					'english',
					COALESCE(j.title, '') || ' ' ||
					COALESCE(j.description, '')
				) @@ websearch_to_tsquery('english', $1)
				OR strpos(LOWER(j.title), LOWER($1)) > 0
				OR strpos(LOWER(j.description), LOWER($1)) > 0
				OR strpos(LOWER(c.name), LOWER($1)) > 0
			)

			-- Location filter.
			AND (
				$2 = ''
				OR strpos(
					LOWER(
						COALESCE(j.city, '') || ' ' ||
						COALESCE(j.country, '')
					),
					LOWER($2)
				) > 0
			)

			-- Employment type filter.
			AND (
				$3 = ''
				OR j.employment_type::text = $3
			)

			-- Required skill filter.
			AND (
    			NULLIF($4, '') IS NULL
    			OR EXISTS (
        			SELECT 1
        			FROM public.job_skills AS js
        			WHERE js.job_id = j.id
            			AND js.skill_id = NULLIF($4, '')::uuid
            			AND js.is_required = TRUE
    			)
			)

			-- Earliest deadline.
			AND (
				$5::timestamptz IS NULL
				OR j.application_deadline >= $5
			)

			-- Latest deadline (exclusive next-day boundary).
			AND (
				$6::timestamptz IS NULL
				OR j.application_deadline < $6
			)

		ORDER BY
			COALESCE(j.published_at, j.created_at) DESC,
			j.id

		LIMIT $7
		OFFSET $8;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		filters.Keyword,
		filters.Location,
		filters.EmploymentType,
		filters.SkillID,
		filters.DeadlineFrom,
		filters.DeadlineToExclusive,
		limit,
		offset,
	)

	if err != nil {
		return nil, fmt.Errorf("search published jobs: %w", err)
	}

	defer rows.Close()

	jobs := make([]models.JobListItem, 0)

	for rows.Next() {
		var job models.JobListItem

		err := rows.Scan(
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
			&job.Requirements,
			&job.SalaryMin,
			&job.SalaryMax,
			&job.SalaryCurrency,
		)

		if err != nil {
			return nil, fmt.Errorf("scan searched job: %w", err)
		}

		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate searched jobs: %w", err)
	}

	return jobs, nil
}

// ListSavedJobs retrieves all jobs bookmarked by a candidate.
//
// Unlike the public search endpoint, this deliberately includes
// closed, expired, archived and hidden jobs so candidates can
// see that their saved jobs are no longer available.
func (r *JobRepository) ListSavedJobs(
	ctx context.Context,
	candidateID string,
) ([]models.SavedJobListItem, error) {

	const query = `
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
					SELECT s.name
					FROM public.job_skills AS js
					JOIN public.skills AS s
						ON s.id = js.skill_id
					WHERE js.job_id = j.id
						AND js.is_required = TRUE
					ORDER BY s.name
				),
				ARRAY[]::text[]
			),

			j.application_deadline,
			COALESCE(j.published_at, j.created_at),

			j.status::text,
			j.moderation_status::text,
			c.verification_status::text,

			(
				j.status = 'published'
				AND j.moderation_status = 'visible'
				AND j.application_deadline > NOW()
				AND c.verification_status = 'verified'
			) AS is_open,

			sj.saved_at

		FROM public.saved_jobs AS sj

		INNER JOIN public.jobs AS j
			ON j.id = sj.job_id

		INNER JOIN public.companies AS c
			ON c.id = j.company_id

		LEFT JOIN public.departments AS d
			ON d.id = j.department_id

		WHERE sj.candidate_id = $1

		ORDER BY sj.saved_at DESC, j.id;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		candidateID,
	)

	if err != nil {
		return nil, fmt.Errorf("query saved jobs: %w", err)
	}

	defer rows.Close()

	jobs := make([]models.SavedJobListItem, 0)

	for rows.Next() {
		var item models.SavedJobListItem

		err := rows.Scan(
			&item.ID,
			&item.CompanyID,
			&item.CompanyName,
			&item.Title,
			&item.Description,
			&item.EmploymentType,
			&item.WorkplaceType,
			&item.City,
			&item.Country,
			&item.DepartmentID,
			&item.DepartmentName,
			&item.RequiredSkills,
			&item.ApplicationDeadline,
			&item.PublishedAt,
			&item.JobStatus,
			&item.ModerationStatus,
			&item.CompanyVerificationStatus,
			&item.IsOpen,
			&item.SavedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan saved job: %w", err)
		}

		jobs = append(jobs, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate saved jobs: %w", err)
	}

	return jobs, nil
}

// SaveJob inserts a bookmark if the job is currently open.
//
// Returns true when a new bookmark is created.
// Returns false when the candidate already saved the job.
func (r *JobRepository) SaveJob(
	ctx context.Context,
	candidateID string,
	jobID string,
) (bool, error) {

	tx, err := r.pool.Begin(ctx)

	if err != nil {
		return false, fmt.Errorf("begin save job transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	// Ensure the candidate profile exists.
	_, err = tx.Exec(ctx, `
		INSERT INTO public.candidate_profiles (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING;
	`, candidateID)

	if err != nil {
		return false, fmt.Errorf("ensure candidate profile: %w", err)
	}

	// Insert only if the job is currently available.
	var insertedJobID string

	err = tx.QueryRow(ctx, `
		INSERT INTO public.saved_jobs (
			candidate_id,
			job_id
		)

		SELECT
			$1,
			j.id

		FROM public.jobs AS j

		INNER JOIN public.companies AS c
			ON c.id = j.company_id

		WHERE
			j.id = $2
			AND j.status = 'published'
			AND j.moderation_status = 'visible'
			AND j.application_deadline > NOW()
			AND c.verification_status = 'verified'

		ON CONFLICT (candidate_id, job_id) DO NOTHING

		RETURNING job_id::text;
	`,
		candidateID,
		jobID,
	).Scan(&insertedJobID)

	if errors.Is(err, pgx.ErrNoRows) {

		// No row was inserted. Determine whether the job
		// was already saved or is no longer available.
		var alreadySaved bool

		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM public.saved_jobs
				WHERE candidate_id = $1
					AND job_id = $2
			);
		`, candidateID, jobID).Scan(&alreadySaved)

		if err != nil {
			return false, fmt.Errorf("check existing saved job: %w", err)
		}

		if alreadySaved {
			if err := tx.Commit(ctx); err != nil {
				return false, fmt.Errorf("commit existing bookmark: %w", err)
			}

			return false, nil
		}

		return false, ErrJobUnavailable
	}

	if err != nil {
		return false, fmt.Errorf("save job: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit saved job: %w", err)
	}

	return true, nil
}

// UnsaveJob removes a candidate's bookmark.
func (r *JobRepository) UnsaveJob(
	ctx context.Context,
	candidateID string,
	jobID string,
) error {

	result, err := r.pool.Exec(ctx, `
		DELETE FROM public.saved_jobs
		WHERE candidate_id = $1
			AND job_id = $2;
	`,
		candidateID,
		jobID,
	)

	if err != nil {
		return fmt.Errorf("remove saved job: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrSavedJobNotFound
	}

	return nil
}
