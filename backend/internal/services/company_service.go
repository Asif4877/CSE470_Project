// MVC layer: SERVICE (business rules) for company profiles and verification.
package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"unicode"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

type companyStore interface {
	GetByUser(ctx context.Context, userID string) (*models.RecruiterCompany, error)
	Create(ctx context.Context, userID, slug string, in models.CompanyInput) (string, error)
	Update(ctx context.Context, companyID string, in models.CompanyInput) error
	CreateVerificationRequest(ctx context.Context, companyID, userID, note string) error
	ListForAdmin(ctx context.Context, status, keyword string, limit, offset int) ([]models.AdminCompanyListItem, error)
	GetForAdmin(ctx context.Context, companyID string) (*models.AdminCompanyDetail, error)
	ReviewVerification(ctx context.Context, companyID, adminID string, approve bool, reason string, notification models.NewNotification) error
}

// CompanyService enforces the company profile and verification rules.
type CompanyService struct {
	store companyStore
}

func NewCompanyService(store companyStore) *CompanyService {
	return &CompanyService{store: store}
}

// ---------------------------------------------------------------------------
// validation
// ---------------------------------------------------------------------------

// companyNormalize trims the input and validates it.
func companyNormalize(in models.CompanyInput) (models.CompanyInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Industry = strings.TrimSpace(in.Industry)
	in.Website = strings.TrimSpace(in.Website)
	in.City = strings.TrimSpace(in.City)
	in.Country = strings.TrimSpace(in.Country)

	if n := TrimmedLength(in.Name); n < 2 || n > 120 {
		return in, apperrors.Validation("company name must be 2 to 120 characters")
	}

	if TrimmedLength(in.Description) > 5000 {
		return in, apperrors.Validation("description must be at most 5000 characters")
	}

	for label, value := range map[string]string{
		"industry": in.Industry, "city": in.City, "country": in.Country,
	} {
		if TrimmedLength(value) > 100 {
			return in, apperrors.Validation(label + " must be at most 100 characters")
		}
	}

	if in.Website != "" {
		 

		if len(in.Website) > 300 {
			return in, apperrors.Validation("website address is too long")
		}
	}

	return in, nil
}

// companySlugify makes a URL-friendly slug from a company name.
func companySlugify(name string) string {
	var b strings.Builder
	lastHyphen := true

	for _, r := range strings.ToLower(name) {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
			lastHyphen = false
		} else if !lastHyphen {
			b.WriteByte('-')
			lastHyphen = true
		}
	}

	slug := strings.Trim(b.String(), "-")

	if slug == "" {
		slug = "company"
	}

	if len(slug) > 60 {
		slug = strings.Trim(slug[:60], "-")
	}

	return slug
}

func companyRandomSuffix() string {
	buf := make([]byte, 3)
	_, _ = rand.Read(buf)

	return hex.EncodeToString(buf)
}

// companyDecorate fills the permission flags the page needs.
func companyDecorate(c *models.RecruiterCompany) {
	c.CanEdit = c.MemberRole == "owner" || c.MemberRole == "admin"
	c.CanRequest = c.CanEdit &&
		(c.VerificationStatus == models.CompanyUnverified ||
			c.VerificationStatus == models.CompanyRejected)
}

// ---------------------------------------------------------------------------
// recruiter use cases
// ---------------------------------------------------------------------------

// Get returns the recruiter's company, or nil when none exists yet.
func (s *CompanyService) Get(ctx context.Context, userID string) (*models.RecruiterCompany, error) {
	company, err := s.store.GetByUser(ctx, userID)
	if err != nil || company == nil {
		return nil, err
	}

	companyDecorate(company)

	return company, nil
}

// Create registers a new company for a recruiter who has none yet.
func (s *CompanyService) Create(
	ctx context.Context,
	userID string,
	in models.CompanyInput,
) (*models.RecruiterCompany, error) {

	in, err := companyNormalize(in)
	if err != nil {
		return nil, err
	}

	existing, err := s.store.GetByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return nil, apperrors.Conflict("you already belong to a company")
	}

	slug := companySlugify(in.Name)

	for attempt := 0; attempt < 5; attempt++ {
		_, err = s.store.Create(ctx, userID, slug, in)

		if err == nil {
			return s.Get(ctx, userID)
		}

		if errors.Is(err, repositories.ErrCompanyAlreadyMember) {
			return nil, apperrors.Conflict("you already belong to a company")
		}

		if !errors.Is(err, repositories.ErrCompanySlugTaken) {
			return nil, err
		}

		slug = companySlugify(in.Name) + "-" + companyRandomSuffix()
	}

	return nil, apperrors.Conflict("could not generate a unique company address, try a different name")
}

// Update edits the profile. Only the company owner or an admin member may edit.
func (s *CompanyService) Update(
	ctx context.Context,
	userID string,
	in models.CompanyInput,
) (*models.RecruiterCompany, error) {

	in, err := companyNormalize(in)
	if err != nil {
		return nil, err
	}

	company, err := s.Get(ctx, userID)
	if err != nil {
		return nil, err
	}

	if company == nil {
		return nil, apperrors.NotFound("you have not created a company yet")
	}

	if !company.CanEdit {
		return nil, apperrors.Forbidden("only the company owner can edit the profile")
	}

	if err := s.store.Update(ctx, company.ID, in); err != nil {
		return nil, err
	}

	return s.Get(ctx, userID)
}

// RequestVerification asks the administrators to verify the company.
func (s *CompanyService) RequestVerification(
	ctx context.Context,
	userID string,
	note string,
) (*models.RecruiterCompany, error) {

	note = strings.TrimSpace(note)

	if TrimmedLength(note) > 1000 {
		return nil, apperrors.Validation("note must be at most 1000 characters")
	}

	company, err := s.Get(ctx, userID)
	if err != nil {
		return nil, err
	}

	if company == nil {
		return nil, apperrors.NotFound("you have not created a company yet")
	}

	if !company.CanEdit {
		return nil, apperrors.Forbidden("only the company owner can request verification")
	}

	switch company.VerificationStatus {
	case models.CompanyPending:
		return nil, apperrors.Conflict("a verification request is already waiting for review")
	case models.CompanyVerified:
		return nil, apperrors.Conflict("your company is already verified")
	}

	err = s.store.CreateVerificationRequest(ctx, company.ID, userID, note)

	if errors.Is(err, repositories.ErrCompanyStatusConflict) {
		return nil, apperrors.Conflict("a verification request is already waiting for review")
	}

	if err != nil {
		return nil, err
	}

	return s.Get(ctx, userID)
}

// ---------------------------------------------------------------------------
// admin use cases
// ---------------------------------------------------------------------------

var companyAdminFilters = map[string]bool{
	"pending": true, "verified": true, "rejected": true, "unverified": true, "all": true,
}

// ListForAdmin returns the verification queue.
func (s *CompanyService) ListForAdmin(
	ctx context.Context,
	status, keyword string,
	page, pageSize int,
) (models.AdminCompanyList, error) {

	if status == "" {
		status = "pending"
	}

	if !companyAdminFilters[status] {
		return models.AdminCompanyList{}, apperrors.Validation("invalid status filter")
	}

	if page < 1 || pageSize < 1 || pageSize > MaxPageSize {
		return models.AdminCompanyList{}, apperrors.Validation("invalid pagination parameters")
	}

	items, err := s.store.ListForAdmin(ctx, status, strings.TrimSpace(keyword), pageSize+1, (page-1)*pageSize)
	if err != nil {
		return models.AdminCompanyList{}, err
	}

	hasMore := len(items) > pageSize
	if hasMore {
		items = items[:pageSize]
	}

	return models.AdminCompanyList{Data: items, Page: page, PageSize: pageSize, HasMore: hasMore}, nil
}

// GetForAdmin returns one company with its decision history.
func (s *CompanyService) GetForAdmin(ctx context.Context, companyID string) (*models.AdminCompanyDetail, error) {
	if !IsUUID(companyID) {
		return nil, apperrors.Validation("invalid company ID")
	}

	detail, err := s.store.GetForAdmin(ctx, companyID)

	if errors.Is(err, repositories.ErrCompanyNotFound) {
		return nil, apperrors.NotFound("company not found")
	}

	return detail, err
}

// Decide approves or rejects a pending verification request.
func (s *CompanyService) Decide(
	ctx context.Context,
	adminID, companyID string,
	in models.VerificationDecisionInput,
) error {

	if !IsUUID(companyID) {
		return apperrors.Validation("invalid company ID")
	}

	reason := strings.TrimSpace(in.Reason)

	if TrimmedLength(reason) > 1000 {
		return apperrors.Validation("reason must be at most 1000 characters")
	}

	var approve bool

	switch strings.ToLower(strings.TrimSpace(in.Decision)) {
	case "approve":
		approve = true
	case "reject":
		if reason == "" {
			return apperrors.Validation("a reason is required when rejecting a company")
		}
	default:
		return apperrors.Validation("decision must be approve or reject")
	}

	notification := models.NewNotification{
		Type:      models.NotificationCompanyVerification,
		TargetURL: SafeTargetURL("/recruiter/company"),
	}

	if approve {
		notification.Title = "Company verified"
		notification.Body = "Your company was verified. You can now publish vacancies."
	} else {
		notification.Title = "Company verification rejected"
		notification.Body = "Your verification request was rejected. Reason: " + reason
	}

	err := s.store.ReviewVerification(ctx, companyID, adminID, approve, reason, notification)

	switch {
	case errors.Is(err, repositories.ErrCompanyNotFound):
		return apperrors.NotFound("company not found")
	case errors.Is(err, repositories.ErrCompanyNoPendingRequest):
		return apperrors.Conflict("this company has no pending verification request")
	}

	return err
}
