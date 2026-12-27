// MVC layer: MODEL (data access) - all SQL for recruiter vacancy management.
// Business rules (who may do what, lifecycle rules) are decided in the service.
package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

var (
	ErrVacancyNotFound         = errors.New("vacancy not found")
	ErrVacancyStatusConflict   = errors.New("vacancy status changed or does not allow this action")
	ErrVacancyQuestionsLocked  = errors.New("screening questions are locked because applications exist")
	ErrVacancyReferenceMissing = errors.New("a referenced skill or department does not exist")
)

// VacancyRuleViolation is returned when a database trigger/constraint rejects a
// change (SQLSTATE 23514). Message is the trigger's user-safe text.
type VacancyRuleViolation struct{ Message string }

func (e *VacancyRuleViolation) Error() string { return e.Message }

type VacancyRepository struct {
	pool *pgxpool.Pool
}

func NewVacancyRepository(pool *pgxpool.Pool) *VacancyRepository {
	return &VacancyRepository{pool: pool}
}

// vacancyTranslate converts well-known database errors into typed errors.
func vacancyTranslate(err error) error {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23514":
			return &VacancyRuleViolation{Message: pgErr.Message}
		case "23503":
			return ErrVacancyReferenceMissing
		}
	}

	return err
}

// ---------------------------------------------------------------------------
// dashboard
// ---------------------------------------------------------------------------

// List returns the company's vacancies matching the filters, newest first.
func (r *VacancyRepository) List(
	ctx context.Context,
	companyID string,
	f models.VacancyListFilters,
	limit int,
	offset int,
) ([]models.VacancyListItem, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			j.id::text,
			j.title,
			j.status::text,
			j.moderation_status::text,
			j.employment_type::text,
			COALESCE(j.city, ''),
			COALESCE(j.country, ''),
			j.application_deadline,
			j.created_at,
			j.published_at,
			(SELECT COUNT(*)::int FROM public.applications a WHERE a.job_id = j.id),
			(j.status = 'published'
			 AND j.moderation_status = 'visible'
			 AND j.application_deadline > now())
		FROM public.jobs AS j
		WHERE j.company_id = $1::uuid
		  AND ($2 = '' OR j.status::text = $2)
		  AND ($3 = '' OR strpos(LOWER(j.title), LOWER($3)) > 0)
		  AND ($4::timestamptz IS NULL OR j.application_deadline >= $4::timestamptz)
		  AND ($5::timestamptz IS NULL OR j.application_deadline < $5::timestamptz)
		ORDER BY j.created_at DESC, j.id
		LIMIT $6 OFFSET $7
	`, companyID, f.Status, f.Keyword, f.DeadlineFrom, f.DeadlineToExclusive, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list vacancies: %w", err)
	}
	defer rows.Close()

	items := make([]models.VacancyListItem, 0)

	for rows.Next() {
		var it models.VacancyListItem

		if err := rows.Scan(
			&it.ID, &it.Title, &it.Status, &it.ModerationStatus, &it.EmploymentType,
			&it.City, &it.Country, &it.ApplicationDeadline, &it.CreatedAt,
			&it.PublishedAt, &it.ApplicationCount, &it.AcceptingApplications,
		); err != nil {
			return nil, fmt.Errorf("scan vacancy: %w", err)
		}

		items = append(items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read vacancies: %w", err)
	}

	return items, nil
}

// StatusCounts counts all of the company's vacancies per lifecycle state.
func (r *VacancyRepository) StatusCounts(
	ctx context.Context,
	companyID string,
) (models.VacancyStatusCounts, error) {

	var c models.VacancyStatusCounts

	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'draft')::int,
			COUNT(*) FILTER (WHERE status = 'published')::int,
			COUNT(*) FILTER (WHERE status = 'closed')::int,
			COUNT(*) FILTER (WHERE status = 'archived')::int
		FROM public.jobs
		WHERE company_id = $1::uuid
	`, companyID).Scan(&c.Draft, &c.Published, &c.Closed, &c.Archived)
	if err != nil {
		return c, fmt.Errorf("count vacancies: %w", err)
	}

	return c, nil
}

// ---------------------------------------------------------------------------
// single vacancy
// ---------------------------------------------------------------------------

// Get returns one vacancy of the company, or nil when it does not exist in
// that company.
func (r *VacancyRepository) Get(
	ctx context.Context,
	companyID string,
	jobID string,
) (*models.VacancyDetail, error) {

	var v models.VacancyDetail

	err := r.pool.QueryRow(ctx, `
		SELECT
			j.id::text, j.company_id::text, j.title, j.description,
			COALESCE(j.requirements, ''),
			j.employment_type::text, j.workplace_type::text,
			COALESCE(j.city, ''), COALESCE(j.country, ''),
			COALESCE(j.department_id::text, ''), COALESCE(d.name, ''),
			j.salary_min::float8, j.salary_max::float8, COALESCE(j.salary_currency::text, ''),
			j.application_deadline,
			j.eligible_graduation_year_from::int, j.eligible_graduation_year_to::int,
			j.status::text, j.moderation_status::text,
			j.published_at, j.closed_at, j.archived_at, j.created_at, j.updated_at,
			(SELECT COUNT(*)::int FROM public.applications a WHERE a.job_id = j.id)
		FROM public.jobs AS j
		LEFT JOIN public.departments AS d ON d.id = j.department_id
		WHERE j.id = $1::uuid AND j.company_id = $2::uuid
	`, jobID, companyID).Scan(
		&v.ID, &v.CompanyID, &v.Title, &v.Description, &v.Requirements,
		&v.EmploymentType, &v.WorkplaceType, &v.City, &v.Country,
		&v.DepartmentID, &v.DepartmentName,
		&v.SalaryMin, &v.SalaryMax, &v.SalaryCurrency,
		&v.ApplicationDeadline,
		&v.EligibleGraduationYearFrom, &v.EligibleGraduationYearTo,
		&v.Status, &v.ModerationStatus,
		&v.PublishedAt, &v.ClosedAt, &v.ArchivedAt, &v.CreatedAt, &v.UpdatedAt,
		&v.ApplicationCount,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get vacancy: %w", err)
	}

	v.QuestionsLocked = v.ApplicationCount > 0

	if v.Skills, err = r.listSkills(ctx, v.ID); err != nil {
		return nil, err
	}

	if v.ScreeningQuestions, err = r.ListScreeningQuestions(ctx, v.ID); err != nil {
		return nil, err
	}

	return &v, nil
}

func (r *VacancyRepository) listSkills(ctx context.Context, jobID string) ([]models.VacancySkill, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT js.skill_id::text, s.name, js.is_required
		FROM public.job_skills AS js
		JOIN public.skills AS s ON s.id = js.skill_id
		WHERE js.job_id = $1::uuid
		ORDER BY js.is_required DESC, s.name
	`, jobID)
	if err != nil {
		return nil, fmt.Errorf("list vacancy skills: %w", err)
	}
	defer rows.Close()

	skills := make([]models.VacancySkill, 0)

	for rows.Next() {
		var s models.VacancySkill

		if err := rows.Scan(&s.SkillID, &s.Name, &s.IsRequired); err != nil {
			return nil, fmt.Errorf("scan vacancy skill: %w", err)
		}

		skills = append(skills, s)
	}

	return skills, rows.Err()
}

// ListScreeningQuestions returns the job's questions in display order.
func (r *VacancyRepository) ListScreeningQuestions(
	ctx context.Context,
	jobID string,
) ([]models.VacancyScreeningQuestion, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT id::text, question_text, question_type::text, options::text,
		       is_required, display_order
		FROM public.job_screening_questions
		WHERE job_id = $1::uuid
		ORDER BY display_order, created_at, id
	`, jobID)
	if err != nil {
		return nil, fmt.Errorf("list screening questions: %w", err)
	}
	defer rows.Close()

	questions := make([]models.VacancyScreeningQuestion, 0)

	for rows.Next() {
		var q models.VacancyScreeningQuestion
		var optionsText string

		if err := rows.Scan(
			&q.ID, &q.QuestionText, &q.QuestionType, &optionsText,
			&q.IsRequired, &q.DisplayOrder,
		); err != nil {
			return nil, fmt.Errorf("scan screening question: %w", err)
		}

		q.Options = []string{}

		if err := json.Unmarshal([]byte(optionsText), &q.Options); err != nil {
			return nil, fmt.Errorf("decode screening question options: %w", err)
		}

		questions = append(questions, q)
	}

	return questions, rows.Err()
}

// CountExisting returns how many of the given ids exist in table ("skills" or
// "departments"). Used by the service to reject unknown references.
func (r *VacancyRepository) CountExisting(
	ctx context.Context,
	table string,
	ids []string,
) (int, error) {

	if len(ids) == 0 {
		return 0, nil
	}

	var query string

	switch table {
	case "skills":
		query = `SELECT COUNT(*)::int FROM public.skills WHERE id = ANY($1::uuid[])`
	case "departments":
		query = `SELECT COUNT(*)::int FROM public.departments WHERE id = ANY($1::uuid[])`
	default:
		return 0, fmt.Errorf("unsupported reference table %q", table)
	}

	var count int

	if err := r.pool.QueryRow(ctx, query, ids).Scan(&count); err != nil {
		return 0, fmt.Errorf("check %s references: %w", table, err)
	}

	return count, nil
}

// ---------------------------------------------------------------------------
// create / update
// ---------------------------------------------------------------------------

// Create inserts a draft vacancy and its skills in one transaction.
func (r *VacancyRepository) Create(
	ctx context.Context,
	companyID string,
	userID string,
	in models.VacancyInput,
) (string, error) {

	var jobID string

	err := WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		if err := SetActor(ctx, tx, userID, "recruiter"); err != nil {
			return err
		}

		err := tx.QueryRow(ctx, `
			INSERT INTO public.jobs (
				company_id, created_by, department_id, title, description, requirements,
				employment_type, workplace_type, city, country,
				salary_min, salary_max, salary_currency, application_deadline,
				eligible_graduation_year_from, eligible_graduation_year_to, status
			) VALUES (
				$1::uuid, $2::uuid, NULLIF($3, '')::uuid, $4, $5, NULLIF($6, ''),
				$7::public.employment_type, $8::public.workplace_type,
				NULLIF($9, ''), NULLIF($10, ''),
				$11::numeric, $12::numeric, NULLIF(UPPER($13), ''), $14::timestamptz,
				$15::smallint, $16::smallint, 'draft'
			)
			RETURNING id::text
		`,
			companyID, userID, in.DepartmentID, in.Title, in.Description, in.Requirements,
			in.EmploymentType, in.WorkplaceType, in.City, in.Country,
			in.SalaryMin, in.SalaryMax, in.SalaryCurrency, in.ApplicationDeadline,
			in.EligibleGraduationYearFrom, in.EligibleGraduationYearTo,
		).Scan(&jobID)
		if err != nil {
			return err
		}

		return vacancyReplaceSkills(ctx, tx, jobID, in.Skills)
	})

	if err != nil {
		return "", fmt.Errorf("create vacancy: %w", vacancyTranslate(err))
	}

	return jobID, nil
}

func vacancyReplaceSkills(
	ctx context.Context,
	tx pgx.Tx,
	jobID string,
	skills []models.VacancySkillInput,
) error {

	if _, err := tx.Exec(ctx,
		`DELETE FROM public.job_skills WHERE job_id = $1::uuid`, jobID,
	); err != nil {
		return err
	}

	for _, s := range skills {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.job_skills (job_id, skill_id, is_required)
			VALUES ($1::uuid, $2::uuid, $3)
			ON CONFLICT (job_id, skill_id) DO UPDATE SET is_required = EXCLUDED.is_required
		`, jobID, s.SkillID, s.IsRequired); err != nil {
			return err
		}
	}

	return nil
}

// Update edits a draft or published vacancy and replaces its skills.
// It returns ErrVacancyStatusConflict when the vacancy is not editable.
func (r *VacancyRepository) Update(
	ctx context.Context,
	companyID string,
	jobID string,
	in models.VacancyInput,
) error {

	err := WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		tag, err := tx.Exec(ctx, `
			UPDATE public.jobs SET
				department_id = NULLIF($3, '')::uuid,
				title = $4,
				description = $5,
				requirements = NULLIF($6, ''),
				employment_type = $7::public.employment_type,
				workplace_type = $8::public.workplace_type,
				city = NULLIF($9, ''),
				country = NULLIF($10, ''),
				salary_min = $11::numeric,
				salary_max = $12::numeric,
				salary_currency = NULLIF(UPPER($13), ''),
				application_deadline = $14::timestamptz,
				eligible_graduation_year_from = $15::smallint,
				eligible_graduation_year_to = $16::smallint
			WHERE id = $1::uuid
			  AND company_id = $2::uuid
			  AND status IN ('draft', 'published')
		`,
			jobID, companyID, in.DepartmentID, in.Title, in.Description, in.Requirements,
			in.EmploymentType, in.WorkplaceType, in.City, in.Country,
			in.SalaryMin, in.SalaryMax, in.SalaryCurrency, in.ApplicationDeadline,
			in.EligibleGraduationYearFrom, in.EligibleGraduationYearTo,
		)
		if err != nil {
			return err
		}

		if tag.RowsAffected() == 0 {
			return ErrVacancyStatusConflict
		}

		return vacancyReplaceSkills(ctx, tx, jobID, in.Skills)
	})

	if errors.Is(err, ErrVacancyStatusConflict) {
		return err
	}

	if err != nil {
		return fmt.Errorf("update vacancy: %w", vacancyTranslate(err))
	}

	return nil
}

// ---------------------------------------------------------------------------
// lifecycle
// ---------------------------------------------------------------------------

// ChangeStatus moves a vacancy from one lifecycle state to the next inside a
// transaction, recording the actor for the job_status_history audit trigger.
// The WHERE clause on the current status makes the change race-safe.
func (r *VacancyRepository) ChangeStatus(
	ctx context.Context,
	companyID string,
	jobID string,
	actorID string,
	from string,
	to string,
) error {

	err := WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		if err := SetActor(ctx, tx, actorID, "recruiter"); err != nil {
			return err
		}

		tag, err := tx.Exec(ctx, `
			UPDATE public.jobs SET
				status = $4::public.job_status,
				closed_at = CASE WHEN $4 = 'closed' THEN now() ELSE closed_at END,
				archived_at = CASE WHEN $4 = 'archived' THEN now() ELSE archived_at END
			WHERE id = $1::uuid
			  AND company_id = $2::uuid
			  AND status = $3::public.job_status
		`, jobID, companyID, from, to)
		if err != nil {
			return err
		}

		if tag.RowsAffected() == 0 {
			return ErrVacancyStatusConflict
		}

		return nil
	})

	if errors.Is(err, ErrVacancyStatusConflict) {
		return err
	}

	if err != nil {
		return fmt.Errorf("change vacancy status: %w", vacancyTranslate(err))
	}

	return nil
}

// CloseExpired closes every published vacancy whose application deadline has
// passed and returns how many were closed. Used by the background worker.
func (r *VacancyRepository) CloseExpired(ctx context.Context) (int64, error) {
	var closed int64

	err := WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		// Empty actor: the audit trigger stores a NULL actor and source "system".
		if err := SetActor(ctx, tx, "", "system"); err != nil {
			return err
		}

		tag, err := tx.Exec(ctx, `
			UPDATE public.jobs
			SET status = 'closed', closed_at = now()
			WHERE status = 'published'
			  AND application_deadline <= now()
		`)
		if err != nil {
			return err
		}

		closed = tag.RowsAffected()

		return nil
	})

	if err != nil {
		return 0, fmt.Errorf("close expired vacancies: %w", err)
	}

	return closed, nil
}

// ---------------------------------------------------------------------------
// screening questions
// ---------------------------------------------------------------------------

// ReplaceScreeningQuestions replaces the full list of questions. It returns
// ErrVacancyNotFound for another company's job and ErrVacancyQuestionsLocked
// once any application exists (answers reference the questions).
func (r *VacancyRepository) ReplaceScreeningQuestions(
	ctx context.Context,
	companyID string,
	jobID string,
	questions []models.VacancyScreeningQuestionInput,
) error {

	err := WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		var locked string

		err := tx.QueryRow(ctx, `
			SELECT id::text FROM public.jobs
			WHERE id = $1::uuid AND company_id = $2::uuid
			FOR UPDATE
		`, jobID, companyID).Scan(&locked)

		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVacancyNotFound
		}

		if err != nil {
			return err
		}

		var applications int

		if err := tx.QueryRow(ctx,
			`SELECT COUNT(*)::int FROM public.applications WHERE job_id = $1::uuid`, jobID,
		).Scan(&applications); err != nil {
			return err
		}

		if applications > 0 {
			return ErrVacancyQuestionsLocked
		}

		if _, err := tx.Exec(ctx,
			`DELETE FROM public.job_screening_questions WHERE job_id = $1::uuid`, jobID,
		); err != nil {
			return err
		}

		for i, q := range questions {
			options := q.Options

			if options == nil {
				options = []string{}
			}

			optionsJSON, err := json.Marshal(options)
			if err != nil {
				return err
			}

			if _, err := tx.Exec(ctx, `
				INSERT INTO public.job_screening_questions
					(job_id, question_text, question_type, options, is_required, display_order)
				VALUES
					($1::uuid, $2, $3::public.question_type, $4::jsonb, $5, $6)
			`, jobID, q.QuestionText, q.QuestionType, string(optionsJSON), q.IsRequired, i); err != nil {
				return err
			}
		}

		return nil
	})

	if errors.Is(err, ErrVacancyNotFound) || errors.Is(err, ErrVacancyQuestionsLocked) {
		return err
	}

	if err != nil {
		return fmt.Errorf("replace screening questions: %w", vacancyTranslate(err))
	}

	return nil
}
