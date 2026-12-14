package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

var (
	ErrApplicationJobUnavailable = errors.New(
		"this job is not accepting applications",
	)

	ErrApplicationAlreadyExists = errors.New(
		"you have already applied for this job",
	)

	ErrApplicationResumeUnavailable = errors.New(
		"the selected resume is unavailable",
	)
)

type ApplicationRepository struct {
	pool *pgxpool.Pool
}

func NewApplicationRepository(
	pool *pgxpool.Pool,
) *ApplicationRepository {

	return &ApplicationRepository{
		pool: pool,
	}
}

// ------------------------------------------------------------
// GET SCREENING QUESTIONS
// ------------------------------------------------------------

func (r *ApplicationRepository) GetScreeningQuestions(
	ctx context.Context,
	jobID string,
) ([]models.ApplicationScreeningQuestion, error) {

	// Only expose questions for jobs currently accepting
	// applications.

	var available bool

	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.jobs AS j
			INNER JOIN public.companies AS c
				ON c.id = j.company_id
			WHERE
				j.id = $1
				AND j.status = 'published'
				AND j.moderation_status = 'visible'
				AND j.application_deadline > NOW()
				AND c.verification_status = 'verified'
		);
	`, jobID).Scan(&available)

	if err != nil {
		return nil, fmt.Errorf(
			"check job availability: %w",
			err,
		)
	}

	if !available {
		return nil, ErrApplicationJobUnavailable
	}

	const query = `
		SELECT
			q.id::text,
			q.job_id::text,
			q.question_text,
			q.question_type::text,
			q.options,
			q.is_required,
			q.display_order

		FROM public.job_screening_questions AS q

		WHERE q.job_id = $1

		ORDER BY
			q.display_order ASC,
			q.created_at ASC,
			q.id ASC;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		jobID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"query screening questions: %w",
			err,
		)
	}

	defer rows.Close()

	questions := make(
		[]models.ApplicationScreeningQuestion,
		0,
	)

	for rows.Next() {

		var question models.ApplicationScreeningQuestion

		var optionsJSON []byte

		err := rows.Scan(
			&question.ID,
			&question.JobID,
			&question.QuestionText,
			&question.QuestionType,
			&optionsJSON,
			&question.IsRequired,
			&question.DisplayOrder,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"scan screening question: %w",
				err,
			)
		}

		if err := json.Unmarshal(
			optionsJSON,
			&question.Options,
		); err != nil {

			return nil, fmt.Errorf(
				"decode screening question options: %w",
				err,
			)
		}

		if question.Options == nil {
			question.Options = []string{}
		}

		questions = append(
			questions,
			question,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate screening questions: %w",
			err,
		)
	}

	return questions, nil
}

// ------------------------------------------------------------
// SUBMIT APPLICATION
// ------------------------------------------------------------

func (r *ApplicationRepository) SubmitApplication(
	ctx context.Context,
	candidateID string,
	jobID string,
	resumeID string,
	coverLetter string,
	answers []models.ValidatedApplicationAnswer,
) (models.ApplicationSubmissionResult, error) {

	var result models.ApplicationSubmissionResult

	tx, err := r.pool.Begin(ctx)

	if err != nil {
		return result, fmt.Errorf(
			"begin application transaction: %w",
			err,
		)
	}

	defer tx.Rollback(ctx)

	// --------------------------------------------------------
	// 1. Lock and verify the job.
	// --------------------------------------------------------

	var lockedJobID string

	err = tx.QueryRow(ctx, `
		SELECT j.id::text

		FROM public.jobs AS j

		INNER JOIN public.companies AS c
			ON c.id = j.company_id

		WHERE
			j.id = $1
			AND j.status = 'published'
			AND j.moderation_status = 'visible'
			AND j.application_deadline > NOW()
			AND c.verification_status = 'verified'

		FOR SHARE OF j, c;
	`,
		jobID,
	).Scan(&lockedJobID)

	if errors.Is(err, pgx.ErrNoRows) {
		return result, ErrApplicationJobUnavailable
	}

	if err != nil {
		return result, fmt.Errorf(
			"verify application job: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// 2. Check duplicate application.
	// --------------------------------------------------------

	var alreadyApplied bool

	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.applications
			WHERE
				job_id = $1
				AND candidate_id = $2
		);
	`,
		jobID,
		candidateID,
	).Scan(&alreadyApplied)

	if err != nil {
		return result, fmt.Errorf(
			"check duplicate application: %w",
			err,
		)
	}

	if alreadyApplied {
		return result, ErrApplicationAlreadyExists
	}

	// --------------------------------------------------------
	// 3. Verify résumé ownership and availability.
	// --------------------------------------------------------

	var resumeAvailable bool

	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.candidate_resumes
			WHERE
				id = $1
				AND candidate_id = $2
				AND archived_at IS NULL
		);
	`,
		resumeID,
		candidateID,
	).Scan(&resumeAvailable)

	if err != nil {
		return result, fmt.Errorf(
			"verify selected resume: %w",
			err,
		)
	}

	if !resumeAvailable {
		return result, ErrApplicationResumeUnavailable
	}

	// --------------------------------------------------------
	// 4. Set audit information for database triggers.
	// --------------------------------------------------------

	var actorID string
	var changeSource string

	err = tx.QueryRow(ctx, `
		SELECT
			set_config('app.actor_id', $1, true),
			set_config('app.change_source', 'candidate', true);
	`,
		candidateID,
	).Scan(
		&actorID,
		&changeSource,
	)

	if err != nil {
		return result, fmt.Errorf(
			"set application audit context: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// 5. Insert the application.
	// --------------------------------------------------------

	err = tx.QueryRow(ctx, `
		INSERT INTO public.applications (
			job_id,
			candidate_id,
			resume_id,
			cover_letter
		)

		VALUES ($1, $2, $3, NULLIF($4, ''))

		RETURNING
			id::text,
			job_id::text,
			resume_id::text,
			status::text,
			submitted_at;
	`,
		jobID,
		candidateID,
		resumeID,
		coverLetter,
	).Scan(
		&result.ID,
		&result.JobID,
		&result.ResumeID,
		&result.Status,
		&result.SubmittedAt,
	)

	if err != nil {

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {

			// A concurrent request might have submitted
			// the same application.

			if pgErr.Code == "23505" &&
				pgErr.ConstraintName ==
					"applications_job_id_candidate_id_key" {

				return result, ErrApplicationAlreadyExists
			}

			// The database trigger independently checks
			// whether the job accepts applications.

			if pgErr.Code == "23514" &&
				strings.Contains(
					pgErr.Message,
					"not accepting applications",
				) {

				return result, ErrApplicationJobUnavailable
			}
		}

		return result, fmt.Errorf(
			"insert application: %w",
			err,
		)
	}

	// --------------------------------------------------------
	// 6. Insert screening answers.
	// --------------------------------------------------------

	for _, answer := range answers {

		var answerJSON any

		if len(answer.AnswerJSON) > 0 {
			answerJSON = string(answer.AnswerJSON)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO public.application_screening_answers (
				application_id,
				job_id,
				question_id,
				answer_text,
				answer_json
			)

			VALUES (
				$1,
				$2,
				$3,
				$4,
				$5::jsonb
			);
		`,
			result.ID,
			jobID,
			answer.QuestionID,
			answer.AnswerText,
			answerJSON,
		)

		if err != nil {
			return models.ApplicationSubmissionResult{},
				fmt.Errorf(
					"insert screening answer: %w",
					err,
				)
		}
	}

	// --------------------------------------------------------
	// 7. Commit the entire application.
	// --------------------------------------------------------

	if err := tx.Commit(ctx); err != nil {

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName ==
				"applications_job_id_candidate_id_key" {

			return models.ApplicationSubmissionResult{},
				ErrApplicationAlreadyExists
		}

		return models.ApplicationSubmissionResult{},
			fmt.Errorf(
				"commit application: %w",
				err,
			)
	}

	return result, nil
}

// ------------------------------------------------------------
// LIST THE AUTHENTICATED CANDIDATE'S APPLICATIONS
// ------------------------------------------------------------

func (r *ApplicationRepository) ListCandidateApplications(
	ctx context.Context,
	candidateID string,
) ([]models.CandidateApplicationTrackerItem, error) {

	// candidateID comes from the verified Supabase identity in Gin context.
	// Filtering here ensures that this repository only returns applications
	// belonging to that candidate.

	const query = `
		SELECT
			a.id::text,
			a.job_id::text,
			j.title,
			c.name,
			COALESCE(j.city, ''),
			COALESCE(j.country, ''),
			j.employment_type::text,
			j.workplace_type::text,
			a.status::text,
			a.submitted_at,
			a.updated_at,
			h.id::text,
			h.previous_status::text,
			h.new_status::text,
			h.change_source::text,
			h.changed_at

		FROM public.applications AS a

		INNER JOIN public.jobs AS j
			ON j.id = a.job_id

		INNER JOIN public.companies AS c
			ON c.id = j.company_id

		LEFT JOIN public.application_status_history AS h
			ON h.application_id = a.id

		WHERE a.candidate_id = $1

		ORDER BY
			a.submitted_at DESC,
			h.changed_at ASC NULLS LAST,
			h.id ASC NULLS LAST;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		candidateID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"query candidate applications: %w",
			err,
		)
	}

	defer rows.Close()

	applications := make(
		[]models.CandidateApplicationTrackerItem,
		0,
	)

	// An application can produce multiple rows because of the LEFT JOIN
	// with application_status_history.
	//
	// We use this map to group the history rows under their application.

	applicationIndexes := make(map[string]int)

	for rows.Next() {

		var application models.CandidateApplicationTrackerItem

		// These fields may be NULL when an application has no history rows.
		var historyID pgtype.Text
		var previousStatus pgtype.Text
		var newStatus pgtype.Text
		var changeSource pgtype.Text
		var changedAt pgtype.Timestamptz

		err := rows.Scan(
			&application.ID,
			&application.JobID,
			&application.JobTitle,
			&application.CompanyName,
			&application.City,
			&application.Country,
			&application.EmploymentType,
			&application.WorkplaceType,
			&application.Status,
			&application.SubmittedAt,
			&application.UpdatedAt,
			&historyID,
			&previousStatus,
			&newStatus,
			&changeSource,
			&changedAt,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"scan candidate application: %w",
				err,
			)
		}

		// Determine whether this application has already been added.
		index, exists := applicationIndexes[application.ID]

		if !exists {

			application.History = make(
				[]models.ApplicationStatusHistoryItem,
				0,
			)

			applications = append(
				applications,
				application,
			)

			index = len(applications) - 1

			applicationIndexes[application.ID] = index
		}

		// A LEFT JOIN produces NULL history fields when no history record
		// exists. Do not manufacture a timeline event in that situation.

		if historyID.Valid {

			event := models.ApplicationStatusHistoryItem{
				ID:           historyID.String,
				NewStatus:    newStatus.String,
				ChangeSource: changeSource.String,
				ChangedAt:    changedAt.Time,
			}

			if previousStatus.Valid {

				value := previousStatus.String

				event.PreviousStatus = &value
			}

			applications[index].History = append(
				applications[index].History,
				event,
			)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate candidate applications: %w",
			err,
		)
	}

	return applications, nil
}
