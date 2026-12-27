package services

import (
	"context"
	"strings"
	"testing"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

type fakeModerationStore struct {
	pending    bool
	createErr  error
	report     models.AdminJobReport
	reportErr  error
	summary    models.ModeratedJobSummary
	summaryErr error
	created    int
	hidden     bool
	gotNotif   models.NewNotification
}

func (f *fakeModerationStore) HasPendingReport(context.Context, string, string) (bool, error) {
	return f.pending, nil
}

func (f *fakeModerationStore) CreateReport(context.Context, string, string, string, string) (string, error) {
	f.created++
	return "r1", f.createErr
}

func (f *fakeModerationStore) ListCandidateReports(context.Context, string) ([]models.CandidateJobReport, error) {
	return nil, nil
}

func (f *fakeModerationStore) ListReports(context.Context, string, int, int) ([]models.AdminJobReport, error) {
	return make([]models.AdminJobReport, 3), nil
}

func (f *fakeModerationStore) GetReport(context.Context, string) (models.AdminJobReport, error) {
	return f.report, f.reportErr
}

func (f *fakeModerationStore) DismissReport(context.Context, string, string, string) error {
	return nil
}

func (f *fakeModerationStore) HideJobForReport(_ context.Context, _, _, _ string, n models.NewNotification) error {
	f.hidden, f.gotNotif = true, n
	return nil
}

func (f *fakeModerationStore) GetJobSummary(context.Context, string) (models.ModeratedJobSummary, error) {
	return f.summary, f.summaryErr
}

func (f *fakeModerationStore) RestoreJob(_ context.Context, _, _, _ string, n models.NewNotification) error {
	f.gotNotif = n
	return nil
}

func (f *fakeModerationStore) ListHiddenJobs(context.Context) ([]models.HiddenJob, error) {
	return nil, nil
}

func (f *fakeModerationStore) ListModerationHistory(context.Context, string) ([]models.ModerationAction, error) {
	return nil, nil
}

const modTestID = "33333333-3333-3333-3333-333333333333"

func TestModerationReportValidation(t *testing.T) {
	bad := []models.SubmitJobReportRequest{
		{Reason: "  ab "},
		{Reason: strings.Repeat("x", 201)},
		{Reason: "scam", Details: strings.Repeat("d", 2001)},
	}

	for _, req := range bad {
		if _, _, err := moderationValidateReport(req); !apperrors.Is(err, apperrors.KindValidation) {
			t.Errorf("%+v should be rejected, got %v", req, err)
		}
	}

	reason, _, err := moderationValidateReport(models.SubmitJobReportRequest{Reason: "  Fake salary  "})
	if err != nil || reason != "Fake salary" {
		t.Fatalf("valid report rejected: %q %v", reason, err)
	}
}

func TestSubmitReportPreventsDuplicates(t *testing.T) {
	ctx := context.Background()
	req := models.SubmitJobReportRequest{Reason: "Looks like a scam"}

	store := &fakeModerationStore{pending: true}
	if err := NewModerationService(store).SubmitReport(ctx, "u", modTestID, req); !apperrors.Is(err, apperrors.KindConflict) || store.created != 0 {
		t.Errorf("an active report must block a new one, got %v (created %d)", err, store.created)
	}

	// the unique index can still fire on a double click
	store = &fakeModerationStore{createErr: repositories.ErrModerationDuplicateReport}
	if err := NewModerationService(store).SubmitReport(ctx, "u", modTestID, req); !apperrors.Is(err, apperrors.KindConflict) {
		t.Errorf("index violation must be a conflict, got %v", err)
	}

	store = &fakeModerationStore{createErr: repositories.ErrModerationJobNotReportable}
	if err := NewModerationService(store).SubmitReport(ctx, "u", modTestID, req); !apperrors.Is(err, apperrors.KindNotFound) {
		t.Errorf("unpublished vacancy must be 404, got %v", err)
	}

	if err := NewModerationService(&fakeModerationStore{}).SubmitReport(ctx, "u", modTestID, req); err != nil {
		t.Errorf("valid report failed: %v", err)
	}

	if err := NewModerationService(&fakeModerationStore{}).SubmitReport(ctx, "u", "bad", req); !apperrors.Is(err, apperrors.KindValidation) {
		t.Errorf("bad id must be rejected, got %v", err)
	}
}

func TestHideJobRules(t *testing.T) {
	ctx := context.Background()

	pending := models.AdminJobReport{Status: models.ReportStatusPending, JobTitle: "Fake Job"}

	if err := NewModerationService(&fakeModerationStore{report: pending}).HideJob(ctx, "a", modTestID, models.HideJobRequest{Reason: "  "}); !apperrors.Is(err, apperrors.KindValidation) {
		t.Errorf("a hide reason is required, got %v", err)
	}

	resolved := models.AdminJobReport{Status: models.ReportStatusDismissed}
	if err := NewModerationService(&fakeModerationStore{report: resolved}).HideJob(ctx, "a", modTestID, models.HideJobRequest{Reason: "misleading"}); !apperrors.Is(err, apperrors.KindConflict) {
		t.Errorf("resolved report must be a conflict, got %v", err)
	}

	missing := &fakeModerationStore{reportErr: repositories.ErrModerationReportNotFound}
	if err := NewModerationService(missing).HideJob(ctx, "a", modTestID, models.HideJobRequest{Reason: "misleading"}); !apperrors.Is(err, apperrors.KindNotFound) {
		t.Errorf("unknown report must be 404, got %v", err)
	}

	store := &fakeModerationStore{report: pending}
	if err := NewModerationService(store).HideJob(ctx, "a", modTestID, models.HideJobRequest{Reason: "misleading pay"}); err != nil {
		t.Fatalf("hide failed: %v", err)
	}

	if !store.hidden || store.gotNotif.Type != models.NotificationJobModeration ||
		!strings.Contains(store.gotNotif.Body, "Fake Job") || !strings.Contains(store.gotNotif.Body, "misleading pay") {
		t.Errorf("unexpected notification: %+v", store.gotNotif)
	}
}

func TestRestoreRequiresHiddenJob(t *testing.T) {
	ctx := context.Background()

	visible := &fakeModerationStore{summary: models.ModeratedJobSummary{Title: "J", ModerationStatus: "visible"}}
	if err := NewModerationService(visible).RestoreJob(ctx, "a", modTestID, models.RestoreJobRequest{}); !apperrors.Is(err, apperrors.KindConflict) {
		t.Errorf("restoring a visible vacancy must be a conflict, got %v", err)
	}

	hidden := &fakeModerationStore{summary: models.ModeratedJobSummary{Title: "J", ModerationStatus: "hidden"}}
	if err := NewModerationService(hidden).RestoreJob(ctx, "a", modTestID, models.RestoreJobRequest{Reason: "ok now"}); err != nil {
		t.Fatalf("restore failed: %v", err)
	}
}

func TestListReportsFilters(t *testing.T) {
	svc := NewModerationService(&fakeModerationStore{})

	if _, err := svc.ListReports(context.Background(), "weird", 1, 10); !apperrors.Is(err, apperrors.KindValidation) {
		t.Error("unknown status must be rejected")
	}

	page, err := svc.ListReports(context.Background(), "", 1, 2)
	if err != nil || len(page.Data) != 2 || !page.HasMore {
		t.Fatalf("paging wrong: %v %+v", err, page)
	}
}
