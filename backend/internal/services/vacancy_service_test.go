package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

var vacancyTestNow = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

func vacancyValidInput() models.VacancyInput {
	return models.VacancyInput{
		Title:               "Backend Intern",
		Description:         "Work on the Go services of our recruitment platform.",
		EmploymentType:      "internship",
		ApplicationDeadline: vacancyTestNow.Add(48 * time.Hour),
	}
}

func TestVacancyInputValidation(t *testing.T) {
	min, max := 500.0, 100.0
	year1, year2 := 2030, 2026
	mutate := map[string]func(*models.VacancyInput){
		"short title":     func(i *models.VacancyInput) { i.Title = "ab" },
		"short desc":      func(i *models.VacancyInput) { i.Description = "too short" },
		"bad type":        func(i *models.VacancyInput) { i.EmploymentType = "volunteer" },
		"bad workplace":   func(i *models.VacancyInput) { i.WorkplaceType = "moon" },
		"no deadline":     func(i *models.VacancyInput) { i.ApplicationDeadline = time.Time{} },
		"past deadline":   func(i *models.VacancyInput) { i.ApplicationDeadline = vacancyTestNow.Add(-time.Hour) },
		"salary no cur":   func(i *models.VacancyInput) { i.SalaryMin = &max },
		"salary reversed": func(i *models.VacancyInput) { i.SalaryMin, i.SalaryMax, i.SalaryCurrency = &min, &max, "USD" },
		"bad currency":    func(i *models.VacancyInput) { i.SalaryMin, i.SalaryCurrency = &max, "DOLLARS" },
		"grad years order": func(i *models.VacancyInput) {
			i.EligibleGraduationYearFrom, i.EligibleGraduationYearTo = &year1, &year2
		},
		"bad skill id":   func(i *models.VacancyInput) { i.Skills = []models.VacancySkillInput{{SkillID: "x"}} },
		"bad department": func(i *models.VacancyInput) { i.DepartmentID = "nope" },
	}

	for name, change := range mutate {
		in := vacancyValidInput()
		change(&in)

		if _, err := vacancyNormalizeInput(in, vacancyTestNow); !apperrors.Is(err, apperrors.KindValidation) {
			t.Errorf("%s: expected validation error, got %v", name, err)
		}
	}

	out, err := vacancyNormalizeInput(vacancyValidInput(), vacancyTestNow)
	if err != nil || out.WorkplaceType != "onsite" {
		t.Fatalf("valid input rejected or default workplace missing: %v %+v", err, out)
	}

	salary := vacancyValidInput()
	salary.SalaryMin, salary.SalaryMax, salary.SalaryCurrency = &max, &min, " usd "
	if out, err := vacancyNormalizeInput(salary, vacancyTestNow); err != nil || out.SalaryCurrency != "USD" {
		t.Fatalf("salary with currency should pass and uppercase: %v %+v", err, out)
	}
}

func TestVacancyLifecycleTransitions(t *testing.T) {
	future := vacancyTestNow.Add(time.Hour)
	vac := func(status string) *models.VacancyDetail {
		return &models.VacancyDetail{Status: status, ModerationStatus: "visible", ApplicationDeadline: future}
	}

	allowed := [][2]string{{"draft", "published"}, {"published", "closed"}, {"closed", "archived"}}
	for _, p := range allowed {
		if err := vacancyCheckTransition(vac(p[0]), p[1], "verified", vacancyTestNow); err != nil {
			t.Errorf("%s -> %s should be allowed: %v", p[0], p[1], err)
		}
	}

	forbidden := [][2]string{
		{"draft", "closed"}, {"draft", "archived"}, {"published", "draft"}, {"published", "archived"},
		{"closed", "published"}, {"closed", "draft"}, {"archived", "published"}, {"archived", "draft"},
		{"draft", "draft"},
	}
	for _, p := range forbidden {
		if err := vacancyCheckTransition(vac(p[0]), p[1], "verified", vacancyTestNow); !apperrors.Is(err, apperrors.KindConflict) {
			t.Errorf("%s -> %s must conflict, got %v", p[0], p[1], err)
		}
	}
}

func TestVacancyPublishGuards(t *testing.T) {
	draft := &models.VacancyDetail{Status: "draft", ModerationStatus: "visible", ApplicationDeadline: vacancyTestNow.Add(time.Hour)}

	for _, status := range []string{"unverified", "pending", "rejected"} {
		err := vacancyCheckTransition(draft, "published", status, vacancyTestNow)
		if !apperrors.Is(err, apperrors.KindForbidden) || !strings.Contains(err.Error(), "verified companies") {
			t.Errorf("company %s must not publish: %v", status, err)
		}
	}

	hidden := *draft
	hidden.ModerationStatus = "hidden"
	if err := vacancyCheckTransition(&hidden, "published", "verified", vacancyTestNow); !apperrors.Is(err, apperrors.KindConflict) {
		t.Errorf("hidden vacancy must not publish: %v", err)
	}

	expired := *draft
	expired.ApplicationDeadline = vacancyTestNow.Add(-time.Minute)
	if err := vacancyCheckTransition(&expired, "published", "verified", vacancyTestNow); !apperrors.Is(err, apperrors.KindValidation) {
		t.Errorf("past deadline must not publish: %v", err)
	}
}

func TestVacancyQuestionValidation(t *testing.T) {
	bad := map[string][]models.VacancyScreeningQuestionInput{
		"short text":        {{QuestionText: "ab", QuestionType: "short_text"}},
		"bad type":          {{QuestionText: "Why us?", QuestionType: "essay"}},
		"choice no options": {{QuestionText: "Pick one", QuestionType: "single_choice", Options: []string{"only"}}},
		"dup options":       {{QuestionText: "Pick one", QuestionType: "single_choice", Options: []string{"A", "a"}}},
		"options on text":   {{QuestionText: "Why us?", QuestionType: "short_text", Options: []string{"x", "y"}}},
		"too many":          make([]models.VacancyScreeningQuestionInput, 16),
	}

	for name, qs := range bad {
		if _, err := vacancyNormalizeQuestions(qs); !apperrors.Is(err, apperrors.KindValidation) {
			t.Errorf("%s: expected validation error, got %v", name, err)
		}
	}

	good, err := vacancyNormalizeQuestions([]models.VacancyScreeningQuestionInput{
		{QuestionText: "When can you start?", QuestionType: "short_text", IsRequired: true, DisplayOrder: 9},
		{QuestionText: "Pick your stack", QuestionType: "multiple_choice", Options: []string{" Go ", "", "SQL"}},
	})
	if err != nil || len(good) != 2 || good[0].DisplayOrder != 0 || good[1].DisplayOrder != 1 ||
		len(good[1].Options) != 2 || good[1].Options[0] != "Go" {
		t.Fatalf("normalised questions wrong: %v %+v", err, good)
	}
}

// ---- service-level behaviour with fake stores ----

type fakeVacancyStore struct {
	vacancy     *models.VacancyDetail
	changedTo   string
	listed      bool
	replaceErr  error
	skillsCount int
}

func (f *fakeVacancyStore) List(context.Context, string, models.VacancyListFilters, int, int) ([]models.VacancyListItem, error) {
	f.listed = true
	return []models.VacancyListItem{{ID: "j1"}}, nil
}
func (f *fakeVacancyStore) StatusCounts(context.Context, string) (models.VacancyStatusCounts, error) {
	return models.VacancyStatusCounts{Draft: 1}, nil
}
func (f *fakeVacancyStore) Get(context.Context, string, string) (*models.VacancyDetail, error) {
	if f.vacancy == nil {
		return nil, nil
	}
	v := *f.vacancy
	if f.changedTo != "" {
		v.Status = f.changedTo
	}
	return &v, nil
}
func (f *fakeVacancyStore) ListScreeningQuestions(context.Context, string) ([]models.VacancyScreeningQuestion, error) {
	return nil, nil
}
func (f *fakeVacancyStore) CountExisting(_ context.Context, _ string, ids []string) (int, error) {
	return f.skillsCount, nil
}
func (f *fakeVacancyStore) Create(context.Context, string, string, models.VacancyInput) (string, error) {
	return "j1", nil
}
func (f *fakeVacancyStore) Update(context.Context, string, string, models.VacancyInput) error {
	return nil
}
func (f *fakeVacancyStore) ChangeStatus(_ context.Context, _, _, _, _, to string) error {
	f.changedTo = to
	return nil
}
func (f *fakeVacancyStore) CloseExpired(context.Context) (int64, error) { return 2, nil }
func (f *fakeVacancyStore) ReplaceScreeningQuestions(context.Context, string, string, []models.VacancyScreeningQuestionInput) error {
	return f.replaceErr
}

type fakeMembership struct {
	m   repositories.CompanyMembership
	err error
}

func (f fakeMembership) GetActiveMembership(context.Context, string) (repositories.CompanyMembership, error) {
	return f.m, f.err
}

const vacancyTestJobID = "22222222-2222-4222-8222-222222222222"

func vacancyTestService(store *fakeVacancyStore, verification string) *VacancyService {
	scope := NewRecruiterScope(fakeMembership{m: repositories.CompanyMembership{
		CompanyID: "c1", CompanyName: "Acme", VerificationStatus: verification,
	}})
	svc := NewVacancyService(store, scope)
	svc.now = func() time.Time { return vacancyTestNow }
	return svc
}

func TestVacancyServicePublishRequiresVerifiedCompany(t *testing.T) {
	draft := &models.VacancyDetail{ID: vacancyTestJobID, Status: "draft", ModerationStatus: "visible",
		ApplicationDeadline: vacancyTestNow.Add(time.Hour)}

	store := &fakeVacancyStore{vacancy: draft}
	if _, err := vacancyTestService(store, "pending").ChangeStatus(context.Background(), "u", vacancyTestJobID, "published"); !apperrors.Is(err, apperrors.KindForbidden) {
		t.Fatalf("unverified company must be forbidden: %v", err)
	}
	if store.changedTo != "" {
		t.Fatal("the store must not be touched when the rule fails")
	}

	got, err := vacancyTestService(store, "verified").ChangeStatus(context.Background(), "u", vacancyTestJobID, "published")
	if err != nil || got.Status != "published" {
		t.Fatalf("verified company should publish: %v %+v", err, got)
	}
}

func TestVacancyServiceNotFoundAndNoCompany(t *testing.T) {
	svc := vacancyTestService(&fakeVacancyStore{}, "verified")
	if _, err := svc.Get(context.Background(), "u", vacancyTestJobID); !apperrors.Is(err, apperrors.KindNotFound) {
		t.Fatalf("missing/other-company vacancy must be 404: %v", err)
	}
	if _, err := svc.Get(context.Background(), "u", "bad-id"); !apperrors.Is(err, apperrors.KindValidation) {
		t.Fatalf("bad id must be 400: %v", err)
	}

	noCompany := NewVacancyService(&fakeVacancyStore{}, NewRecruiterScope(fakeMembership{err: repositories.ErrNoActiveMembership}))
	result, err := noCompany.List(context.Background(), "u", "", "", "", "", 1, 10)
	if err != nil || result.HasCompany {
		t.Fatalf("recruiter without company should get has_company=false: %v %+v", err, result)
	}
	if _, err := noCompany.Create(context.Background(), "u", vacancyValidInputFuture()); !apperrors.Is(err, apperrors.KindForbidden) {
		t.Fatalf("creating without a company must be forbidden: %v", err)
	}
}

func vacancyValidInputFuture() models.VacancyInput {
	in := vacancyValidInput()
	in.ApplicationDeadline = time.Now().Add(72 * time.Hour)
	return in
}

func TestVacancyServiceQuestionsLockedMapsToConflict(t *testing.T) {
	store := &fakeVacancyStore{
		vacancy:    &models.VacancyDetail{ID: vacancyTestJobID, Status: "published"},
		replaceErr: repositories.ErrVacancyQuestionsLocked,
	}
	_, err := vacancyTestService(store, "verified").ReplaceQuestions(context.Background(), "u", vacancyTestJobID, nil)
	if !apperrors.Is(err, apperrors.KindConflict) {
		t.Fatalf("locked questions must map to 409: %v", err)
	}

	store.vacancy.Status = "closed"
	store.replaceErr = nil
	if _, err := vacancyTestService(store, "verified").ReplaceQuestions(context.Background(), "u", vacancyTestJobID, nil); !apperrors.Is(err, apperrors.KindConflict) {
		t.Fatalf("closed vacancy must not accept question edits: %v", err)
	}
}

func TestVacancyDashboardFilters(t *testing.T) {
	svc := vacancyTestService(&fakeVacancyStore{}, "verified")

	if _, err := svc.List(context.Background(), "u", "weird", "", "", "", 1, 10); !apperrors.Is(err, apperrors.KindValidation) {
		t.Fatalf("bad status must fail: %v", err)
	}
	if _, err := svc.List(context.Background(), "u", "", "", "31/12/2026", "", 1, 10); !apperrors.Is(err, apperrors.KindValidation) {
		t.Fatalf("bad date must fail: %v", err)
	}
	if _, err := svc.List(context.Background(), "u", "all", "", "2026-02-01", "2026-01-01", 1, 10); !apperrors.Is(err, apperrors.KindValidation) {
		t.Fatalf("reversed range must fail: %v", err)
	}

	result, err := svc.List(context.Background(), "u", "all", "intern", "2026-01-01", "2026-12-31", 1, 10)
	if err != nil || !result.HasCompany || len(result.Data) != 1 || result.StatusCounts.Draft != 1 {
		t.Fatalf("dashboard wrong: %v %+v", err, result)
	}

	closed, err := svc.CloseExpired(context.Background())
	if err != nil || closed != 2 {
		t.Fatalf("CloseExpired: %v %d", err, closed)
	}
}
