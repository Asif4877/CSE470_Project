package services

import (
	"context"
	"strings"
	"testing"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

const (
	appTestID1 = "11111111-1111-1111-1111-111111111111"
	appTestID2 = "22222222-2222-2222-2222-222222222222"
)

type fakeApplicantStore struct {
	updated  []string
	skipped  []models.SkippedApplication
	err      error
	gotIDs   []string
	gotNote  string
	gotNotif models.NewNotification
	detail   *models.RecruiterApplicationDetail
}

func (f *fakeApplicantStore) List(context.Context, string, models.RecruiterApplicationFilters, int, int) ([]models.RecruiterApplicationListItem, error) {
	return nil, nil
}

func (f *fakeApplicantStore) StatusCounts(context.Context, string, string) (map[string]int, error) {
	return map[string]int{}, nil
}

func (f *fakeApplicantStore) Get(context.Context, string, string) (*models.RecruiterApplicationDetail, error) {
	return f.detail, nil
}

func (f *fakeApplicantStore) ResumeLocation(context.Context, string, string) (string, string, error) {
	return "", "", repositories.ErrApplicantNotFound
}

func (f *fakeApplicantStore) ChangeStatuses(
	_ context.Context, _, _ string, ids []string, _, note string, notify repositories.StatusNotificationBuilder,
) ([]string, []models.SkippedApplication, error) {
	f.gotIDs, f.gotNote = ids, note
	f.gotNotif = notify("cand-1", "Go Intern", "Acme")

	return f.updated, f.skipped, f.err
}

func newApplicantService(store *fakeApplicantStore) *RecruiterApplicationService {
	scope := NewRecruiterScope(fakeMembership{m: repositories.CompanyMembership{CompanyID: "co-1"}})

	return NewRecruiterApplicationService(store, scope, nil)
}

func TestApplicantParseFilters(t *testing.T) {
	bad := []models.RecruiterApplicationQuery{
		{JobID: "nope"},
		{Status: "offered"},
		{Sort: "random"},
		{SubmittedFrom: "01/02/2026"},
		{SubmittedFrom: "2026-02-10", SubmittedTo: "2026-02-01"},
		{Keyword: strings.Repeat("x", 101)},
	}

	for _, q := range bad {
		if _, err := applicantParseFilters(q); !apperrors.Is(err, apperrors.KindValidation) {
			t.Errorf("%+v: expected validation error, got %v", q, err)
		}
	}

	f, err := applicantParseFilters(models.RecruiterApplicationQuery{
		Status: "shortlisted", Sort: "oldest", SubmittedFrom: "2026-02-01", SubmittedTo: "2026-02-01",
	})
	if err != nil || !f.OldestFirst || f.Status != "shortlisted" {
		t.Fatalf("valid filters rejected: %v %+v", err, f)
	}

	// The "to" date is inclusive, so the repository gets the next midnight.
	if f.SubmittedToExcl.Sub(*f.SubmittedFrom).Hours() != 24 {
		t.Errorf("to-date should be exclusive next day: %v .. %v", f.SubmittedFrom, f.SubmittedToExcl)
	}
}

func TestApplicantNormalizeIDs(t *testing.T) {
	if _, err := applicantNormalizeIDs(nil); !apperrors.Is(err, apperrors.KindValidation) {
		t.Error("empty selection must be rejected")
	}

	if _, err := applicantNormalizeIDs([]string{"bad"}); !apperrors.Is(err, apperrors.KindValidation) {
		t.Error("invalid id must be rejected")
	}

	many := make([]string, 101)
	for i := range many {
		many[i] = appTestID1
	}

	if _, err := applicantNormalizeIDs(many); !apperrors.Is(err, apperrors.KindValidation) {
		t.Error("more than 100 ids must be rejected")
	}

	ids, err := applicantNormalizeIDs([]string{appTestID1, strings.ToUpper(appTestID1), appTestID2})
	if err != nil || len(ids) != 2 {
		t.Fatalf("duplicates must be removed: %v %v", ids, err)
	}
}

func TestApplicantChangeStatusRules(t *testing.T) {
	ctx := context.Background()

	// invalid stage
	svc := newApplicantService(&fakeApplicantStore{})
	if _, err := svc.ChangeStatus(ctx, "u", appTestID1, models.ChangeStatusRequest{Status: "offered"}); !apperrors.Is(err, apperrors.KindValidation) {
		t.Errorf("unknown stage must be rejected, got %v", err)
	}

	// note too long
	long := models.ChangeStatusRequest{Status: "rejected", Note: strings.Repeat("n", 1001)}
	if _, err := svc.ChangeStatus(ctx, "u", appTestID1, long); !apperrors.Is(err, apperrors.KindValidation) {
		t.Errorf("long note must be rejected, got %v", err)
	}

	// unchanged status becomes a conflict with the repository's reason
	store := &fakeApplicantStore{skipped: []models.SkippedApplication{{ApplicationID: appTestID1, Reason: "already in this stage"}}}
	if _, err := newApplicantService(store).ChangeStatus(ctx, "u", appTestID1, models.ChangeStatusRequest{Status: "shortlisted"}); !apperrors.Is(err, apperrors.KindConflict) {
		t.Errorf("same-status move must be a conflict, got %v", err)
	}

	// not found maps to 404
	store = &fakeApplicantStore{err: repositories.ErrApplicantNotFound}
	if _, err := newApplicantService(store).ChangeStatus(ctx, "u", appTestID1, models.ChangeStatusRequest{Status: "shortlisted"}); !apperrors.Is(err, apperrors.KindNotFound) {
		t.Errorf("missing application must be 404, got %v", err)
	}

	// success: note is trimmed and the candidate notification is built
	store = &fakeApplicantStore{updated: []string{appTestID1}, detail: &models.RecruiterApplicationDetail{ID: appTestID1}}
	if _, err := newApplicantService(store).ChangeStatus(ctx, "u", appTestID1, models.ChangeStatusRequest{Status: "shortlisted", Note: "  great  "}); err != nil {
		t.Fatalf("valid change failed: %v", err)
	}

	if store.gotNote != "great" || store.gotNotif.RecipientID != "cand-1" ||
		store.gotNotif.Type != models.NotificationApplicationStatus ||
		!strings.Contains(store.gotNotif.Body, "Shortlisted") ||
		!strings.Contains(store.gotNotif.Body, "Go Intern") ||
		store.gotNotif.TargetURL != "/candidate/applications" {
		t.Errorf("unexpected note/notification: %q %+v", store.gotNote, store.gotNotif)
	}
}

func TestApplicantBulkChange(t *testing.T) {
	store := &fakeApplicantStore{
		updated: []string{appTestID1},
		skipped: []models.SkippedApplication{{ApplicationID: appTestID2, Reason: "already in this stage"}},
	}

	res, err := newApplicantService(store).BulkChangeStatus(context.Background(), "u", models.BulkStatusRequest{
		ApplicationIDs: []string{appTestID1, appTestID2}, Status: "under_review",
	})
	if err != nil || res.Updated != 1 || len(res.Skipped) != 1 {
		t.Fatalf("unexpected bulk result: %v %+v", err, res)
	}

	if len(store.gotIDs) != 2 {
		t.Errorf("both ids should reach the repository, got %v", store.gotIDs)
	}
}

func TestAnalyticsSummarize(t *testing.T) {
	total, stages, rate := analyticsSummarize(nil)
	if total != 0 || rate != nil || stages.Shortlisted != 0 {
		t.Fatalf("no data must give a nil rate, got %d %v", total, rate)
	}

	total, stages, rate = analyticsSummarize([]models.JobStageCounts{
		{Total: 6, Submitted: 2, UnderReview: 2, Shortlisted: 1, Rejected: 1},
		{Total: 2, Shortlisted: 1, Rejected: 1},
		{Total: 0},
	})

	if total != 8 || stages.Shortlisted != 2 || stages.Rejected != 2 || stages.Submitted != 2 {
		t.Errorf("wrong totals: %d %+v", total, stages)
	}

	if rate == nil || *rate != 0.25 {
		t.Errorf("shortlist rate should be 2/8, got %v", rate)
	}
}
