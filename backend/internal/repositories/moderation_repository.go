package repositories

// REPOSITORY layer: all SQL for job reports and job moderation.

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

var (
	ErrModerationJobNotReportable  = errors.New("job is not available for reporting")
	ErrModerationDuplicateReport   = errors.New("an active report already exists")
	ErrModerationNoCandidateRecord = errors.New("candidate profile does not exist")
	ErrModerationReportNotFound    = errors.New("report not found")
	ErrModerationReportNotPending  = errors.New("report is not pending")
	ErrModerationJobNotFound       = errors.New("job not found")
	ErrModerationJobNotHidden      = errors.New("job is not hidden")
)

type ModerationRepository struct {
	pool *pgxpool.Pool
}

func NewModerationRepository(pool *pgxpool.Pool) *ModerationRepository {
	return &ModerationRepository{pool: pool}
}

// -----------------------------------------------------------------------------
// Candidate side
// -----------------------------------------------------------------------------

// HasPendingReport reports whether the candidate already has an unresolved
// report against the job.
func (r *ModerationRepository) HasPendingReport(
	ctx context.Context,
	jobID string,
	reporterID string,
) (bool, error) {

	var exists bool

	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.job_reports
			WHERE job_id = $1::uuid
			  AND reporter_id = $2::uuid
			  AND status = 'pending'
		)
	`, jobID, reporterID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check pending report: %w", err)
	}

	return exists, nil
}

// CreateReport stores a report for a published, visible job.
func (r *ModerationRepository) CreateReport(
	ctx context.Context,
	jobID string,
	reporterID string,
	reason string,
	details string,
) (string, error) {

	var reportID string

	err := r.pool.QueryRow(ctx, `
		INSERT INTO public.job_reports (job_id, reporter_id, reason, details)
		SELECT j.id, $2::uuid, $3, NULLIF($4, '')
		FROM public.jobs AS j
		WHERE j.id = $1::uuid
		  AND j.status = 'published'
		  AND j.moderation_status = 'visible'
		RETURNING id::text
	`, jobID, reporterID, reason, details).Scan(&reportID)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrModerationJobNotReportable
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // one_pending_report_per_candidate_job_uidx
			return "", ErrModerationDuplicateReport
		case "23503": // reporter has no candidate_profiles row
			return "", ErrModerationNoCandidateRecord
		}
	}

	if err != nil {
		return "", fmt.Errorf("create job report: %w", err)
	}

	return reportID, nil
}

// ListCandidateReports returns the candidate's own reports, newest first.
func (r *ModerationRepository) ListCandidateReports(
	ctx context.Context,
	candidateID string,
) ([]models.CandidateJobReport, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			jr.id::text,
			jr.job_id::text,
			j.title,
			c.name,
			jr.reason,
			jr.status::text,
			jr.created_at
		FROM public.job_reports AS jr
		JOIN public.jobs AS j ON j.id = jr.job_id
		JOIN public.companies AS c ON c.id = j.company_id
		WHERE jr.reporter_id = $1::uuid
		ORDER BY jr.created_at DESC
	`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list candidate reports: %w", err)
	}
	defer rows.Close()

	reports := make([]models.CandidateJobReport, 0)

	for rows.Next() {
		var item models.CandidateJobReport

		if err := rows.Scan(
			&item.ID, &item.JobID, &item.JobTitle, &item.CompanyName,
			&item.Reason, &item.Status, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan candidate report: %w", err)
		}

		reports = append(reports, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read candidate reports: %w", err)
	}

	return reports, nil
}

// -----------------------------------------------------------------------------
// Admin side: review queue
// -----------------------------------------------------------------------------

// ListReports returns reports for the review queue. status is one of
// pending, dismissed, job_hidden or all.
func (r *ModerationRepository) ListReports(
	ctx context.Context,
	status string,
	limit int,
	offset int,
) ([]models.AdminJobReport, error) {

	rows, err := r.pool.Query(ctx, moderationReportSelect+`
		WHERE ($1 = 'all' OR jr.status::text = $1)
		ORDER BY jr.created_at DESC, jr.id
		LIMIT $2 OFFSET $3
	`, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}
	defer rows.Close()

	return moderationScanReports(rows)
}

// GetReport returns one report with its job and company context.
func (r *ModerationRepository) GetReport(
	ctx context.Context,
	reportID string,
) (models.AdminJobReport, error) {

	rows, err := r.pool.Query(ctx, moderationReportSelect+`
		WHERE jr.id = $1::uuid
	`, reportID)
	if err != nil {
		return models.AdminJobReport{}, fmt.Errorf("get report: %w", err)
	}
	defer rows.Close()

	reports, err := moderationScanReports(rows)
	if err != nil {
		return models.AdminJobReport{}, err
	}

	if len(reports) == 0 {
		return models.AdminJobReport{}, ErrModerationReportNotFound
	}

	return reports[0], nil
}

const moderationReportSelect = `
	SELECT
		jr.id::text,
		jr.job_id::text,
		j.title,
		j.status::text,
		j.moderation_status::text,
		c.id::text,
		c.name,
		c.verification_status::text,
		jr.reporter_id::text,
		COALESCE(p.full_name, ''),
		jr.reason,
		COALESCE(jr.details, ''),
		jr.status::text,
		COALESCE(jr.resolution_note, ''),
		jr.reviewed_at,
		jr.created_at,
		(
			SELECT COUNT(*)::int
			FROM public.job_reports AS pr
			WHERE pr.job_id = jr.job_id AND pr.status = 'pending'
		)
	FROM public.job_reports AS jr
	JOIN public.jobs AS j ON j.id = jr.job_id
	JOIN public.companies AS c ON c.id = j.company_id
	LEFT JOIN public.profiles AS p ON p.id = jr.reporter_id
`

func moderationScanReports(rows pgx.Rows) ([]models.AdminJobReport, error) {
	reports := make([]models.AdminJobReport, 0)

	for rows.Next() {
		var item models.AdminJobReport

		if err := rows.Scan(
			&item.ID, &item.JobID, &item.JobTitle, &item.JobStatus,
			&item.JobModerationStatus, &item.CompanyID, &item.CompanyName,
			&item.CompanyVerificationStatus, &item.ReporterID, &item.ReporterName,
			&item.Reason, &item.Details, &item.Status, &item.ResolutionNote,
			&item.ReviewedAt, &item.CreatedAt, &item.PendingReportsForJob,
		); err != nil {
			return nil, fmt.Errorf("scan report: %w", err)
		}

		reports = append(reports, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read reports: %w", err)
	}

	return reports, nil
}

// -----------------------------------------------------------------------------
// Admin side: decisions (each is one transaction)
// -----------------------------------------------------------------------------

// moderationLockPendingReport locks a report row and returns its job ID. It
// fails when the report does not exist or has already been resolved.
func moderationLockPendingReport(
	ctx context.Context,
	tx pgx.Tx,
	reportID string,
) (string, error) {

	var jobID, status string

	err := tx.QueryRow(ctx, `
		SELECT job_id::text, status::text
		FROM public.job_reports
		WHERE id = $1::uuid
		FOR UPDATE
	`, reportID).Scan(&jobID, &status)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrModerationReportNotFound
	}

	if err != nil {
		return "", fmt.Errorf("lock report: %w", err)
	}

	if status != models.ReportStatusPending {
		return "", ErrModerationReportNotPending
	}

	return jobID, nil
}

// moderationNotifyCompany sends the notification template to every active
// member of the company, inside the caller's transaction.
func moderationNotifyCompany(
	ctx context.Context,
	tx pgx.Tx,
	companyID string,
	template models.NewNotification,
) error {

	rows, err := tx.Query(ctx, `
		SELECT user_id::text
		FROM public.company_memberships
		WHERE company_id = $1::uuid AND status = 'active'
	`, companyID)
	if err != nil {
		return fmt.Errorf("list company members: %w", err)
	}

	memberIDs := make([]string, 0)

	for rows.Next() {
		var userID string

		if err := rows.Scan(&userID); err != nil {
			rows.Close()
			return fmt.Errorf("scan company member: %w", err)
		}

		memberIDs = append(memberIDs, userID)
	}

	rows.Close()

	if err := rows.Err(); err != nil {
		return fmt.Errorf("read company members: %w", err)
	}

	for _, memberID := range memberIDs {
		notification := template
		notification.RecipientID = memberID

		if err := InsertNotification(ctx, tx, notification); err != nil {
			return err
		}
	}

	return nil
}

// DismissReport resolves a pending report without hiding the job.
func (r *ModerationRepository) DismissReport(
	ctx context.Context,
	adminID string,
	reportID string,
	note string,
) error {

	return WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		jobID, err := moderationLockPendingReport(ctx, tx, reportID)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			UPDATE public.job_reports
			SET status = 'dismissed',
			    reviewed_by = $2::uuid,
			    reviewed_at = now(),
			    resolution_note = NULLIF($3, '')
			WHERE id = $1::uuid
		`, reportID, adminID, note); err != nil {
			return fmt.Errorf("dismiss report: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO public.job_moderation_actions
				(job_id, report_id, action, admin_user_id, reason)
			VALUES
				($1::uuid, $2::uuid, 'dismiss_report', $3::uuid, NULLIF($4, ''))
		`, jobID, reportID, adminID, note); err != nil {
			return fmt.Errorf("record dismissal: %w", err)
		}

		return nil
	})
}

// HideJobForReport hides the reported job, resolves this report and every other
// pending report on the same job, records the decision and notifies the
// company's active members using the notification template.
func (r *ModerationRepository) HideJobForReport(
	ctx context.Context,
	adminID string,
	reportID string,
	reason string,
	notification models.NewNotification,
) error {

	return WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		jobID, err := moderationLockPendingReport(ctx, tx, reportID)
		if err != nil {
			return err
		}

		var companyID string
		var wasVisible bool

		// Lock the job row so a concurrent decision cannot interleave.
		err = tx.QueryRow(ctx, `
			SELECT company_id::text, moderation_status = 'visible'
			FROM public.jobs
			WHERE id = $1::uuid
			FOR UPDATE
		`, jobID).Scan(&companyID, &wasVisible)
		if err != nil {
			return fmt.Errorf("lock job: %w", err)
		}

		if wasVisible {
			if _, err := tx.Exec(ctx, `
				UPDATE public.jobs
				SET moderation_status = 'hidden'
				WHERE id = $1::uuid
			`, jobID); err != nil {
				return fmt.Errorf("hide job: %w", err)
			}
		}

		// This report and all other pending reports about the same job are
		// resolved by the same decision.
		if _, err := tx.Exec(ctx, `
			UPDATE public.job_reports
			SET status = 'job_hidden',
			    reviewed_by = $2::uuid,
			    reviewed_at = now(),
			    resolution_note = $3
			WHERE job_id = $1::uuid AND status = 'pending'
		`, jobID, adminID, reason); err != nil {
			return fmt.Errorf("resolve reports: %w", err)
		}

		// The decision is always retained, even if the job was already hidden.
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.job_moderation_actions
				(job_id, report_id, action, admin_user_id, reason)
			VALUES
				($1::uuid, $2::uuid, 'hide_job', $3::uuid, $4)
		`, jobID, reportID, adminID, reason); err != nil {
			return fmt.Errorf("record hide decision: %w", err)
		}

		if wasVisible {
			return moderationNotifyCompany(ctx, tx, companyID, notification)
		}

		return nil
	})
}

// GetJobSummary returns the job's title, company and moderation state.
func (r *ModerationRepository) GetJobSummary(
	ctx context.Context,
	jobID string,
) (models.ModeratedJobSummary, error) {

	var summary models.ModeratedJobSummary

	err := r.pool.QueryRow(ctx, `
		SELECT id::text, title, company_id::text, moderation_status::text
		FROM public.jobs
		WHERE id = $1::uuid
	`, jobID).Scan(
		&summary.JobID, &summary.Title, &summary.CompanyID, &summary.ModerationStatus,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.ModeratedJobSummary{}, ErrModerationJobNotFound
	}

	if err != nil {
		return models.ModeratedJobSummary{}, fmt.Errorf("get job summary: %w", err)
	}

	return summary, nil
}

// RestoreJob makes a hidden job visible again, records the decision and
// notifies the company's active members. The job's lifecycle status is not
// changed.
func (r *ModerationRepository) RestoreJob(
	ctx context.Context,
	adminID string,
	jobID string,
	reason string,
	notification models.NewNotification,
) error {

	return WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		var companyID, moderationStatus string

		err := tx.QueryRow(ctx, `
			SELECT company_id::text, moderation_status::text
			FROM public.jobs
			WHERE id = $1::uuid
			FOR UPDATE
		`, jobID).Scan(&companyID, &moderationStatus)

		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModerationJobNotFound
		}

		if err != nil {
			return fmt.Errorf("lock job: %w", err)
		}

		if moderationStatus != "hidden" {
			return ErrModerationJobNotHidden
		}

		if _, err := tx.Exec(ctx, `
			UPDATE public.jobs
			SET moderation_status = 'visible'
			WHERE id = $1::uuid
		`, jobID); err != nil {
			return fmt.Errorf("restore job: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO public.job_moderation_actions
				(job_id, action, admin_user_id, reason)
			VALUES
				($1::uuid, 'restore_job', $2::uuid, NULLIF($3, ''))
		`, jobID, adminID, reason); err != nil {
			return fmt.Errorf("record restore decision: %w", err)
		}

		return moderationNotifyCompany(ctx, tx, companyID, notification)
	})
}

// ListHiddenJobs returns the vacancies that are currently hidden, together
// with the time and reason of the latest hide decision.
func (r *ModerationRepository) ListHiddenJobs(
	ctx context.Context,
) ([]models.HiddenJob, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			j.id::text,
			j.title,
			c.name,
			j.status::text,
			a.created_at,
			COALESCE(a.reason, '')
		FROM public.jobs AS j
		JOIN public.companies AS c ON c.id = j.company_id
		LEFT JOIN LATERAL (
			SELECT jma.created_at, jma.reason
			FROM public.job_moderation_actions AS jma
			WHERE jma.job_id = j.id AND jma.action = 'hide_job'
			ORDER BY jma.created_at DESC
			LIMIT 1
		) AS a ON TRUE
		WHERE j.moderation_status = 'hidden'
		ORDER BY a.created_at DESC NULLS LAST, j.id
	`)
	if err != nil {
		return nil, fmt.Errorf("list hidden jobs: %w", err)
	}
	defer rows.Close()

	jobs := make([]models.HiddenJob, 0)

	for rows.Next() {
		var item models.HiddenJob

		if err := rows.Scan(
			&item.JobID, &item.Title, &item.CompanyName,
			&item.JobStatus, &item.HiddenAt, &item.Reason,
		); err != nil {
			return nil, fmt.Errorf("scan hidden job: %w", err)
		}

		jobs = append(jobs, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read hidden jobs: %w", err)
	}

	return jobs, nil
}

// ListModerationHistory returns every retained decision about a job, newest
// first.
func (r *ModerationRepository) ListModerationHistory(
	ctx context.Context,
	jobID string,
) ([]models.ModerationAction, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			jma.id::text,
			jma.action::text,
			COALESCE(jma.reason, ''),
			COALESCE(jma.report_id::text, ''),
			COALESCE(p.full_name, ''),
			COALESCE(u.email, ''),
			jma.created_at
		FROM public.job_moderation_actions AS jma
		LEFT JOIN public.profiles AS p ON p.id = jma.admin_user_id
		LEFT JOIN auth.users AS u ON u.id = jma.admin_user_id
		WHERE jma.job_id = $1::uuid
		ORDER BY jma.created_at DESC, jma.id
	`, jobID)
	if err != nil {
		return nil, fmt.Errorf("list moderation history: %w", err)
	}
	defer rows.Close()

	actions := make([]models.ModerationAction, 0)

	for rows.Next() {
		var item models.ModerationAction

		if err := rows.Scan(
			&item.ID, &item.Action, &item.Reason, &item.ReportID,
			&item.AdminName, &item.AdminEmail, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan moderation action: %w", err)
		}

		actions = append(actions, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read moderation history: %w", err)
	}

	return actions, nil
}
