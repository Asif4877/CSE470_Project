package services

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

var portalUUIDPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

// IsUUID reports whether value is a canonical UUID string. Services validate
// IDs with it so malformed input returns 400 instead of a database error.
func IsUUID(value string) bool {
	return portalUUIDPattern.MatchString(value)
}

// TrimmedLength counts the characters of value after trimming whitespace.
func TrimmedLength(value string) int {
	return len([]rune(strings.TrimSpace(value)))
}

type membershipStore interface {
	GetActiveMembership(ctx context.Context, userID string) (repositories.CompanyMembership, error)
}

// RecruiterScope resolves which company a recruiter acts for. Services call it
// first so that every recruiter operation is limited to the recruiter's own
// company.
type RecruiterScope struct {
	store membershipStore
}

func NewRecruiterScope(store membershipStore) *RecruiterScope {
	return &RecruiterScope{store: store}
}

// Company returns the recruiter's active company membership.
func (s *RecruiterScope) Company(
	ctx context.Context,
	userID string,
) (repositories.CompanyMembership, error) {

	membership, err := s.store.GetActiveMembership(ctx, userID)

	if errors.Is(err, repositories.ErrNoActiveMembership) {
		return repositories.CompanyMembership{}, apperrors.Forbidden(
			"create your company profile before using recruiter features",
		)
	}

	if err != nil {
		return repositories.CompanyMembership{}, err
	}

	return membership, nil
}
