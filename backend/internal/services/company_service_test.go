package services

import (
	"context"
	"strings"
	"testing"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

type fakeCompanyStore struct {
	company   *models.RecruiterCompany
	created   int
	slugs     []string
	slugBusy  map[string]bool
	reviewed  []models.NewNotification
	reviewErr error
	requested bool
}

func (f *fakeCompanyStore) GetByUser(context.Context, string) (*models.RecruiterCompany, error) {
	if f.company == nil {
		return nil, nil
	}
	c := *f.company
	return &c, nil
}

func (f *fakeCompanyStore) Create(_ context.Context, _ string, slug string, in models.CompanyInput) (string, error) {
	f.slugs = append(f.slugs, slug)
	if f.slugBusy[slug] {
		return "", repositories.ErrCompanySlugTaken
	}
	f.created++
	f.company = &models.RecruiterCompany{ID: "c1", Name: in.Name, VerificationStatus: "unverified", MemberRole: "owner"}
	return "c1", nil
}

func (f *fakeCompanyStore) Update(context.Context, string, models.CompanyInput) error { return nil }
func (f *fakeCompanyStore) CreateVerificationRequest(context.Context, string, string, string) error {
	f.requested = true
	return nil
}
func (f *fakeCompanyStore) ListForAdmin(context.Context, string, string, int, int) ([]models.AdminCompanyListItem, error) {
	return nil, nil
}
func (f *fakeCompanyStore) GetForAdmin(context.Context, string) (*models.AdminCompanyDetail, error) {
	return nil, nil
}
func (f *fakeCompanyStore) ReviewVerification(_ context.Context, _, _ string, _ bool, _ string, n models.NewNotification) error {
	f.reviewed = append(f.reviewed, n)
	return f.reviewErr
}

func TestCompanyValidation(t *testing.T) {
	bad := []models.CompanyInput{
		{Name: "A"},
		{Name: strings.Repeat("x", 121)},
		{Name: "Acme", Website: "ftp://acme.com"},
		{Name: "Acme", Website: "acme.com"},
		{Name: "Acme", Industry: strings.Repeat("x", 101)},
	}
	for i, in := range bad {
		if _, err := companyNormalize(in); !apperrors.Is(err, apperrors.KindValidation) {
			t.Fatalf("case %d should be a validation error, got %v", i, err)
		}
	}

	good, err := companyNormalize(models.CompanyInput{Name: "  Acme Ltd ", Website: "https://acme.com"})
	if err != nil || good.Name != "Acme Ltd" {
		t.Fatalf("valid input rejected: %v %+v", err, good)
	}
}

func TestCompanySlugify(t *testing.T) {
	cases := map[string]string{
		"Acme Ltd.":           "acme-ltd",
		"  --Hello  World!! ": "hello-world",
		"Ünïcode":             "n-code",
		"!!!":                 "company",
	}
	for in, want := range cases {
		if got := companySlugify(in); got != want {
			t.Fatalf("slugify(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCompanyCreateRetriesSlug(t *testing.T) {
	store := &fakeCompanyStore{slugBusy: map[string]bool{"acme": true}}
	svc := NewCompanyService(store)

	company, err := svc.Create(context.Background(), "u1", models.CompanyInput{Name: "Acme"})
	if err != nil || company == nil {
		t.Fatalf("create failed: %v", err)
	}
	if len(store.slugs) != 2 || store.slugs[0] != "acme" || !strings.HasPrefix(store.slugs[1], "acme-") {
		t.Fatalf("slug retry wrong: %v", store.slugs)
	}
	if !company.CanEdit || !company.CanRequest {
		t.Fatal("owner of an unverified company should be able to edit and request verification")
	}

	if _, err := svc.Create(context.Background(), "u1", models.CompanyInput{Name: "Another"}); !apperrors.Is(err, apperrors.KindConflict) {
		t.Fatalf("second company must conflict, got %v", err)
	}
}

func TestCompanyRequestVerificationRules(t *testing.T) {
	for status, wantErr := range map[string]bool{"unverified": false, "rejected": false, "pending": true, "verified": true} {
		store := &fakeCompanyStore{company: &models.RecruiterCompany{ID: "c1", VerificationStatus: status, MemberRole: "owner"}}
		_, err := NewCompanyService(store).RequestVerification(context.Background(), "u1", "")
		if (err != nil) != wantErr || store.requested == wantErr {
			t.Fatalf("status %s: err=%v requested=%v", status, err, store.requested)
		}
	}

	store := &fakeCompanyStore{company: &models.RecruiterCompany{ID: "c1", VerificationStatus: "unverified", MemberRole: "recruiter"}}
	if _, err := NewCompanyService(store).RequestVerification(context.Background(), "u1", ""); !apperrors.Is(err, apperrors.KindForbidden) {
		t.Fatalf("non-owner must be forbidden, got %v", err)
	}
}

func TestCompanyDecisionRules(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	store := &fakeCompanyStore{}
	svc := NewCompanyService(store)

	if err := svc.Decide(context.Background(), "a", id, models.VerificationDecisionInput{Decision: "reject"}); !apperrors.Is(err, apperrors.KindValidation) {
		t.Fatalf("reject without reason must fail, got %v", err)
	}
	if err := svc.Decide(context.Background(), "a", id, models.VerificationDecisionInput{Decision: "maybe"}); !apperrors.Is(err, apperrors.KindValidation) {
		t.Fatalf("unknown decision must fail, got %v", err)
	}
	if err := svc.Decide(context.Background(), "a", "bad", models.VerificationDecisionInput{Decision: "approve"}); !apperrors.Is(err, apperrors.KindValidation) {
		t.Fatalf("bad id must fail, got %v", err)
	}
	if len(store.reviewed) != 0 {
		t.Fatal("invalid decisions must not reach the store")
	}

	if err := svc.Decide(context.Background(), "a", id, models.VerificationDecisionInput{Decision: "approve"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Decide(context.Background(), "a", id, models.VerificationDecisionInput{Decision: "reject", Reason: "fake website"}); err != nil {
		t.Fatal(err)
	}
	if len(store.reviewed) != 2 || store.reviewed[0].Title != "Company verified" ||
		!strings.Contains(store.reviewed[1].Body, "fake website") ||
		store.reviewed[1].TargetURL != "/recruiter/company" {
		t.Fatalf("notifications wrong: %+v", store.reviewed)
	}

	store.reviewErr = repositories.ErrCompanyNoPendingRequest
	if err := svc.Decide(context.Background(), "a", id, models.VerificationDecisionInput{Decision: "approve"}); !apperrors.Is(err, apperrors.KindConflict) {
		t.Fatalf("no pending request must conflict, got %v", err)
	}
}
