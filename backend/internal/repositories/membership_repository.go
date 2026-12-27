package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNoActiveMembership means the user does not belong to any company yet.
var ErrNoActiveMembership = errors.New("user has no active company membership")

// CompanyMembership describes the company a recruiter works for.
type CompanyMembership struct {
	CompanyID          string
	CompanyName        string
	MemberRole         string // owner, admin, recruiter, hiring_manager
	VerificationStatus string // unverified, pending, verified, rejected
}

// MembershipRepository answers "which company does this recruiter act for?".
// Every recruiter feature (vacancies, applicants, interviews, analytics) uses it
// so a recruiter can only ever touch their own company's data.
type MembershipRepository struct {
	pool *pgxpool.Pool
}

func NewMembershipRepository(pool *pgxpool.Pool) *MembershipRepository {
	return &MembershipRepository{pool: pool}
}

// GetActiveMembership returns the recruiter's active company membership, or
// ErrNoActiveMembership when none exists.
func (r *MembershipRepository) GetActiveMembership(
	ctx context.Context,
	userID string,
) (CompanyMembership, error) {

	var m CompanyMembership

	err := r.pool.QueryRow(ctx, `
		SELECT
			c.id::text,
			c.name,
			cm.role::text,
			c.verification_status::text
		FROM public.company_memberships AS cm
		JOIN public.companies AS c ON c.id = cm.company_id
		WHERE cm.user_id = $1::uuid
		  AND cm.status = 'active'
		ORDER BY cm.joined_at
		LIMIT 1
	`, userID).Scan(&m.CompanyID, &m.CompanyName, &m.MemberRole, &m.VerificationStatus)

	if errors.Is(err, pgx.ErrNoRows) {
		return CompanyMembership{}, ErrNoActiveMembership
	}

	if err != nil {
		return CompanyMembership{}, fmt.Errorf("get company membership: %w", err)
	}

	return m, nil
}
