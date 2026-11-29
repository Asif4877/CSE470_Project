package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

type JobRepository struct {
	pool *pgxpool.Pool
}

func NewJobRepository(pool *pgxpool.Pool) *JobRepository {
	return &JobRepository{
		pool: pool,
	}
}

func (r *JobRepository) ListPublished(
	ctx context.Context,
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
            j.application_deadline,
            COALESCE(j.published_at, j.created_at)

        FROM public.jobs AS j

        INNER JOIN public.companies AS c
            ON c.id = j.company_id

        WHERE
            j.status = 'published'
            AND j.moderation_status = 'visible'
            AND c.verification_status = 'verified'
            AND j.application_deadline > NOW()

        ORDER BY
            COALESCE(j.published_at, j.created_at) DESC,
            j.id

        LIMIT $1
        OFFSET $2;
    `

	rows, err := r.pool.Query(ctx, query, limit, offset)

	if err != nil {
		return nil, fmt.Errorf("query published jobs: %w", err)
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
			&job.ApplicationDeadline,
			&job.PublishedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan job record: %w", err)
		}

		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate job records: %w", err)
	}

	return jobs, nil
}
