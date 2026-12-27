// MVC layer: SERVICE (business rules) for recruiter applicant management,
// the four-stage status workflow (single and bulk) and recruitment analytics.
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
	applicantMaxBulk        = 100
	applicantMaxPageSize    = 50
	applicantResumeLinkSecs = 300
)

type recruiterApplicationStore interface {
	List(ctx context.Context, companyID string, f models.RecruiterApplicationFilters, limit, offset int) ([]models.RecruiterApplicationListItem, error)
	StatusCounts(ctx context.Context, companyID, jobID string) (map[string]int, error)
	Get(ctx context.Context, companyID, applicationID string) (*models.RecruiterApplicationDetail, error)
	ResumeLocation(ctx context.Context, companyID, applicationID string) (string, string, error)
	ChangeStatuses(ctx context.Context, companyID, actorID string, ids []string, target, note string, notify repositories.StatusNotificationBuilder) ([]string, []models.SkippedApplication, error)
}

type applicantSigner interface {
	CreateSignedURL(ctx context.Context, accessToken, bucket, objectPath string, expiresIn int) (string, error)
}

type RecruiterApplicationService struct {
	store  recruiterApplicationStore
	scope  *RecruiterScope
	signer applicantSigner
}

func NewRecruiterApplicationService(
	store recruiterApplicationStore,
	scope *RecruiterScope,
	signer applicantSigner,
) *RecruiterApplicationService {
	return &RecruiterApplicationService{store: store, scope: scope, signer: signer}
}

// applicantStageLabels are the words used in candidate notifications.
var applicantStageLabels = map[string]string{
	models.StageSubmitted:   "Submitted",
	models.StageUnderReview: "Under Review",
	models.StageShortlisted: "Shortlisted",
	models.StageRejected:    "Rejected",
}

// applicantParseFilters validates raw list parameters (pure, unit-tested).
func applicantParseFilters(q models.RecruiterApplicationQuery) (models.RecruiterApplicationFilters, error) {
	var f models.RecruiterApplicationFilters

	if q.JobID != "" {
		if !IsUUID(q.JobID) {
			return f, apperrors.Validation("invalid vacancy filter")
		}

		f.JobID = strings.ToLower(q.JobID)
	}

	if q.Status != "" && !models.IsRecruiterStage(q.Status) {
		return f, apperrors.Validation("status must be submitted, under_review, shortlisted or rejected")
	}

	f.Status = q.Status

	switch q.Sort {
	case "", "newest":
	case "oldest":
		f.OldestFirst = true
	default:
		return f, apperrors.Validation("sort must be newest or oldest")
	}

	f.Keyword = strings.TrimSpace(q.Keyword)

	if TrimmedLength(f.Keyword) > 100 {
		return f, apperrors.Validation("search text is too long")
	}

	from, err := vacancyParseDate(q.SubmittedFrom)
	if err != nil {
		return f, err
	}

	to, err := vacancyParseDate(q.SubmittedTo)
	if err != nil {
		return f, err
	}

	if to != nil {
		next := to.AddDate(0, 0, 1)
		to = &next
	}

	if from != nil && to != nil && !to.After(*from) {
		return f, apperrors.Validation("the submission date range is invalid")
	}

	f.SubmittedFrom, f.SubmittedToExcl = from, to

	return f, nil
}

// List returns applications of the recruiter's company.
func (s *RecruiterApplicationService) List(
	ctx context.Context,
	userID string,
	q models.RecruiterApplicationQuery,
) (models.RecruiterApplicationPage, error) {

	if q.Page < 1 {
		q.Page = 1
	}

	if q.PageSize < 1 || q.PageSize > applicantMaxPageSize {
		return models.RecruiterApplicationPage{}, apperrors.Validation("page size must be between 1 and 50")
	}

	filters, err := applicantParseFilters(q)
	if err != nil {
		return models.RecruiterApplicationPage{}, err
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return models.RecruiterApplicationPage{}, err
	}

	items, err := s.store.List(ctx, company.CompanyID, filters, q.PageSize+1, (q.Page-1)*q.PageSize)
	if err != nil {
		return models.RecruiterApplicationPage{}, err
	}

	page := models.RecruiterApplicationPage{Page: q.Page, PageSize: q.PageSize}

	if page.HasMore = len(items) > q.PageSize; page.HasMore {
		items = items[:q.PageSize]
	}

	page.Data = items

	if page.StatusCounts, err = s.store.StatusCounts(ctx, company.CompanyID, filters.JobID); err != nil {
		return page, err
	}

	return page, nil
}

// Get returns the full applicant view.
func (s *RecruiterApplicationService) Get(ctx context.Context, userID, applicationID string) (*models.RecruiterApplicationDetail, error) {
	if !IsUUID(applicationID) {
		return nil, apperrors.Validation("invalid application ID")
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return nil, err
	}

	detail, err := s.store.Get(ctx, company.CompanyID, applicationID)
	if err != nil {
		return nil, err
	}

	if detail == nil {
		return nil, apperrors.NotFound("application not found")
	}

	return detail, nil
}

// ResumeURL returns a short-lived link to the résumé submitted with the
// application. Ownership is checked first; Supabase Storage then re-checks it
// with the recruiter's own token (storage policy in migration 000005).
func (s *RecruiterApplicationService) ResumeURL(ctx context.Context, userID, accessToken, applicationID string) (string, error) {
	if !IsUUID(applicationID) {
		return "", apperrors.Validation("invalid application ID")
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return "", err
	}

	bucket, path, err := s.store.ResumeLocation(ctx, company.CompanyID, applicationID)

	if errors.Is(err, repositories.ErrApplicantNotFound) {
		return "", apperrors.NotFound("application not found")
	}

	if err != nil {
		return "", err
	}

	return s.signer.CreateSignedURL(ctx, accessToken, bucket, path, applicantResumeLinkSecs)
}

func applicantNotification(target, note string) repositories.StatusNotificationBuilder {
	return func(candidateID, jobTitle, companyName string) models.NewNotification {
		body := "Your application for " + jobTitle + " at " + companyName +
			" is now: " + applicantStageLabels[target] + "."

		if note != "" {
			body += " Note from the recruiter: " + note
		}

		return models.NewNotification{
			RecipientID: candidateID,
			Type:        models.NotificationApplicationStatus,
			Title:       "Application status updated",
			Body:        body,
			TargetURL:   SafeTargetURL("/candidate/applications"),
		}
	}
}

func applicantValidateMove(status, note string) (string, error) {
	status = strings.TrimSpace(status)
	note = strings.TrimSpace(note)

	if !models.IsRecruiterStage(status) {
		return "", apperrors.Validation("status must be submitted, under_review, shortlisted or rejected")
	}

	if TrimmedLength(note) > 1000 {
		return "", apperrors.Validation("note must be at most 1000 characters")
	}

	return note, nil
}

func applicantMapError(err error) error {
	if errors.Is(err, repositories.ErrApplicantNotFound) {
		return apperrors.NotFound("application not found")
	}

	return err
}

// ChangeStatus moves one application to another recruiter stage.
func (s *RecruiterApplicationService) ChangeStatus(
	ctx context.Context,
	userID, applicationID string,
	req models.ChangeStatusRequest,
) (*models.RecruiterApplicationDetail, error) {

	if !IsUUID(applicationID) {
		return nil, apperrors.Validation("invalid application ID")
	}

	note, err := applicantValidateMove(req.Status, req.Note)
	if err != nil {
		return nil, err
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return nil, err
	}

	target := strings.TrimSpace(req.Status)

	updated, skipped, err := s.store.ChangeStatuses(
		ctx, company.CompanyID, userID, []string{applicationID}, target, note,
		applicantNotification(target, note),
	)
	if err != nil {
		return nil, applicantMapError(err)
	}

	if len(updated) == 0 && len(skipped) > 0 {
		return nil, apperrors.Conflict(skipped[0].Reason)
	}

	return s.Get(ctx, userID, applicationID)
}

// BulkChangeStatus moves many applications at once (all-or-nothing on
// ownership; unchanged ones are reported as skipped).
func (s *RecruiterApplicationService) BulkChangeStatus(
	ctx context.Context,
	userID string,
	req models.BulkStatusRequest,
) (models.BulkStatusResult, error) {

	note, err := applicantValidateMove(req.Status, req.Note)
	if err != nil {
		return models.BulkStatusResult{}, err
	}

	ids, err := applicantNormalizeIDs(req.ApplicationIDs)
	if err != nil {
		return models.BulkStatusResult{}, err
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return models.BulkStatusResult{}, err
	}

	target := strings.TrimSpace(req.Status)

	updated, skipped, err := s.store.ChangeStatuses(
		ctx, company.CompanyID, userID, ids, target, note, applicantNotification(target, note),
	)
	if err != nil {
		return models.BulkStatusResult{}, applicantMapError(err)
	}

	return models.BulkStatusResult{Updated: len(updated), Skipped: skipped}, nil
}

// applicantNormalizeIDs validates the bulk id list (pure, unit-tested).
func applicantNormalizeIDs(in []string) ([]string, error) {
	if len(in) == 0 {
		return nil, apperrors.Validation("select at least one application")
	}

	if len(in) > applicantMaxBulk {
		return nil, apperrors.Validation("you can move at most 100 applications at once")
	}

	seen := map[string]bool{}
	out := make([]string, 0, len(in))

	for _, id := range in {
		id = strings.ToLower(strings.TrimSpace(id))

		if !IsUUID(id) {
			return nil, apperrors.Validation("invalid application ID in the selection")
		}

		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}

	return out, nil
}

// ---------------------------------------------------------------------------
// analytics
// ---------------------------------------------------------------------------

type analyticsStore interface {
	PerJob(ctx context.Context, companyID, jobID string) ([]models.JobStageCounts, error)
	VacanciesByStatus(ctx context.Context, companyID, jobID string) (map[string]int, error)
	DailyApplications(ctx context.Context, companyID, jobID string) ([]models.DailyApplicationCount, error)
}

// AnalyticsService computes the recruitment analytics dashboard.
type AnalyticsService struct {
	store analyticsStore
	scope *RecruiterScope
}

func NewAnalyticsService(store analyticsStore, scope *RecruiterScope) *AnalyticsService {
	return &AnalyticsService{store: store, scope: scope}
}

// analyticsSummarize derives totals and the shortlist rate from per-vacancy
// rows (pure, unit-tested).
func analyticsSummarize(perJob []models.JobStageCounts) (total int, stages models.StageTotals, rate *float64) {
	for _, j := range perJob {
		total += j.Total
		stages.Submitted += j.Submitted
		stages.UnderReview += j.UnderReview
		stages.Shortlisted += j.Shortlisted
		stages.Rejected += j.Rejected
		stages.Other += j.Other
	}

	if total > 0 {
		value := float64(stages.Shortlisted) / float64(total)
		rate = &value
	}

	return total, stages, rate
}

// Get returns the analytics for the recruiter's company, optionally for one vacancy.
func (s *AnalyticsService) Get(ctx context.Context, userID, jobID string) (models.RecruitmentAnalytics, error) {
	var result models.RecruitmentAnalytics

	if jobID != "" && !IsUUID(jobID) {
		return result, apperrors.Validation("invalid vacancy filter")
	}

	jobID = strings.ToLower(jobID)

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return result, err
	}

	perJob, err := s.store.PerJob(ctx, company.CompanyID, jobID)
	if err != nil {
		return result, err
	}

	if jobID != "" && len(perJob) == 0 {
		return result, apperrors.NotFound("vacancy not found")
	}

	if result.VacanciesByStatus, err = s.store.VacanciesByStatus(ctx, company.CompanyID, jobID); err != nil {
		return result, err
	}

	if result.Daily, err = s.store.DailyApplications(ctx, company.CompanyID, jobID); err != nil {
		return result, err
	}

	result.JobID = jobID
	result.PerJob = perJob
	result.TotalVacancies = len(perJob)
	result.TotalApplications, result.ByStage, result.ShortlistRate = analyticsSummarize(perJob)

	return result, nil
}
