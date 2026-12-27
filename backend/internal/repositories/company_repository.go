// MVC layer: MODEL (data access) - all SQL for company profiles and
// verification lives here. Business rules are decided in the service layer.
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
	ErrCompanySlugTaken        = errors.New("company slug already in use")
	ErrCompanyAlreadyMember    = errors.New("user already belongs to a company")
	ErrCompanyNotFound         = errors.New("company not found")
	ErrCompanyNoPendingRequest = errors.New("company has no pending verification request")
	ErrCompanyStatusConflict   = errors.New("company verification status does not allow this action")
)

type CompanyRepository struct {
	pool *pgxpool.Pool
}

func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

// GetByUser returns the company the user actively belongs to, or nil.
func (r *CompanyRepository) GetByUser(
	ctx context.Context,
	userID string,
) (*models.RecruiterCompany, error) {

	var c models.RecruiterCompany

	err := r.pool.QueryRow(ctx, `
		SELECT
			c.id::text, c.name, c.slug,
			COALESCE(c.description, ''), COALESCE(c.industry, ''),
			COALESCE(c.website, ''), COALESCE(c.city, ''), COALESCE(c.country, ''),
			c.verification_status::text, cm.role::text,
			c.created_at, c.updated_at
		FROM public.company_memberships AS cm
		JOIN public.companies AS c ON c.id = cm.company_id
		WHERE cm.user_id = $1::uuid AND cm.status = 'active'
		ORDER BY cm.joined_at
		LIMIT 1
	`, userID).Scan(
		&c.ID, &c.Name, &c.Slug, &c.Description, &c.Industry,
		&c.Website, &c.City, &c.Country, &c.VerificationStatus,
		&c.MemberRole, &c.CreatedAt, &c.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get company by user: %w", err)
	}

	latest, err := r.latestRequest(ctx, c.ID)
	if err != nil {
		return nil, err
	}

	c.LatestRequest = latest

	return &c, nil
}

func (r *CompanyRepository) latestRequest(
	ctx context.Context,
	companyID string,
) (*models.VerificationRequest, error) {

	var q models.VerificationRequest

	err := r.pool.QueryRow(ctx, `
		SELECT
			v.id::text, v.status::text,
			COALESCE(v.submission_note, ''), COALESCE(v.rejection_reason, ''),
			COALESCE(p.full_name, ''), v.submitted_at, v.reviewed_at
		FROM public.company_verification_requests AS v
		LEFT JOIN public.profiles AS p ON p.id = v.reviewed_by
		WHERE v.company_id = $1::uuid
		ORDER BY v.submitted_at DESC, v.id
		LIMIT 1
	`, companyID).Scan(
		&q.ID, &q.Status, &q.SubmissionNote, &q.RejectionReason,
		&q.ReviewerName, &q.SubmittedAt, &q.ReviewedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get latest verification request: %w", err)
	}

	return &q, nil
}

// Create inserts the company and its owner membership in one transaction.
// It returns ErrCompanySlugTaken when the slug exists (the service retries with
// a different slug) and ErrCompanyAlreadyMember when the user already belongs
// to a company.
func (r *CompanyRepository) Create(
	ctx context.Context,
	userID string,
	slug string,
	in models.CompanyInput,
) (string, error) {

	var companyID string

	err := WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		// Serialise concurrent creations by the same user.
		if _, err := tx.Exec(ctx,
			`SELECT pg_advisory_xact_lock(hashtext($1))`, "company-create:"+userID,
		); err != nil {
			return fmt.Errorf("lock company creation: %w", err)
		}

		var exists bool

		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM public.company_memberships
				WHERE user_id = $1::uuid AND status = 'active'
			)
		`, userID).Scan(&exists); err != nil {
			return fmt.Errorf("check existing membership: %w", err)
		}

		if exists {
			return ErrCompanyAlreadyMember
		}

		err := tx.QueryRow(ctx, `
			INSERT INTO public.companies
				(name, slug, description, industry, website, city, country, created_by)
			VALUES
				($1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''),
				 NULLIF($6, ''), NULLIF($7, ''), $8::uuid)
			RETURNING id::text
		`, in.Name, slug, in.Description, in.Industry, in.Website,
			in.City, in.Country, userID).Scan(&companyID)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO public.company_memberships (company_id, user_id, role, status)
			VALUES ($1::uuid, $2::uuid, 'owner', 'active')
		`, companyID, userID)

		return err
	})

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "companies_slug_key" {
		return "", ErrCompanySlugTaken
	}

	if err != nil {
		if errors.Is(err, ErrCompanyAlreadyMember) {
			return "", err
		}

		return "", fmt.Errorf("create company: %w", err)
	}

	return companyID, nil
}

// Update changes the profile fields of a company.
func (r *CompanyRepository) Update(
	ctx context.Context,
	companyID string,
	in models.CompanyInput,
) error {

	tag, err := r.pool.Exec(ctx, `
		UPDATE public.companies
		SET name = $2,
		    description = NULLIF($3, ''),
		    industry = NULLIF($4, ''),
		    website = NULLIF($5, ''),
		    city = NULLIF($6, ''),
		    country = NULLIF($7, '')
		WHERE id = $1::uuid
	`, companyID, in.Name, in.Description, in.Industry, in.Website, in.City, in.Country)
	if err != nil {
		return fmt.Errorf("update company: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrCompanyNotFound
	}

	return nil
}

// CreateVerificationRequest adds a pending request and marks the company
// pending, atomically. It returns ErrCompanyStatusConflict when the company is
// not unverified/rejected (for example a concurrent request won the race).
func (r *CompanyRepository) CreateVerificationRequest(
	ctx context.Context,
	companyID string,
	userID string,
	note string,
) error {

	err := WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		tag, err := tx.Exec(ctx, `
			UPDATE public.companies
			SET verification_status = 'pending'
			WHERE id = $1::uuid
			  AND verification_status IN ('unverified', 'rejected')
		`, companyID)
		if err != nil {
			return err
		}

		if tag.RowsAffected() == 0 {
			return ErrCompanyStatusConflict
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO public.company_verification_requests
				(company_id, submitted_by, submission_note)
			VALUES ($1::uuid, $2::uuid, NULLIF($3, ''))
		`, companyID, userID, note)

		return err
	})

	if errors.Is(err, ErrCompanyStatusConflict) {
		return err
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrCompanyStatusConflict
	}

	if err != nil {
		return fmt.Errorf("create verification request: %w", err)
	}

	return nil
}

// ListForAdmin returns the verification queue. status "all" disables the filter.
func (r *CompanyRepository) ListForAdmin(
	ctx context.Context,
	status string,
	keyword string,
	limit int,
	offset int,
) ([]models.AdminCompanyListItem, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			c.id::text, c.name, COALESCE(c.industry, ''), COALESCE(c.website, ''),
			COALESCE(c.city, ''), COALESCE(c.country, ''),
			c.verification_status::text,
			(SELECT COUNT(*)::int FROM public.company_memberships m
			  WHERE m.company_id = c.id AND m.status = 'active'),
			COALESCE(op.full_name, ''), COALESCE(ou.email, ''),
			c.created_at,
			lr.id::text, lr.status::text, COALESCE(lr.submission_note, ''),
			COALESCE(lr.rejection_reason, ''), COALESCE(lp.full_name, ''),
			lr.submitted_at, lr.reviewed_at
		FROM public.companies AS c
		LEFT JOIN public.profiles AS op ON op.id = c.created_by
		LEFT JOIN auth.users AS ou ON ou.id = c.created_by
		LEFT JOIN LATERAL (
			SELECT v.* FROM public.company_verification_requests v
			WHERE v.company_id = c.id
			ORDER BY v.submitted_at DESC, v.id
			LIMIT 1
		) AS lr ON TRUE
		LEFT JOIN public.profiles AS lp ON lp.id = lr.reviewed_by
		WHERE ($1 = 'all' OR c.verification_status::text = $1)
		  AND ($2 = ''
		       OR strpos(LOWER(c.name), LOWER($2)) > 0
		       OR strpos(LOWER(COALESCE(c.industry, '')), LOWER($2)) > 0)
		ORDER BY COALESCE(lr.submitted_at, c.created_at) DESC, c.id
		LIMIT $3 OFFSET $4
	`, status, keyword, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list companies for admin: %w", err)
	}
	defer rows.Close()

	items := make([]models.AdminCompanyListItem, 0)

	for rows.Next() {
		var it models.AdminCompanyListItem
		var reqID, reqStatus, reqNote, reqReason, reqReviewer *string
		var submitted, reviewed *time.Time

		if err := rows.Scan(
			&it.ID, &it.Name, &it.Industry, &it.Website, &it.City, &it.Country,
			&it.VerificationStatus, &it.MemberCount, &it.OwnerName, &it.OwnerEmail,
			&it.CreatedAt,
			&reqID, &reqStatus, &reqNote, &reqReason, &reqReviewer,
			&submitted, &reviewed,
		); err != nil {
			return nil, fmt.Errorf("scan admin company: %w", err)
		}

		if reqID != nil {
			it.LatestRequest = &models.VerificationRequest{
				ID: *reqID, Status: *reqStatus, SubmissionNote: *reqNote,
				RejectionReason: *reqReason, ReviewerName: *reqReviewer,
				SubmittedAt: *submitted, ReviewedAt: reviewed,
			}
		}

		items = append(items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read admin companies: %w", err)
	}

	return items, nil
}

// GetForAdmin returns one company with its full verification history.
func (r *CompanyRepository) GetForAdmin(
	ctx context.Context,
	companyID string,
) (*models.AdminCompanyDetail, error) {

	var d models.AdminCompanyDetail

	err := r.pool.QueryRow(ctx, `
		SELECT
			c.id::text, c.name, c.slug, COALESCE(c.description, ''),
			COALESCE(c.industry, ''), COALESCE(c.website, ''),
			COALESCE(c.city, ''), COALESCE(c.country, ''),
			c.verification_status::text,
			(SELECT COUNT(*)::int FROM public.company_memberships m
			  WHERE m.company_id = c.id AND m.status = 'active'),
			COALESCE(op.full_name, ''), COALESCE(ou.email, ''), c.created_at
		FROM public.companies AS c
		LEFT JOIN public.profiles AS op ON op.id = c.created_by
		LEFT JOIN auth.users AS ou ON ou.id = c.created_by
		WHERE c.id = $1::uuid
	`, companyID).Scan(
		&d.ID, &d.Name, &d.Slug, &d.Description, &d.Industry, &d.Website,
		&d.City, &d.Country, &d.VerificationStatus, &d.MemberCount,
		&d.OwnerName, &d.OwnerEmail, &d.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCompanyNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get company for admin: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			v.id::text, v.status::text,
			COALESCE(v.submission_note, ''), COALESCE(v.rejection_reason, ''),
			COALESCE(p.full_name, ''), v.submitted_at, v.reviewed_at
		FROM public.company_verification_requests AS v
		LEFT JOIN public.profiles AS p ON p.id = v.reviewed_by
		WHERE v.company_id = $1::uuid
		ORDER BY v.submitted_at DESC, v.id
	`, companyID)
	if err != nil {
		return nil, fmt.Errorf("list verification requests: %w", err)
	}
	defer rows.Close()

	d.Requests = make([]models.VerificationRequest, 0)

	for rows.Next() {
		var q models.VerificationRequest

		if err := rows.Scan(
			&q.ID, &q.Status, &q.SubmissionNote, &q.RejectionReason,
			&q.ReviewerName, &q.SubmittedAt, &q.ReviewedAt,
		); err != nil {
			return nil, fmt.Errorf("scan verification request: %w", err)
		}

		d.Requests = append(d.Requests, q)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read verification requests: %w", err)
	}

	if len(d.Requests) > 0 {
		first := d.Requests[0]
		d.LatestRequest = &first
	}

	return &d, nil
}

// ReviewVerification records the admin's decision and notifies every active
// member of the company, all in one transaction. approve=true verifies the
// company; otherwise it is rejected with reason. notification is a template:
// the recipient is filled in for each member.
func (r *CompanyRepository) ReviewVerification(
	ctx context.Context,
	companyID string,
	adminID string,
	approve bool,
	reason string,
	notification models.NewNotification,
) error {

	return WithTx(ctx, r.pool, func(tx pgx.Tx) error {

		var companyStatus string

		err := tx.QueryRow(ctx, `
			SELECT verification_status::text
			FROM public.companies
			WHERE id = $1::uuid
			FOR UPDATE
		`, companyID).Scan(&companyStatus)

		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCompanyNotFound
		}

		if err != nil {
			return fmt.Errorf("lock company: %w", err)
		}

		var requestID string

		err = tx.QueryRow(ctx, `
			SELECT id::text
			FROM public.company_verification_requests
			WHERE company_id = $1::uuid AND status = 'pending'
			FOR UPDATE
		`, companyID).Scan(&requestID)

		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCompanyNoPendingRequest
		}

		if err != nil {
			return fmt.Errorf("lock verification request: %w", err)
		}

		requestStatus, companyNew := "rejected", "rejected"
		if approve {
			requestStatus, companyNew = "approved", "verified"
		}

		if _, err := tx.Exec(ctx, `
			UPDATE public.company_verification_requests
			SET status = $2::public.verification_request_status,
			    reviewed_by = $3::uuid,
			    reviewed_at = now(),
			    rejection_reason = CASE WHEN $2 = 'rejected' THEN $4 ELSE NULL END
			WHERE id = $1::uuid
		`, requestID, requestStatus, adminID, reason); err != nil {
			return fmt.Errorf("update verification request: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			UPDATE public.companies
			SET verification_status = $2::public.company_verification_status
			WHERE id = $1::uuid
		`, companyID, companyNew); err != nil {
			return fmt.Errorf("update company status: %w", err)
		}

		rows, err := tx.Query(ctx, `
			SELECT user_id::text
			FROM public.company_memberships
			WHERE company_id = $1::uuid AND status = 'active'
		`, companyID)
		if err != nil {
			return fmt.Errorf("list company members: %w", err)
		}

		var members []string

		for rows.Next() {
			var id string

			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return fmt.Errorf("scan member: %w", err)
			}

			members = append(members, id)
		}

		rows.Close()

		if err := rows.Err(); err != nil {
			return fmt.Errorf("read members: %w", err)
		}

		for _, memberID := range members {
			n := notification
			n.RecipientID = memberID

			if err := InsertNotification(ctx, tx, n); err != nil {
				return err
			}
		}

		return nil
	})
}
