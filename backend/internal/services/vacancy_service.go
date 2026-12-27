// MVC layer: SERVICE (business rules) for vacancy management: validation,
// lifecycle (Draft -> Published -> Closed -> Archived), screening questions and
// the recruiter dashboard.
package services

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

type vacancyStore interface {
	List(ctx context.Context, companyID string, f models.VacancyListFilters, limit, offset int) ([]models.VacancyListItem, error)
	StatusCounts(ctx context.Context, companyID string) (models.VacancyStatusCounts, error)
	Get(ctx context.Context, companyID, jobID string) (*models.VacancyDetail, error)
	ListScreeningQuestions(ctx context.Context, jobID string) ([]models.VacancyScreeningQuestion, error)
	CountExisting(ctx context.Context, table string, ids []string) (int, error)
	Create(ctx context.Context, companyID, userID string, in models.VacancyInput) (string, error)
	Update(ctx context.Context, companyID, jobID string, in models.VacancyInput) error
	ChangeStatus(ctx context.Context, companyID, jobID, actorID, from, to string) error
	CloseExpired(ctx context.Context) (int64, error)
	ReplaceScreeningQuestions(ctx context.Context, companyID, jobID string, qs []models.VacancyScreeningQuestionInput) error
}

// vacancyTransitions is the only allowed lifecycle: Draft -> Published ->
// Closed -> Archived. Closed vacancies cannot be reopened.
var vacancyTransitions = map[string]string{
	models.VacancyStatusDraft:     models.VacancyStatusPublished,
	models.VacancyStatusPublished: models.VacancyStatusClosed,
	models.VacancyStatusClosed:    models.VacancyStatusArchived,
}

var (
	vacancyEmploymentTypes = map[string]bool{
		"internship": true, "full_time": true, "part_time": true, "contract": true, "temporary": true,
	}
	vacancyWorkplaceTypes = map[string]bool{"onsite": true, "hybrid": true, "remote": true}
	vacancyQuestionTypes  = map[string]bool{
		"short_text": true, "long_text": true, "yes_no": true,
		"single_choice": true, "multiple_choice": true, "number": true,
	}
	vacancyStatusFilters = map[string]bool{"": true, "all": true, "draft": true, "published": true, "closed": true, "archived": true}
)

const (
	vacancyMaxQuestions = 15
	vacancyMaxSkills    = 30
)

// VacancyService enforces recruiter vacancy rules for the recruiter's own company.
type VacancyService struct {
	store vacancyStore
	scope *RecruiterScope
	now   func() time.Time
}

func NewVacancyService(store vacancyStore, scope *RecruiterScope) *VacancyService {
	return &VacancyService{store: store, scope: scope, now: time.Now}
}

// ---------------------------------------------------------------------------
// validation (pure functions, unit-tested)
// ---------------------------------------------------------------------------

func vacancyNormalizeInput(in models.VacancyInput, now time.Time) (models.VacancyInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.Requirements = strings.TrimSpace(in.Requirements)
	in.City = strings.TrimSpace(in.City)
	in.Country = strings.TrimSpace(in.Country)
	in.DepartmentID = strings.TrimSpace(in.DepartmentID)
	in.SalaryCurrency = strings.ToUpper(strings.TrimSpace(in.SalaryCurrency))
	in.EmploymentType = strings.TrimSpace(in.EmploymentType)
	in.WorkplaceType = strings.TrimSpace(in.WorkplaceType)

	if in.WorkplaceType == "" {
		in.WorkplaceType = "onsite"
	}

	if n := TrimmedLength(in.Title); n < 3 || n > 150 {
		return in, apperrors.Validation("title must be 3 to 150 characters")
	}

	if n := TrimmedLength(in.Description); n < 20 || n > 10000 {
		return in, apperrors.Validation("description must be 20 to 10000 characters")
	}

	if TrimmedLength(in.Requirements) > 10000 {
		return in, apperrors.Validation("requirements must be at most 10000 characters")
	}

	if !vacancyEmploymentTypes[in.EmploymentType] {
		return in, apperrors.Validation("choose a valid employment type")
	}

	if !vacancyWorkplaceTypes[in.WorkplaceType] {
		return in, apperrors.Validation("choose a valid workplace type")
	}

	if TrimmedLength(in.City) > 100 || TrimmedLength(in.Country) > 100 {
		return in, apperrors.Validation("city and country must be at most 100 characters")
	}

	if in.DepartmentID != "" && !IsUUID(in.DepartmentID) {
		return in, apperrors.Validation("invalid department")
	}

	hasSalary := in.SalaryMin != nil || in.SalaryMax != nil

	if hasSalary {
		if (in.SalaryMin != nil && *in.SalaryMin < 0) || (in.SalaryMax != nil && *in.SalaryMax < 0) {
			return in, apperrors.Validation("salary cannot be negative")
		}

		if in.SalaryMin != nil && in.SalaryMax != nil && *in.SalaryMax < *in.SalaryMin {
			return in, apperrors.Validation("maximum salary cannot be lower than the minimum")
		}

		if len(in.SalaryCurrency) != 3 || strings.IndexFunc(in.SalaryCurrency, func(r rune) bool {
			return r < 'A' || r > 'Z'
		}) >= 0 {
			return in, apperrors.Validation("enter a 3-letter currency code such as USD or BDT when a salary is given")
		}
	} else {
		in.SalaryCurrency = ""
	}

	if in.ApplicationDeadline.IsZero() {
		return in, apperrors.Validation("application deadline is required")
	}

	if !in.ApplicationDeadline.After(now) {
		return in, apperrors.Validation("application deadline must be in the future")
	}

	from, to := in.EligibleGraduationYearFrom, in.EligibleGraduationYearTo

	for _, year := range []*int{from, to} {
		if year != nil && (*year < 1900 || *year > 2200) {
			return in, apperrors.Validation("graduation years must be between 1900 and 2200")
		}
	}

	if from != nil && to != nil && *to < *from {
		return in, apperrors.Validation("the last eligible graduation year cannot be before the first")
	}

	if len(in.Skills) > vacancyMaxSkills {
		return in, apperrors.Validation("a vacancy can have at most 30 skills")
	}

	seen := map[string]bool{}

	for _, s := range in.Skills {
		if !IsUUID(s.SkillID) || seen[strings.ToLower(s.SkillID)] {
			return in, apperrors.Validation("invalid or duplicate skill")
		}

		seen[strings.ToLower(s.SkillID)] = true
	}

	return in, nil
}

func vacancyNormalizeQuestions(
	in []models.VacancyScreeningQuestionInput,
) ([]models.VacancyScreeningQuestionInput, error) {

	if len(in) > vacancyMaxQuestions {
		return nil, apperrors.Validation("a vacancy can have at most 15 screening questions")
	}

	out := make([]models.VacancyScreeningQuestionInput, 0, len(in))

	for i, q := range in {
		q.QuestionText = strings.TrimSpace(q.QuestionText)
		q.QuestionType = strings.TrimSpace(q.QuestionType)

		if n := TrimmedLength(q.QuestionText); n < 3 || n > 500 {
			return nil, apperrors.Validation("each question must be 3 to 500 characters")
		}

		if !vacancyQuestionTypes[q.QuestionType] {
			return nil, apperrors.Validation("invalid question type")
		}

		choice := q.QuestionType == "single_choice" || q.QuestionType == "multiple_choice"
		options := make([]string, 0, len(q.Options))
		seen := map[string]bool{}

		for _, option := range q.Options {
			option = strings.TrimSpace(option)

			if option == "" {
				continue
			}

			if TrimmedLength(option) > 200 {
				return nil, apperrors.Validation("answer options must be at most 200 characters")
			}

			if seen[strings.ToLower(option)] {
				return nil, apperrors.Validation("answer options must be unique")
			}

			seen[strings.ToLower(option)] = true
			options = append(options, option)
		}

		if choice && len(options) < 2 {
			return nil, apperrors.Validation("choice questions need at least two answer options")
		}

		if !choice && len(options) > 0 {
			return nil, apperrors.Validation("only choice questions can have answer options")
		}

		q.Options = options
		q.DisplayOrder = i
		out = append(out, q)
	}

	return out, nil
}

// vacancyParseDate parses a YYYY-MM-DD filter value.
func vacancyParseDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, apperrors.Validation("dates must use the format YYYY-MM-DD")
	}

	return &t, nil
}

// ---------------------------------------------------------------------------
// use cases
// ---------------------------------------------------------------------------

// List returns the recruiter dashboard. A recruiter without a company gets
// has_company=false so the page can guide them to create one.
func (s *VacancyService) List(
	ctx context.Context,
	userID string,
	status, keyword, deadlineFrom, deadlineTo string,
	page, pageSize int,
) (models.VacancyListResult, error) {

	result := models.VacancyListResult{Data: []models.VacancyListItem{}, Page: page, PageSize: pageSize}

	if !vacancyStatusFilters[status] {
		return result, apperrors.Validation("invalid status filter")
	}

	if page < 1 || pageSize < 1 || pageSize > MaxPageSize {
		return result, apperrors.Validation("invalid pagination parameters")
	}

	from, err := vacancyParseDate(deadlineFrom)
	if err != nil {
		return result, err
	}

	to, err := vacancyParseDate(deadlineTo)
	if err != nil {
		return result, err
	}

	if to != nil {
		next := to.AddDate(0, 0, 1)
		to = &next
	}

	if from != nil && to != nil && !to.After(*from) {
		return result, apperrors.Validation("the deadline range is invalid")
	}

	company, err := s.scope.Company(ctx, userID)

	if apperrors.Is(err, apperrors.KindForbidden) {
		return result, nil // no company yet
	}

	if err != nil {
		return result, err
	}

	result.HasCompany = true
	result.Company = &models.VacancyCompanySummary{
		ID: company.CompanyID, Name: company.CompanyName, VerificationStatus: company.VerificationStatus,
	}

	if status == "all" {
		status = ""
	}

	items, err := s.store.List(ctx, company.CompanyID, models.VacancyListFilters{
		Status: status, Keyword: strings.TrimSpace(keyword), DeadlineFrom: from, DeadlineToExclusive: to,
	}, pageSize+1, (page-1)*pageSize)
	if err != nil {
		return result, err
	}

	if result.HasMore = len(items) > pageSize; result.HasMore {
		items = items[:pageSize]
	}

	result.Data = items

	if result.StatusCounts, err = s.store.StatusCounts(ctx, company.CompanyID); err != nil {
		return result, err
	}

	return result, nil
}

func (s *VacancyService) load(ctx context.Context, userID, jobID string) (repositories.CompanyMembership, *models.VacancyDetail, error) {
	if !IsUUID(jobID) {
		return repositories.CompanyMembership{}, nil, apperrors.Validation("invalid vacancy ID")
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return company, nil, err
	}

	vacancy, err := s.store.Get(ctx, company.CompanyID, jobID)
	if err != nil {
		return company, nil, err
	}

	if vacancy == nil {
		return company, nil, apperrors.NotFound("vacancy not found")
	}

	return company, vacancy, nil
}

// Get returns one vacancy of the recruiter's company.
func (s *VacancyService) Get(ctx context.Context, userID, jobID string) (*models.VacancyDetail, error) {
	_, vacancy, err := s.load(ctx, userID, jobID)

	return vacancy, err
}

func (s *VacancyService) checkReferences(ctx context.Context, in models.VacancyInput) error {
	if len(in.Skills) > 0 {
		ids := make([]string, 0, len(in.Skills))

		for _, skill := range in.Skills {
			ids = append(ids, skill.SkillID)
		}

		count, err := s.store.CountExisting(ctx, "skills", ids)
		if err != nil {
			return err
		}

		if count != len(ids) {
			return apperrors.Validation("one of the selected skills does not exist")
		}
	}

	if in.DepartmentID != "" {
		count, err := s.store.CountExisting(ctx, "departments", []string{in.DepartmentID})
		if err != nil {
			return err
		}

		if count != 1 {
			return apperrors.Validation("the selected department does not exist")
		}
	}

	return nil
}

// Create stores a new vacancy as a draft.
func (s *VacancyService) Create(ctx context.Context, userID string, in models.VacancyInput) (*models.VacancyDetail, error) {
	in, err := vacancyNormalizeInput(in, s.now())
	if err != nil {
		return nil, err
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := s.checkReferences(ctx, in); err != nil {
		return nil, err
	}

	jobID, err := s.store.Create(ctx, company.CompanyID, userID, in)
	if err != nil {
		return nil, vacancyMapError(err)
	}

	return s.store.Get(ctx, company.CompanyID, jobID)
}

// Update edits a draft or published vacancy.
func (s *VacancyService) Update(ctx context.Context, userID, jobID string, in models.VacancyInput) (*models.VacancyDetail, error) {
	in, err := vacancyNormalizeInput(in, s.now())
	if err != nil {
		return nil, err
	}

	company, vacancy, err := s.load(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	if vacancy.Status != models.VacancyStatusDraft && vacancy.Status != models.VacancyStatusPublished {
		return nil, apperrors.Conflict("closed or archived vacancies cannot be edited")
	}

	if err := s.checkReferences(ctx, in); err != nil {
		return nil, err
	}

	if err := s.store.Update(ctx, company.CompanyID, jobID, in); err != nil {
		return nil, vacancyMapError(err)
	}

	return s.store.Get(ctx, company.CompanyID, jobID)
}

// ChangeStatus applies one lifecycle transition.
func (s *VacancyService) ChangeStatus(ctx context.Context, userID, jobID, target string) (*models.VacancyDetail, error) {
	target = strings.TrimSpace(target)

	company, vacancy, err := s.load(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	if err := vacancyCheckTransition(vacancy, target, company.VerificationStatus, s.now()); err != nil {
		return nil, err
	}

	if err := s.store.ChangeStatus(ctx, company.CompanyID, jobID, userID, vacancy.Status, target); err != nil {
		return nil, vacancyMapError(err)
	}

	return s.store.Get(ctx, company.CompanyID, jobID)
}

// vacancyCheckTransition holds the lifecycle rules (pure, unit-tested).
func vacancyCheckTransition(v *models.VacancyDetail, target, companyVerification string, now time.Time) error {
	if next, ok := vacancyTransitions[v.Status]; !ok || next != target {
		return apperrors.Conflict(
			"a " + v.Status + " vacancy cannot be moved to " + target +
				" (allowed order: draft, published, closed, archived)",
		)
	}

	if target == models.VacancyStatusPublished {
		if companyVerification != models.CompanyVerified {
			return apperrors.Forbidden(
				"Only verified companies can publish vacancies. Request verification on the Company page.",
			)
		}

		if v.ModerationStatus != "visible" {
			return apperrors.Conflict("this vacancy was hidden by a moderator and cannot be published")
		}

		if !v.ApplicationDeadline.After(now) {
			return apperrors.Validation("set a future application deadline before publishing")
		}
	}

	return nil
}

// vacancyMapError turns repository errors into user-facing business errors.
func vacancyMapError(err error) error {
	var rule *repositories.VacancyRuleViolation

	switch {
	case errors.Is(err, repositories.ErrVacancyNotFound):
		return apperrors.NotFound("vacancy not found")
	case errors.Is(err, repositories.ErrVacancyStatusConflict):
		return apperrors.Conflict("the vacancy changed or no longer allows this action; reload and try again")
	case errors.Is(err, repositories.ErrVacancyQuestionsLocked):
		return apperrors.Conflict("screening questions cannot be changed after candidates have applied")
	case errors.Is(err, repositories.ErrVacancyReferenceMissing):
		return apperrors.Validation("a selected skill or department does not exist")
	case errors.As(err, &rule):
		return apperrors.Conflict(rule.Message)
	}

	return err
}

// GetQuestions returns the screening questions of a vacancy.
func (s *VacancyService) GetQuestions(ctx context.Context, userID, jobID string) ([]models.VacancyScreeningQuestion, error) {
	_, vacancy, err := s.load(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	return vacancy.ScreeningQuestions, nil
}

// ReplaceQuestions saves the full list of screening questions.
func (s *VacancyService) ReplaceQuestions(
	ctx context.Context,
	userID, jobID string,
	in []models.VacancyScreeningQuestionInput,
) ([]models.VacancyScreeningQuestion, error) {

	questions, err := vacancyNormalizeQuestions(in)
	if err != nil {
		return nil, err
	}

	company, vacancy, err := s.load(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}

	if vacancy.Status == models.VacancyStatusClosed || vacancy.Status == models.VacancyStatusArchived {
		return nil, apperrors.Conflict("closed or archived vacancies cannot be edited")
	}

	if err := s.store.ReplaceScreeningQuestions(ctx, company.CompanyID, jobID, questions); err != nil {
		return nil, vacancyMapError(err)
	}

	return s.store.ListScreeningQuestions(ctx, jobID)
}

// CloseExpired closes published vacancies whose deadline has passed.
func (s *VacancyService) CloseExpired(ctx context.Context) (int64, error) {
	closed, err := s.store.CloseExpired(ctx)
	if err != nil {
		return 0, err
	}

	if closed > 0 {
		log.Printf("Auto-closed %d vacancy(ies) whose deadline passed", closed)
	}

	return closed, nil
}
