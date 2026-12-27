// MVC layer: MODEL (data access) - SQL for the recruiter's view of applications.
// Every query is scoped to one company (jobs.company_id), so a recruiter can
// never read or change another company's applications.
package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

var ErrApplicantNotFound = errors.New("application not found")

type RecruiterApplicationRepository struct {
	pool *pgxpool.Pool
}

func NewRecruiterApplicationRepository(pool *pgxpool.Pool) *RecruiterApplicationRepository {
	return &RecruiterApplicationRepository{pool: pool}
}

// List returns the company's applications that match the filters.
func (r *RecruiterApplicationRepository) List(
	ctx context.Context,
	companyID string,
	f models.RecruiterApplicationFilters,
	limit int,
	offset int,
) ([]models.RecruiterApplicationListItem, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			a.id::text,
			j.id::text,
			j.title,
			a.candidate_id::text,
			COALESCE(p.full_name, ''),
			COALESCE(u.email, ''),
			COALESCE((
				SELECT e.institution
				FROM public.candidate_educations AS e
				WHERE e.candidate_id = a.candidate_id
				ORDER BY e.graduation_year DESC NULLS LAST, e.end_date DESC NULLS LAST, e.created_at DESC
				LIMIT 1
			), ''),
			COALESCE(d.name, ''),
			cp.graduation_year::int,
			a.status::text,
			a.submitted_at,
			TRUE
		FROM public.applications AS a
		JOIN public.jobs AS j ON j.id = a.job_id
		JOIN public.profiles AS p ON p.id = a.candidate_id
		LEFT JOIN auth.users AS u ON u.id = a.candidate_id
		LEFT JOIN public.candidate_profiles AS cp ON cp.user_id = a.candidate_id
		LEFT JOIN public.departments AS d ON d.id = cp.department_id
		WHERE j.company_id = $1::uuid
		  AND ($2 = '' OR j.id::text = $2)
		  AND ($3 = '' OR a.status::text = $3)
		  AND ($4::timestamptz IS NULL OR a.submitted_at >= $4::timestamptz)
		  AND ($5::timestamptz IS NULL OR a.submitted_at < $5::timestamptz)
		  AND ($6 = ''
		       OR strpos(LOWER(COALESCE(p.full_name, '')), LOWER($6)) > 0
		       OR strpos(LOWER(COALESCE(u.email, '')), LOWER($6)) > 0
		       OR EXISTS (
		            SELECT 1 FROM public.candidate_educations AS e
		            WHERE e.candidate_id = a.candidate_id
		              AND strpos(LOWER(e.institution), LOWER($6)) > 0)
		       OR EXISTS (
		            SELECT 1 FROM public.candidate_skills AS cs
		            JOIN public.skills AS s ON s.id = cs.skill_id
		            WHERE cs.candidate_id = a.candidate_id
		              AND strpos(LOWER(s.name), LOWER($6)) > 0))
		ORDER BY
			CASE WHEN $7 THEN a.submitted_at END ASC,
			CASE WHEN NOT $7 THEN a.submitted_at END DESC,
			a.id
		LIMIT $8 OFFSET $9
	`, companyID, f.JobID, f.Status, f.SubmittedFrom, f.SubmittedToExcl,
		f.Keyword, f.OldestFirst, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list recruiter applications: %w", err)
	}
	defer rows.Close()

	items := make([]models.RecruiterApplicationListItem, 0)

	for rows.Next() {
		var it models.RecruiterApplicationListItem

		if err := rows.Scan(
			&it.ID, &it.JobID, &it.JobTitle, &it.CandidateID, &it.CandidateName,
			&it.CandidateEmail, &it.University, &it.Department, &it.GraduationYear,
			&it.Status, &it.SubmittedAt, &it.HasResume,
		); err != nil {
			return nil, fmt.Errorf("scan recruiter application: %w", err)
		}

		items = append(items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read recruiter applications: %w", err)
	}

	return items, nil
}

// StatusCounts counts the company's applications per current status, optionally
// for one vacancy.
func (r *RecruiterApplicationRepository) StatusCounts(
	ctx context.Context,
	companyID string,
	jobID string,
) (map[string]int, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT a.status::text, COUNT(*)::int
		FROM public.applications AS a
		JOIN public.jobs AS j ON j.id = a.job_id
		WHERE j.company_id = $1::uuid
		  AND ($2 = '' OR j.id::text = $2)
		GROUP BY a.status
	`, companyID, jobID)
	if err != nil {
		return nil, fmt.Errorf("count applications by status: %w", err)
	}
	defer rows.Close()

	counts := map[string]int{}

	for rows.Next() {
		var status string
		var n int

		if err := rows.Scan(&status, &n); err != nil {
			return nil, fmt.Errorf("scan status count: %w", err)
		}

		counts[status] = n
	}

	return counts, rows.Err()
}

// Get returns the full applicant view, or nil when the application does not
// belong to the company.
func (r *RecruiterApplicationRepository) Get(
	ctx context.Context,
	companyID string,
	applicationID string,
) (*models.RecruiterApplicationDetail, error) {

	var d models.RecruiterApplicationDetail
	var resumeName *string
	var resumeSize *int64
	var departmentName string

	err := r.pool.QueryRow(ctx, `
		SELECT
			a.id::text, j.id::text, j.title, c.name, a.status::text,
			COALESCE(a.cover_letter, ''), a.submitted_at, a.updated_at,
			a.candidate_id::text,
			COALESCE(p.full_name, ''), COALESCE(u.email, ''), COALESCE(p.phone, ''),
			COALESCE(cp.headline, ''), COALESCE(cp.summary, ''),
			COALESCE(dep.name, ''), cp.graduation_year::int,
			COALESCE(cp.city, ''), COALESCE(cp.country, ''),
			COALESCE(cp.years_experience, 0)::float8,
			r.original_filename, r.size_bytes
		FROM public.applications AS a
		JOIN public.jobs AS j ON j.id = a.job_id
		JOIN public.companies AS c ON c.id = j.company_id
		JOIN public.profiles AS p ON p.id = a.candidate_id
		LEFT JOIN auth.users AS u ON u.id = a.candidate_id
		LEFT JOIN public.candidate_profiles AS cp ON cp.user_id = a.candidate_id
		LEFT JOIN public.departments AS dep ON dep.id = cp.department_id
		LEFT JOIN public.candidate_resumes AS r ON r.id = a.resume_id
		WHERE a.id = $1::uuid AND j.company_id = $2::uuid
	`, applicationID, companyID).Scan(
		&d.ID, &d.JobID, &d.JobTitle, &d.CompanyName, &d.Status,
		&d.CoverLetter, &d.SubmittedAt, &d.UpdatedAt,
		&d.Candidate.ID,
		&d.Candidate.Name, &d.Candidate.Email, &d.Candidate.Phone,
		&d.Candidate.Headline, &d.Candidate.Summary,
		&departmentName, &d.Candidate.GraduationYear,
		&d.Candidate.City, &d.Candidate.Country, &d.Candidate.YearsExperience,
		&resumeName, &resumeSize,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get recruiter application: %w", err)
	}

	d.Candidate.Department = departmentName

	if resumeName != nil && resumeSize != nil {
		d.Resume = &models.ApplicantResumeInfo{Filename: *resumeName, SizeBytes: *resumeSize}
	}

	if err := r.loadCandidateDetails(ctx, &d); err != nil {
		return nil, err
	}

	if err := r.loadAnswersAndHistory(ctx, &d); err != nil {
		return nil, err
	}

	return &d, nil
}

func (r *RecruiterApplicationRepository) loadCandidateDetails(
	ctx context.Context,
	d *models.RecruiterApplicationDetail,
) error {

	cid := d.Candidate.ID

	d.Candidate.Education = make([]models.ApplicantEducation, 0)
	d.Candidate.Experience = make([]models.ApplicantExperience, 0)
	d.Candidate.Skills = make([]models.ApplicantSkill, 0)
	d.Candidate.PortfolioLinks = make([]models.ApplicantPortfolioLink, 0)

	edu, err := r.pool.Query(ctx, `
		SELECT institution, COALESCE(degree, ''), COALESCE(field_of_study, ''),
		       COALESCE(start_date::text, ''), COALESCE(end_date::text, ''),
		       graduation_year::int, COALESCE(grade, '')
		FROM public.candidate_educations
		WHERE candidate_id = $1::uuid
		ORDER BY graduation_year DESC NULLS LAST, end_date DESC NULLS LAST, created_at DESC
	`, cid)
	if err != nil {
		return fmt.Errorf("load applicant education: %w", err)
	}

	for edu.Next() {
		var e models.ApplicantEducation

		if err := edu.Scan(&e.Institution, &e.Degree, &e.FieldOfStudy, &e.StartDate,
			&e.EndDate, &e.GraduationYear, &e.Grade); err != nil {
			edu.Close()
			return fmt.Errorf("scan applicant education: %w", err)
		}

		d.Candidate.Education = append(d.Candidate.Education, e)
	}

	edu.Close()

	if err := edu.Err(); err != nil {
		return fmt.Errorf("read applicant education: %w", err)
	}

	exp, err := r.pool.Query(ctx, `
		SELECT organization_name, job_title, COALESCE(start_date::text, ''),
		       COALESCE(end_date::text, ''), is_current, COALESCE(description, '')
		FROM public.candidate_experiences
		WHERE candidate_id = $1::uuid
		ORDER BY is_current DESC, end_date DESC NULLS LAST, start_date DESC NULLS LAST
	`, cid)
	if err != nil {
		return fmt.Errorf("load applicant experience: %w", err)
	}

	for exp.Next() {
		var e models.ApplicantExperience

		if err := exp.Scan(&e.Organization, &e.JobTitle, &e.StartDate, &e.EndDate,
			&e.IsCurrent, &e.Description); err != nil {
			exp.Close()
			return fmt.Errorf("scan applicant experience: %w", err)
		}

		d.Candidate.Experience = append(d.Candidate.Experience, e)
	}

	exp.Close()

	if err := exp.Err(); err != nil {
		return fmt.Errorf("read applicant experience: %w", err)
	}

	sk, err := r.pool.Query(ctx, `
		SELECT s.name, COALESCE(cs.proficiency_level, '')
		FROM public.candidate_skills AS cs
		JOIN public.skills AS s ON s.id = cs.skill_id
		WHERE cs.candidate_id = $1::uuid
		ORDER BY s.name
	`, cid)
	if err != nil {
		return fmt.Errorf("load applicant skills: %w", err)
	}

	for sk.Next() {
		var s models.ApplicantSkill

		if err := sk.Scan(&s.Name, &s.ProficiencyLevel); err != nil {
			sk.Close()
			return fmt.Errorf("scan applicant skill: %w", err)
		}

		d.Candidate.Skills = append(d.Candidate.Skills, s)
	}

	sk.Close()

	if err := sk.Err(); err != nil {
		return fmt.Errorf("read applicant skills: %w", err)
	}

	links, err := r.pool.Query(ctx, `
		SELECT label, url
		FROM public.candidate_portfolio_links
		WHERE candidate_id = $1::uuid
		ORDER BY created_at
	`, cid)
	if err != nil {
		return fmt.Errorf("load applicant links: %w", err)
	}

	for links.Next() {
		var l models.ApplicantPortfolioLink

		if err := links.Scan(&l.Label, &l.URL); err != nil {
			links.Close()
			return fmt.Errorf("scan applicant link: %w", err)
		}

		d.Candidate.PortfolioLinks = append(d.Candidate.PortfolioLinks, l)
	}

	links.Close()

	return links.Err()
}

func (r *RecruiterApplicationRepository) loadAnswersAndHistory(
	ctx context.Context,
	d *models.RecruiterApplicationDetail,
) error {

	d.Answers = make([]models.ApplicantScreeningAnswer, 0)
	d.History = make([]models.RecruiterStatusHistoryItem, 0)

	ans, err := r.pool.Query(ctx, `
		SELECT q.question_text, q.question_type::text, q.is_required,
		       COALESCE(sa.answer_text, ''), COALESCE(sa.answer_json::text, '')
		FROM public.application_screening_answers AS sa
		JOIN public.job_screening_questions AS q ON q.id = sa.question_id
		WHERE sa.application_id = $1::uuid
		ORDER BY q.display_order, q.created_at, q.id
	`, d.ID)
	if err != nil {
		return fmt.Errorf("load screening answers: %w", err)
	}

	for ans.Next() {
		var a models.ApplicantScreeningAnswer

		if err := ans.Scan(&a.QuestionText, &a.QuestionType, &a.IsRequired,
			&a.AnswerText, &a.AnswerJSON); err != nil {
			ans.Close()
			return fmt.Errorf("scan screening answer: %w", err)
		}

		d.Answers = append(d.Answers, a)
	}

	ans.Close()

	if err := ans.Err(); err != nil {
		return fmt.Errorf("read screening answers: %w", err)
	}

	hist, err := r.pool.Query(ctx, `
		SELECT previous_status::text, new_status::text, change_source::text,
		       COALESCE(note, ''), changed_at
		FROM public.application_status_history
		WHERE application_id = $1::uuid
		ORDER BY changed_at, id
	`, d.ID)
	if err != nil {
		return fmt.Errorf("load status history: %w", err)
	}

	for hist.Next() {
		var h models.RecruiterStatusHistoryItem

		if err := hist.Scan(&h.PreviousStatus, &h.NewStatus, &h.ChangeSource,
			&h.Note, &h.ChangedAt); err != nil {
			hist.Close()
			return fmt.Errorf("scan status history: %w", err)
		}

		d.History = append(d.History, h)
	}

	hist.Close()

	return hist.Err()
}

// ResumeLocation returns the storage bucket and path of the résumé submitted
// with the application, or ErrApplicantNotFound when the application is not
// the company's.
func (r *RecruiterApplicationRepository) ResumeLocation(
	ctx context.Context,
	companyID string,
	applicationID string,
) (bucket string, path string, err error) {

	err = r.pool.QueryRow(ctx, `
		SELECT r.storage_bucket, r.storage_path
		FROM public.applications AS a
		JOIN public.jobs AS j ON j.id = a.job_id
		JOIN public.candidate_resumes AS r ON r.id = a.resume_id
		WHERE a.id = $1::uuid AND j.company_id = $2::uuid
	`, applicationID, companyID).Scan(&bucket, &path)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrApplicantNotFound
	}

	if err != nil {
		return "", "", fmt.Errorf("find application résumé: %w", err)
	}

	return bucket, path, nil
}

// StatusNotificationBuilder builds the candidate notification for one change.
type StatusNotificationBuilder func(candidateID, jobTitle, companyName string) models.NewNotification

// ChangeStatuses moves the given applications to a new stage in ONE
// transaction. All ids must belong to the company, otherwise nothing changes and
// ErrApplicantNotFound is returned. Applications whose current status is not a
// recruiter stage, or already equals the target, are reported as skipped.
// Each change records the actor (audit trigger writes the history row with its
// timestamp), the optional note, and a notification for the candidate.
func (r *RecruiterApplicationRepository) ChangeStatuses(
	ctx context.Context,
	companyID string,
	actorID string,
	applicationIDs []string,
	target string,
	note string,
	notify StatusNotificationBuilder,
) (updated []string, skipped []models.SkippedApplication, err error) {

	skipped = make([]models.SkippedApplication, 0)
	updated = make([]string, 0)

	err = WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		if err := SetActor(ctx, tx, actorID, "recruiter"); err != nil {
			return err
		}

		rows, err := tx.Query(ctx, `
			SELECT a.id::text, a.status::text, a.candidate_id::text, j.title, c.name
			FROM public.applications AS a
			JOIN public.jobs AS j ON j.id = a.job_id
			JOIN public.companies AS c ON c.id = j.company_id
			WHERE a.id = ANY($1::uuid[]) AND j.company_id = $2::uuid
			ORDER BY a.id
			FOR UPDATE OF a
		`, applicationIDs, companyID)
		if err != nil {
			return fmt.Errorf("lock applications: %w", err)
		}

		type locked struct{ id, status, candidateID, jobTitle, company string }

		found := make([]locked, 0, len(applicationIDs))

		for rows.Next() {
			var l locked

			if err := rows.Scan(&l.id, &l.status, &l.candidateID, &l.jobTitle, &l.company); err != nil {
				rows.Close()
				return fmt.Errorf("scan locked application: %w", err)
			}

			found = append(found, l)
		}

		rows.Close()

		if err := rows.Err(); err != nil {
			return fmt.Errorf("read locked applications: %w", err)
		}

		if len(found) != len(applicationIDs) {
			return ErrApplicantNotFound
		}

		for _, l := range found {

			switch {
			case !models.IsRecruiterStage(l.status):
				skipped = append(skipped, models.SkippedApplication{
					ApplicationID: l.id,
					Reason:        "applications with status \"" + l.status + "\" cannot be changed by recruiters",
				})
				continue
			case l.status == target:
				skipped = append(skipped, models.SkippedApplication{
					ApplicationID: l.id,
					Reason:        "already in status \"" + target + "\"",
				})
				continue
			}

			if _, err := tx.Exec(ctx, `
				UPDATE public.applications
				SET status = $2::public.application_status
				WHERE id = $1::uuid
			`, l.id, target); err != nil {
				return fmt.Errorf("update application status: %w", err)
			}

			if note != "" {
				if _, err := tx.Exec(ctx, `
					UPDATE public.application_status_history
					SET note = $2
					WHERE id = (
						SELECT h.id FROM public.application_status_history AS h
						WHERE h.application_id = $1::uuid
						ORDER BY h.changed_at DESC, h.id DESC
						LIMIT 1
					)
				`, l.id, note); err != nil {
					return fmt.Errorf("store status note: %w", err)
				}
			}

			if err := InsertNotification(ctx, tx, notify(l.candidateID, l.jobTitle, l.company)); err != nil {
				return err
			}

			updated = append(updated, l.id)
		}

		return nil
	})

	if err != nil {
		return nil, nil, err
	}

	return updated, skipped, nil
}
