// MVC layer: MODEL (data access) - interview slots, bookings, notes.
package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

var (
	ErrInterviewJobNotFound    = errors.New("vacancy not found")
	ErrInterviewJobNotOffering = errors.New("slots can only be offered for published or closed vacancies")
	ErrInterviewSlotOverlap    = errors.New("slot overlaps another of your slots")
	ErrInterviewSlotNotFound   = errors.New("slot not found")
	ErrInterviewSlotBooked     = errors.New("slot is already booked")
	ErrInterviewNotFound       = errors.New("interview not found")
	ErrInterviewSlotTaken      = errors.New("slot was just taken")
	ErrInterviewRejected       = errors.New("booking rejected")
	ErrInterviewNotStarted     = errors.New("interview has not started")
	ErrInterviewNotScheduled   = errors.New("interview is not scheduled")
)

// InterviewNotify builds a notification once the repository knows the details.
type InterviewNotify func(jobTitle, companyName string, startsAt time.Time) models.NewNotification

type InterviewRepository struct {
	pool *pgxpool.Pool
}

func NewInterviewRepository(pool *pgxpool.Pool) *InterviewRepository {
	return &InterviewRepository{pool: pool}
}

// CreateSlots inserts the slots in one transaction. The recruiter's own open
// slots are checked for overlap while the vacancy row is locked, so two
// concurrent requests cannot create clashing slots. Shortlisted applicants of
// the vacancy get one notification.
func (r *InterviewRepository) CreateSlots(
	ctx context.Context, companyID, actorID, jobID string,
	slots []models.SlotTime, mode, instructions string, notify InterviewNotify,
) error {

	return WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status, title, company string

		err := tx.QueryRow(ctx, `
			SELECT j.status::text, j.title, c.name
			FROM public.jobs AS j JOIN public.companies AS c ON c.id = j.company_id
			WHERE j.id = $1::uuid AND j.company_id = $2::uuid
			FOR UPDATE OF j
		`, jobID, companyID).Scan(&status, &title, &company)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInterviewJobNotFound
		}
		if err != nil {
			return fmt.Errorf("lock vacancy: %w", err)
		}

		if status != "published" && status != "closed" {
			return ErrInterviewJobNotOffering
		}

		for _, s := range slots {
			var clash bool

			if err := tx.QueryRow(ctx, `
				SELECT EXISTS (
					SELECT 1 FROM public.interview_slots
					WHERE created_by = $1::uuid AND status = 'open'
					  AND starts_at < $3::timestamptz AND ends_at > $2::timestamptz)
			`, actorID, s.StartsAt, s.EndsAt).Scan(&clash); err != nil {
				return fmt.Errorf("check slot overlap: %w", err)
			}

			if clash {
				return ErrInterviewSlotOverlap
			}

			if _, err := tx.Exec(ctx, `
				INSERT INTO public.interview_slots
					(job_id, created_by, starts_at, ends_at, mode, location_or_instructions)
				VALUES ($1::uuid, $2::uuid, $3, $4, $5::public.interview_mode, NULLIF($6, ''))
			`, jobID, actorID, s.StartsAt, s.EndsAt, mode, instructions); err != nil {
				return fmt.Errorf("insert slot: %w", err)
			}
		}

		rows, err := tx.Query(ctx, `
			SELECT DISTINCT candidate_id::text FROM public.applications
			WHERE job_id = $1::uuid AND status = 'shortlisted'
		`, jobID)
		if err != nil {
			return fmt.Errorf("list shortlisted: %w", err)
		}

		ids := make([]string, 0)
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return fmt.Errorf("scan shortlisted: %w", err)
			}
			ids = append(ids, id)
		}
		rows.Close()

		if err := rows.Err(); err != nil {
			return fmt.Errorf("read shortlisted: %w", err)
		}

		for _, id := range ids {
			n := notify(title, company, slots[0].StartsAt)
			n.RecipientID = id
			if err := InsertNotification(ctx, tx, n); err != nil {
				return err
			}
		}

		return nil
	})
}

// ListSlots returns every slot of a vacancy with its booking state.
func (r *InterviewRepository) ListSlots(ctx context.Context, companyID, jobID string) ([]models.InterviewSlot, error) {
	var owned bool

	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM public.jobs WHERE id = $1::uuid AND company_id = $2::uuid)
	`, jobID, companyID).Scan(&owned); err != nil {
		return nil, fmt.Errorf("check vacancy: %w", err)
	}

	if !owned {
		return nil, ErrInterviewJobNotFound
	}

	rows, err := r.pool.Query(ctx, `
		SELECT s.id::text, s.job_id::text, s.starts_at, s.ends_at, s.mode::text,
		       COALESCE(s.location_or_instructions, ''),
		       CASE WHEN i.id IS NULL THEN 'open'
		            WHEN i.status = 'cancelled' THEN 'cancelled' ELSE 'booked' END,
		       COALESCE(i.id::text, ''), COALESCE(p.full_name, '')
		FROM public.interview_slots AS s
		LEFT JOIN public.interviews AS i ON i.slot_id = s.id
		LEFT JOIN public.applications AS a ON a.id = i.application_id
		LEFT JOIN public.profiles AS p ON p.id = a.candidate_id
		WHERE s.job_id = $1::uuid
		ORDER BY s.starts_at
	`, jobID)
	if err != nil {
		return nil, fmt.Errorf("list slots: %w", err)
	}
	defer rows.Close()

	out := make([]models.InterviewSlot, 0)

	for rows.Next() {
		var s models.InterviewSlot
		if err := rows.Scan(&s.ID, &s.JobID, &s.StartsAt, &s.EndsAt, &s.Mode,
			&s.Instructions, &s.State, &s.InterviewID, &s.CandidateName); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}
		out = append(out, s)
	}

	return out, rows.Err()
}

// DeleteSlot removes an unbooked slot of the company.
func (r *InterviewRepository) DeleteSlot(ctx context.Context, companyID, slotID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM public.interview_slots AS s
		USING public.jobs AS j
		WHERE s.id = $1::uuid AND j.id = s.job_id AND j.company_id = $2::uuid
		  AND NOT EXISTS (SELECT 1 FROM public.interviews AS i WHERE i.slot_id = s.id)
	`, slotID, companyID)
	if err != nil {
		return fmt.Errorf("delete slot: %w", err)
	}

	if tag.RowsAffected() == 1 {
		return nil
	}

	var exists bool

	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM public.interview_slots AS s
		               JOIN public.jobs AS j ON j.id = s.job_id
		               WHERE s.id = $1::uuid AND j.company_id = $2::uuid)
	`, slotID, companyID).Scan(&exists); err != nil {
		return fmt.Errorf("check slot: %w", err)
	}

	if exists {
		return ErrInterviewSlotBooked
	}

	return ErrInterviewSlotNotFound
}

// ListRecruiterInterviews returns the company's booked interviews.
func (r *InterviewRepository) ListRecruiterInterviews(ctx context.Context, companyID, status string) ([]models.RecruiterInterview, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT i.id::text, j.id::text, j.title, a.id::text,
		       COALESCE(p.full_name, ''), COALESCE(u.email, ''),
		       s.starts_at, s.ends_at, s.mode::text,
		       COALESCE(s.location_or_instructions, ''), i.status::text,
		       COALESCE(i.recruiter_notes, ''), COALESCE(i.outcome, ''),
		       i.completed_at, COALESCE(i.video_provider, '')
		FROM public.interviews AS i
		JOIN public.interview_slots AS s ON s.id = i.slot_id
		JOIN public.jobs AS j ON j.id = i.job_id
		JOIN public.applications AS a ON a.id = i.application_id
		LEFT JOIN public.profiles AS p ON p.id = a.candidate_id
		LEFT JOIN auth.users AS u ON u.id = a.candidate_id
		WHERE j.company_id = $1::uuid AND ($2 = '' OR i.status::text = $2)
		ORDER BY s.starts_at DESC
		LIMIT 200
	`, companyID, status)
	if err != nil {
		return nil, fmt.Errorf("list interviews: %w", err)
	}
	defer rows.Close()

	out := make([]models.RecruiterInterview, 0)

	for rows.Next() {
		var v models.RecruiterInterview
		if err := rows.Scan(&v.ID, &v.JobID, &v.JobTitle, &v.ApplicationID, &v.CandidateName,
			&v.CandidateEmail, &v.StartsAt, &v.EndsAt, &v.Mode, &v.Instructions, &v.Status,
			&v.Notes, &v.Outcome, &v.CompletedAt, &v.VideoProvider); err != nil {
			return nil, fmt.Errorf("scan interview: %w", err)
		}
		out = append(out, v)
	}

	return out, rows.Err()
}

// CandidateInterviews returns the candidate's booked interviews.
func (r *InterviewRepository) CandidateInterviews(ctx context.Context, candidateID string) ([]models.CandidateInterview, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT i.id::text, j.title, c.name, s.starts_at, s.ends_at, s.mode::text,
		       COALESCE(s.location_or_instructions, ''), i.status::text, COALESCE(i.video_provider, '')
		FROM public.interviews AS i
		JOIN public.interview_slots AS s ON s.id = i.slot_id
		JOIN public.jobs AS j ON j.id = i.job_id
		JOIN public.companies AS c ON c.id = j.company_id
		JOIN public.applications AS a ON a.id = i.application_id
		WHERE a.candidate_id = $1::uuid
		ORDER BY s.starts_at DESC
	`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list candidate interviews: %w", err)
	}
	defer rows.Close()

	out := make([]models.CandidateInterview, 0)

	for rows.Next() {
		var v models.CandidateInterview
		if err := rows.Scan(&v.ID, &v.JobTitle, &v.CompanyName, &v.StartsAt, &v.EndsAt,
			&v.Mode, &v.Instructions, &v.Status, &v.VideoProvider); err != nil {
			return nil, fmt.Errorf("scan candidate interview: %w", err)
		}
		out = append(out, v)
	}

	return out, rows.Err()
}

// CandidateOffers returns open future slots for the candidate's shortlisted
// applications that have no scheduled interview yet.
func (r *InterviewRepository) CandidateOffers(ctx context.Context, candidateID string) ([]models.InterviewOffer, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT a.id::text, j.id::text, j.title, c.name,
		       s.id::text, s.starts_at, s.ends_at, s.mode::text,
		       COALESCE(s.location_or_instructions, '')
		FROM public.applications AS a
		JOIN public.jobs AS j ON j.id = a.job_id
		JOIN public.companies AS c ON c.id = j.company_id
		JOIN public.interview_slots AS s ON s.job_id = j.id
		WHERE a.candidate_id = $1::uuid AND a.status = 'shortlisted'
		  AND s.status = 'open' AND s.starts_at > now()
		  AND NOT EXISTS (SELECT 1 FROM public.interviews AS i WHERE i.slot_id = s.id)
		  AND NOT EXISTS (SELECT 1 FROM public.interviews AS i2
		                  WHERE i2.application_id = a.id AND i2.status = 'scheduled')
		ORDER BY j.title, a.id, s.starts_at
	`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list offers: %w", err)
	}
	defer rows.Close()

	offers := make([]models.InterviewOffer, 0)

	for rows.Next() {
		var o models.InterviewOffer
		var s models.OfferedSlot

		if err := rows.Scan(&o.ApplicationID, &o.JobID, &o.JobTitle, &o.CompanyName,
			&s.ID, &s.StartsAt, &s.EndsAt, &s.Mode, &s.Instructions); err != nil {
			return nil, fmt.Errorf("scan offer: %w", err)
		}

		if n := len(offers); n > 0 && offers[n-1].ApplicationID == o.ApplicationID {
			offers[n-1].Slots = append(offers[n-1].Slots, s)
			continue
		}

		o.Slots = []models.OfferedSlot{s}
		offers = append(offers, o)
	}

	return offers, rows.Err()
}

// Book creates the interview for the chosen slot. The booking guard trigger and
// the unique slot index make this race-safe; their errors become typed errors.
func (r *InterviewRepository) Book(
	ctx context.Context, candidateID, applicationID, slotID, roomID string, notify InterviewNotify,
) (string, error) {

	var interviewID string

	err := WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var jobID, title, company, mode, companyID string
		var startsAt time.Time

		err := tx.QueryRow(ctx, `
			SELECT j.id::text, j.title, c.name, c.id::text, s.mode::text, s.starts_at
			FROM public.applications AS a
			JOIN public.jobs AS j ON j.id = a.job_id
			JOIN public.companies AS c ON c.id = j.company_id
			JOIN public.interview_slots AS s ON s.job_id = j.id AND s.id = $3::uuid
			WHERE a.id = $2::uuid AND a.candidate_id = $1::uuid
			FOR UPDATE OF s
		`, candidateID, applicationID, slotID).Scan(&jobID, &title, &company, &companyID, &mode, &startsAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInterviewSlotNotFound
		}
		if err != nil {
			return fmt.Errorf("lock slot: %w", err)
		}

		provider, room := "", ""
		if mode == models.InterviewModeVideo {
			provider, room = models.VideoProviderWebRTC, roomID
		}

		err = tx.QueryRow(ctx, `
			INSERT INTO public.interviews
				(job_id, application_id, slot_id, scheduled_by, video_provider, video_room_id)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, NULLIF($5, ''), NULLIF($6, ''))
			RETURNING id::text
		`, jobID, applicationID, slotID, candidateID, provider, room).Scan(&interviewID)

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				return ErrInterviewSlotTaken
			case "23514":
				return fmt.Errorf("%w: %s", ErrInterviewRejected, pgErr.Message)
			}
		}
		if err != nil {
			return fmt.Errorf("book interview: %w", err)
		}

		return moderationNotifyCompany(ctx, tx, companyID, notify(title, company, startsAt))
	})

	return interviewID, err
}

// Cancel cancels a scheduled interview that has not started. byCandidate picks
// who is acting; the other party is notified. The slot stays consumed.
func (r *InterviewRepository) Cancel(
	ctx context.Context, interviewID, userID, companyID string, byCandidate bool, notify InterviewNotify,
) error {

	return WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status, title, company, candidateID, coID string
		var startsAt time.Time

		err := tx.QueryRow(ctx, `
			SELECT i.status::text, j.title, c.name, a.candidate_id::text, c.id::text, s.starts_at
			FROM public.interviews AS i
			JOIN public.interview_slots AS s ON s.id = i.slot_id
			JOIN public.jobs AS j ON j.id = i.job_id
			JOIN public.companies AS c ON c.id = j.company_id
			JOIN public.applications AS a ON a.id = i.application_id
			WHERE i.id = $1::uuid
			  AND (($2 AND a.candidate_id = $3::uuid) OR (NOT $2 AND c.id = NULLIF($4, '')::uuid))
			FOR UPDATE OF i
		`, interviewID, byCandidate, userID, companyID).Scan(&status, &title, &company, &candidateID, &coID, &startsAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInterviewNotFound
		}
		if err != nil {
			return fmt.Errorf("lock interview: %w", err)
		}

		if status != "scheduled" || !startsAt.After(time.Now()) {
			return ErrInterviewNotScheduled
		}

		if _, err := tx.Exec(ctx, `UPDATE public.interviews SET status = 'cancelled' WHERE id = $1::uuid`, interviewID); err != nil {
			return fmt.Errorf("cancel interview: %w", err)
		}

		n := notify(title, company, startsAt)

		if byCandidate {
			return moderationNotifyCompany(ctx, tx, coID, n)
		}

		n.RecipientID = candidateID

		return InsertNotification(ctx, tx, n)
	})
}

// SaveNotes stores the recruiter's notes/outcome and optionally the result.
// It is only allowed once the interview slot has started.
func (r *InterviewRepository) SaveNotes(ctx context.Context, companyID, interviewID string, req models.InterviewNotesRequest) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE public.interviews AS i
		SET recruiter_notes = NULLIF($3, ''),
		    outcome = NULLIF($4, ''),
		    status = CASE WHEN $5 = '' THEN i.status ELSE $5::public.interview_status END,
		    completed_at = CASE WHEN $5 = 'completed' THEN COALESCE(i.completed_at, now()) ELSE i.completed_at END
		FROM public.interview_slots AS s, public.jobs AS j
		WHERE i.id = $1::uuid AND s.id = i.slot_id AND j.id = i.job_id
		  AND j.company_id = $2::uuid AND s.starts_at <= now() AND i.status <> 'cancelled'
	`, interviewID, companyID, req.Notes, req.Outcome, req.Result)
	if err != nil {
		return fmt.Errorf("save interview notes: %w", err)
	}

	if tag.RowsAffected() == 1 {
		return nil
	}

	var status string
	var started bool

	err = r.pool.QueryRow(ctx, `
		SELECT i.status::text, s.starts_at <= now()
		FROM public.interviews AS i
		JOIN public.interview_slots AS s ON s.id = i.slot_id
		JOIN public.jobs AS j ON j.id = i.job_id
		WHERE i.id = $1::uuid AND j.company_id = $2::uuid
	`, interviewID, companyID).Scan(&status, &started)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInterviewNotFound
	}
	if err != nil {
		return fmt.Errorf("check interview: %w", err)
	}

	if status == "cancelled" {
		return ErrInterviewNotScheduled
	}

	return ErrInterviewNotStarted
}

// Access loads an interview together with the caller's relation to it.
func (r *InterviewRepository) Access(ctx context.Context, interviewID, userID string) (*models.InterviewAccess, error) {
	var a models.InterviewAccess

	err := r.pool.QueryRow(ctx, `
		SELECT i.id::text, j.title, c.name, COALESCE(p.full_name, ''), i.status::text, s.mode::text,
		       s.starts_at, s.ends_at, COALESCE(i.video_provider, ''), COALESCE(i.video_room_id, ''),
		       (a.candidate_id = $2::uuid),
		       EXISTS (SELECT 1 FROM public.company_memberships AS m
		               WHERE m.company_id = c.id AND m.user_id = $2::uuid AND m.status = 'active')
		FROM public.interviews AS i
		JOIN public.interview_slots AS s ON s.id = i.slot_id
		JOIN public.jobs AS j ON j.id = i.job_id
		JOIN public.companies AS c ON c.id = j.company_id
		JOIN public.applications AS a ON a.id = i.application_id
		LEFT JOIN public.profiles AS p ON p.id = a.candidate_id
		WHERE i.id = $1::uuid
	`, interviewID, userID).Scan(&a.ID, &a.JobTitle, &a.CompanyName, &a.CandidateName, &a.Status,
		&a.Mode, &a.StartsAt, &a.EndsAt, &a.VideoProvider, &a.VideoRoomID, &a.IsCandidate, &a.IsMember)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load interview access: %w", err)
	}

	return &a, nil
}
