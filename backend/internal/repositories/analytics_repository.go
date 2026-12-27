// MVC layer: MODEL (data access) - aggregate queries for recruiter analytics.
package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

type AnalyticsRepository struct {
	pool *pgxpool.Pool
}

func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{pool: pool}
}

// PerJob returns every vacancy of the company (optionally just one) with its
// real application counts per current stage. Vacancies without applications
// are included with zero counts.
func (r *AnalyticsRepository) PerJob(
	ctx context.Context,
	companyID string,
	jobID string,
) ([]models.JobStageCounts, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			j.id::text,
			j.title,
			j.status::text,
			COUNT(a.id)::int,
			COUNT(a.id) FILTER (WHERE a.status = 'submitted')::int,
			COUNT(a.id) FILTER (WHERE a.status = 'under_review')::int,
			COUNT(a.id) FILTER (WHERE a.status = 'shortlisted')::int,
			COUNT(a.id) FILTER (WHERE a.status = 'rejected')::int,
			COUNT(a.id) FILTER (WHERE a.status NOT IN
				('submitted', 'under_review', 'shortlisted', 'rejected'))::int
		FROM public.jobs AS j
		LEFT JOIN public.applications AS a ON a.job_id = j.id
		WHERE j.company_id = $1::uuid
		  AND ($2 = '' OR j.id::text = $2)
		GROUP BY j.id, j.title, j.status, j.created_at
		ORDER BY j.created_at DESC, j.id
	`, companyID, jobID)
	if err != nil {
		return nil, fmt.Errorf("analytics per vacancy: %w", err)
	}
	defer rows.Close()

	items := make([]models.JobStageCounts, 0)

	for rows.Next() {
		var it models.JobStageCounts

		if err := rows.Scan(&it.JobID, &it.Title, &it.Status, &it.Total, &it.Submitted,
			&it.UnderReview, &it.Shortlisted, &it.Rejected, &it.Other); err != nil {
			return nil, fmt.Errorf("scan analytics row: %w", err)
		}

		items = append(items, it)
	}

	return items, rows.Err()
}

// VacanciesByStatus counts vacancies per lifecycle state.
func (r *AnalyticsRepository) VacanciesByStatus(
	ctx context.Context,
	companyID string,
	jobID string,
) (map[string]int, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT status::text, COUNT(*)::int
		FROM public.jobs
		WHERE company_id = $1::uuid AND ($2 = '' OR id::text = $2)
		GROUP BY status
	`, companyID, jobID)
	if err != nil {
		return nil, fmt.Errorf("analytics vacancies by status: %w", err)
	}
	defer rows.Close()

	counts := map[string]int{}

	for rows.Next() {
		var status string
		var n int

		if err := rows.Scan(&status, &n); err != nil {
			return nil, fmt.Errorf("scan vacancy status count: %w", err)
		}

		counts[status] = n
	}

	return counts, rows.Err()
}

// DailyApplications returns the number of applications received on each of the
// last 30 days (UTC), including days with zero applications.
func (r *AnalyticsRepository) DailyApplications(
	ctx context.Context,
	companyID string,
	jobID string,
) ([]models.DailyApplicationCount, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT to_char(d::date, 'YYYY-MM-DD'), COALESCE(c.n, 0)::int
		FROM generate_series(
			((now() AT TIME ZONE 'UTC')::date - 29)::timestamp,
			(now() AT TIME ZONE 'UTC')::date::timestamp,
			interval '1 day'
		) AS d
		LEFT JOIN (
			SELECT (a.submitted_at AT TIME ZONE 'UTC')::date AS day, COUNT(*)::int AS n
			FROM public.applications AS a
			JOIN public.jobs AS j ON j.id = a.job_id
			WHERE j.company_id = $1::uuid AND ($2 = '' OR j.id::text = $2)
			GROUP BY 1
		) AS c ON c.day = d::date
		ORDER BY d
	`, companyID, jobID)
	if err != nil {
		return nil, fmt.Errorf("analytics daily applications: %w", err)
	}
	defer rows.Close()

	days := make([]models.DailyApplicationCount, 0, 30)

	for rows.Next() {
		var day models.DailyApplicationCount

		if err := rows.Scan(&day.Date, &day.Count); err != nil {
			return nil, fmt.Errorf("scan daily count: %w", err)
		}

		days = append(days, day)
	}

	return days, rows.Err()
}
