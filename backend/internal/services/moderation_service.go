// MVC layer: SERVICE (business rules) for suspicious-job reporting and admin
// job moderation (dismiss, hide, restore; every decision is retained).
package services

import (
	"context"
	"errors"
	"strings"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

const (
	reportReasonMin    = 3
	reportReasonMax    = 200
	reportDetailsMax   = 2000
	moderationNoteMax  = 1000
	moderationHideMin  = 3
	moderationPageSize = 50
)

type moderationStore interface {
	HasPendingReport(ctx context.Context, jobID, reporterID string) (bool, error)
	CreateReport(ctx context.Context, jobID, reporterID, reason, details string) (string, error)
	ListCandidateReports(ctx context.Context, candidateID string) ([]models.CandidateJobReport, error)
	ListReports(ctx context.Context, status string, limit, offset int) ([]models.AdminJobReport, error)
	GetReport(ctx context.Context, reportID string) (models.AdminJobReport, error)
	DismissReport(ctx context.Context, adminID, reportID, note string) error
	HideJobForReport(ctx context.Context, adminID, reportID, reason string, n models.NewNotification) error
	GetJobSummary(ctx context.Context, jobID string) (models.ModeratedJobSummary, error)
	RestoreJob(ctx context.Context, adminID, jobID, reason string, n models.NewNotification) error
	ListHiddenJobs(ctx context.Context) ([]models.HiddenJob, error)
	ListModerationHistory(ctx context.Context, jobID string) ([]models.ModerationAction, error)
}

type ModerationService struct {
	store moderationStore
}

func NewModerationService(store moderationStore) *ModerationService {
	return &ModerationService{store: store}
}

// moderationValidateReport checks a candidate's report (pure, unit-tested).
func moderationValidateReport(req models.SubmitJobReportRequest) (reason, details string, err error) {
	reason = strings.TrimSpace(req.Reason)
	details = strings.TrimSpace(req.Details)

	if n := TrimmedLength(reason); n < reportReasonMin || n > reportReasonMax {
		return "", "", apperrors.Validation("the reason must be between 3 and 200 characters")
	}

	if TrimmedLength(details) > reportDetailsMax {
		return "", "", apperrors.Validation("the details must be at most 2000 characters")
	}

	return reason, details, nil
}

// moderationValidateNote checks an admin's note/reason (pure, unit-tested).
func moderationValidateNote(value string, required bool) (string, error) {
	value = strings.TrimSpace(value)
	n := TrimmedLength(value)

	if required && n < moderationHideMin {
		return "", apperrors.Validation("a reason of at least 3 characters is required")
	}

	if n > moderationNoteMax {
		return "", apperrors.Validation("the reason must be at most 1000 characters")
	}

	return value, nil
}

func moderationMapError(err error) error {
	switch {
	case errors.Is(err, repositories.ErrModerationJobNotReportable):
		return apperrors.NotFound("this vacancy is not available for reporting")
	case errors.Is(err, repositories.ErrModerationDuplicateReport):
		return apperrors.Conflict("you already have an active report for this vacancy")
	case errors.Is(err, repositories.ErrModerationNoCandidateRecord):
		return apperrors.Forbidden("complete your candidate profile before reporting a vacancy")
	case errors.Is(err, repositories.ErrModerationReportNotFound):
		return apperrors.NotFound("report not found")
	case errors.Is(err, repositories.ErrModerationReportNotPending):
		return apperrors.Conflict("this report has already been resolved")
	case errors.Is(err, repositories.ErrModerationJobNotFound):
		return apperrors.NotFound("vacancy not found")
	case errors.Is(err, repositories.ErrModerationJobNotHidden):
		return apperrors.Conflict("this vacancy is not hidden")
	}

	return err
}

// ---------------------------------------------------------------------------
// candidate
// ---------------------------------------------------------------------------

// SubmitReport files a suspicious-job report. A candidate may have only one
// active (pending) report per vacancy.
func (s *ModerationService) SubmitReport(
	ctx context.Context,
	candidateID, jobID string,
	req models.SubmitJobReportRequest,
) error {

	if !IsUUID(jobID) {
		return apperrors.Validation("invalid vacancy ID")
	}

	reason, details, err := moderationValidateReport(req)
	if err != nil {
		return err
	}

	pending, err := s.store.HasPendingReport(ctx, jobID, candidateID)
	if err != nil {
		return err
	}

	if pending {
		return apperrors.Conflict("you already have an active report for this vacancy")
	}

	// The database unique index is the final guard against a double click.
	_, err = s.store.CreateReport(ctx, jobID, candidateID, reason, details)

	return moderationMapError(err)
}

func (s *ModerationService) MyReports(ctx context.Context, candidateID string) ([]models.CandidateJobReport, error) {
	return s.store.ListCandidateReports(ctx, candidateID)
}

// ---------------------------------------------------------------------------
// administrator
// ---------------------------------------------------------------------------

func (s *ModerationService) ListReports(ctx context.Context, status string, page, pageSize int) (models.AdminJobReportPage, error) {
	status = strings.TrimSpace(status)

	if status == "" {
		status = models.ReportStatusPending
	}

	switch status {
	case models.ReportStatusPending, models.ReportStatusDismissed, models.ReportStatusJobHidden, "all":
	default:
		return models.AdminJobReportPage{}, apperrors.Validation("status must be pending, dismissed, job_hidden or all")
	}

	if page < 1 || pageSize < 1 || pageSize > moderationPageSize {
		return models.AdminJobReportPage{}, apperrors.Validation("invalid paging values")
	}

	items, err := s.store.ListReports(ctx, status, pageSize+1, (page-1)*pageSize)
	if err != nil {
		return models.AdminJobReportPage{}, err
	}

	result := models.AdminJobReportPage{Page: page, PageSize: pageSize}

	if result.HasMore = len(items) > pageSize; result.HasMore {
		items = items[:pageSize]
	}

	result.Data = items

	return result, nil
}

func (s *ModerationService) pendingReport(ctx context.Context, reportID string) (models.AdminJobReport, error) {
	if !IsUUID(reportID) {
		return models.AdminJobReport{}, apperrors.Validation("invalid report ID")
	}

	report, err := s.store.GetReport(ctx, reportID)
	if err != nil {
		return report, moderationMapError(err)
	}

	if report.Status != models.ReportStatusPending {
		return report, apperrors.Conflict("this report has already been resolved")
	}

	return report, nil
}

// Dismiss closes a report without touching the vacancy.
func (s *ModerationService) Dismiss(ctx context.Context, adminID, reportID string, req models.DismissReportRequest) error {
	note, err := moderationValidateNote(req.Note, false)
	if err != nil {
		return err
	}

	if _, err := s.pendingReport(ctx, reportID); err != nil {
		return err
	}

	return moderationMapError(s.store.DismissReport(ctx, adminID, reportID, note))
}

// HideJob hides the reported vacancy (a reason is required and retained).
func (s *ModerationService) HideJob(ctx context.Context, adminID, reportID string, req models.HideJobRequest) error {
	reason, err := moderationValidateNote(req.Reason, true)
	if err != nil {
		return err
	}

	report, err := s.pendingReport(ctx, reportID)
	if err != nil {
		return err
	}

	notification := models.NewNotification{
		Type:      models.NotificationJobModeration,
		Title:     "Vacancy hidden by moderators",
		Body:      "Your vacancy \"" + report.JobTitle + "\" was hidden after a review. Reason: " + reason,
		TargetURL: SafeTargetURL("/recruiter/jobs"),
	}

	return moderationMapError(s.store.HideJobForReport(ctx, adminID, reportID, reason, notification))
}

// RestoreJob makes a hidden vacancy visible again; the decision is retained.
func (s *ModerationService) RestoreJob(ctx context.Context, adminID, jobID string, req models.RestoreJobRequest) error {
	if !IsUUID(jobID) {
		return apperrors.Validation("invalid vacancy ID")
	}

	reason, err := moderationValidateNote(req.Reason, false)
	if err != nil {
		return err
	}

	job, err := s.store.GetJobSummary(ctx, jobID)
	if err != nil {
		return moderationMapError(err)
	}

	if job.ModerationStatus != "hidden" {
		return apperrors.Conflict("this vacancy is not hidden")
	}

	body := "Your vacancy \"" + job.Title + "\" is visible again after a moderation review."

	if reason != "" {
		body += " Note: " + reason
	}

	notification := models.NewNotification{
		Type:      models.NotificationJobModeration,
		Title:     "Vacancy restored",
		Body:      body,
		TargetURL: SafeTargetURL("/recruiter/jobs"),
	}

	return moderationMapError(s.store.RestoreJob(ctx, adminID, jobID, reason, notification))
}

func (s *ModerationService) HiddenJobs(ctx context.Context) ([]models.HiddenJob, error) {
	return s.store.ListHiddenJobs(ctx)
}

// History returns every retained moderation decision about a vacancy.
func (s *ModerationService) History(ctx context.Context, jobID string) ([]models.ModerationAction, error) {
	if !IsUUID(jobID) {
		return nil, apperrors.Validation("invalid vacancy ID")
	}

	if _, err := s.store.GetJobSummary(ctx, jobID); err != nil {
		return nil, moderationMapError(err)
	}

	return s.store.ListModerationHistory(ctx, jobID)
}
