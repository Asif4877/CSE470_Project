package services

import (
	"context"
	"errors"

	"strings"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 50
	MaxPageNumber   = 1000000
)

var (
	ErrInvalidPagination = errors.New("invalid pagination parameters")

	ErrInvalidJobSearchFilter = errors.New("invalid job search filters")
	ErrInvalidJobID           = errors.New("invalid job ID")
	ErrSearchUnavailable      = errors.New("job search repository is unavailable")

	// Expose repository errors to the controller through the service layer.
	ErrJobUnavailable   = repositories.ErrJobUnavailable
	ErrSavedJobNotFound = repositories.ErrSavedJobNotFound
)

// Keep the original repository interface.
// This preserves compatibility with existing service tests.
type jobRepository interface {
	ListPublished(
		ctx context.Context,
		limit int32,
		offset int64,
	) ([]models.JobListItem, error)
}

// Additional operations implemented by the real JobRepository.
type jobSearchRepository interface {
	SearchPublished(
		ctx context.Context,
		filters models.JobSearchFilters,
		limit int32,
		offset int64,
	) ([]models.JobListItem, error)

	ListSavedJobs(
		ctx context.Context,
		candidateID string,
	) ([]models.SavedJobListItem, error)

	SaveJob(
		ctx context.Context,
		candidateID string,
		jobID string,
	) (bool, error)

	UnsaveJob(
		ctx context.Context,
		candidateID string,
		jobID string,
	) error
}

type JobService struct {
	repository jobRepository
}

func NewJobService(repository jobRepository) *JobService {
	return &JobService{
		repository: repository,
	}
}

type Pagination struct {
	Page     int  `json:"page"`
	PageSize int  `json:"page_size"`
	HasMore  bool `json:"has_more"`
}

type JobListResult struct {
	Data       []models.JobListItem `json:"data"`
	Pagination Pagination           `json:"pagination"`
}

func (s *JobService) getSearchRepository() (jobSearchRepository, error) {
	repo, ok := s.repository.(jobSearchRepository)

	if !ok {
		return nil, ErrSearchUnavailable
	}

	return repo, nil
}

func validatePagination(page, pageSize int) error {
	if page < 1 || page > MaxPageNumber {
		return ErrInvalidPagination
	}

	if pageSize < 1 || pageSize > MaxPageSize {
		return ErrInvalidPagination
	}

	return nil
}

// ListPublished preserves the original pagination-only service method.
func (s *JobService) ListPublished(
	ctx context.Context,
	page int,
	pageSize int,
) (JobListResult, error) {

	if err := validatePagination(page, pageSize); err != nil {
		return JobListResult{}, err
	}

	offset := int64(page-1) * int64(pageSize)
	limit := int32(pageSize + 1)

	jobs, err := s.repository.ListPublished(
		ctx,
		limit,
		offset,
	)

	if err != nil {
		return JobListResult{}, err
	}

	hasMore := len(jobs) > pageSize

	if hasMore {
		jobs = jobs[:pageSize]
	}

	if jobs == nil {
		jobs = make([]models.JobListItem, 0)
	}

	return JobListResult{
		Data: jobs,
		Pagination: Pagination{
			Page:     page,
			PageSize: pageSize,
			HasMore:  hasMore,
		},
	}, nil
}

// SearchPublished adds filters without removing the original
// ListPublished method.
func (s *JobService) SearchPublished(
	ctx context.Context,
	filters models.JobSearchFilters,
	page int,
	pageSize int,
) (JobListResult, error) {

	if err := validatePagination(page, pageSize); err != nil {
		return JobListResult{}, err
	}

	// Normalize user-supplied strings.
	filters.Keyword = strings.TrimSpace(filters.Keyword)
	filters.Location = strings.TrimSpace(filters.Location)
	filters.EmploymentType = strings.ToLower(
		strings.TrimSpace(filters.EmploymentType),
	)
	filters.SkillID = strings.TrimSpace(filters.SkillID)

	if len(filters.Keyword) > 100 ||
		len(filters.Location) > 120 {
		return JobListResult{}, ErrInvalidJobSearchFilter
	}

	// Validate employment type against the database enum.
	switch filters.EmploymentType {
	case "", "internship", "full_time", "part_time", "contract", "temporary":
		// Valid employment type.
	default:
		return JobListResult{}, ErrInvalidJobSearchFilter
	}

	if filters.SkillID != "" && !validateUUID(filters.SkillID) {
		return JobListResult{}, ErrInvalidJobSearchFilter
	}

	// DeadlineFrom is inclusive.
	// DeadlineToExclusive is the beginning of the day
	// immediately following the selected final date.
	if filters.DeadlineFrom != nil &&
		filters.DeadlineToExclusive != nil {

		if !filters.DeadlineFrom.Before(*filters.DeadlineToExclusive) {
			return JobListResult{}, ErrInvalidJobSearchFilter
		}
	}

	repo, err := s.getSearchRepository()

	if err != nil {
		return JobListResult{}, err
	}

	offset := int64(page-1) * int64(pageSize)
	limit := int32(pageSize + 1)

	jobs, err := repo.SearchPublished(
		ctx,
		filters,
		limit,
		offset,
	)

	if err != nil {
		return JobListResult{}, err
	}

	hasMore := len(jobs) > pageSize

	if hasMore {
		jobs = jobs[:pageSize]
	}

	if jobs == nil {
		jobs = make([]models.JobListItem, 0)
	}

	return JobListResult{
		Data: jobs,
		Pagination: Pagination{
			Page:     page,
			PageSize: pageSize,
			HasMore:  hasMore,
		},
	}, nil
}

// ListSavedJobs returns all bookmarks belonging to this candidate.
func (s *JobService) ListSavedJobs(
	ctx context.Context,
	candidateID string,
) ([]models.SavedJobListItem, error) {

	if !validateUUID(candidateID) {
		return nil, ErrInvalidJobID
	}

	repo, err := s.getSearchRepository()

	if err != nil {
		return nil, err
	}

	return repo.ListSavedJobs(ctx, candidateID)
}

// SaveJob creates a bookmark for an open job.
func (s *JobService) SaveJob(
	ctx context.Context,
	candidateID string,
	jobID string,
) (bool, error) {

	if !validateUUID(candidateID) || !validateUUID(jobID) {
		return false, ErrInvalidJobID
	}

	repo, err := s.getSearchRepository()

	if err != nil {
		return false, err
	}

	return repo.SaveJob(ctx, candidateID, jobID)
}

// UnsaveJob removes the candidate's bookmark.
func (s *JobService) UnsaveJob(
	ctx context.Context,
	candidateID string,
	jobID string,
) error {

	if !validateUUID(candidateID) || !validateUUID(jobID) {
		return ErrInvalidJobID
	}

	repo, err := s.getSearchRepository()

	if err != nil {
		return err
	}

	return repo.UnsaveJob(ctx, candidateID, jobID)
}
