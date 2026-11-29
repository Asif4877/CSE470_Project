package services

import (
	"context"
	"errors"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 50
	MaxPageNumber   = 1000000
)

var ErrInvalidPagination = errors.New("invalid pagination parameters")

type jobRepository interface {
	ListPublished(
		ctx context.Context,
		limit int32,
		offset int64,
	) ([]models.JobListItem, error)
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

func (s *JobService) ListPublished(
	ctx context.Context,
	page int,
	pageSize int,
) (JobListResult, error) {

	// Validate pagination values.
	if page < 1 || page > MaxPageNumber {
		return JobListResult{}, ErrInvalidPagination
	}

	if pageSize < 1 || pageSize > MaxPageSize {
		return JobListResult{}, ErrInvalidPagination
	}

	// Calculate the database offset.
	offset := int64(page-1) * int64(pageSize)

	// Request one additional record to determine whether
	// another page exists.
	limit := int32(pageSize + 1)

	jobs, err := s.repository.ListPublished(
		ctx,
		limit,
		offset,
	)

	if err != nil {
		return JobListResult{}, err
	}

	// Determine whether another page exists.
	hasMore := len(jobs) > pageSize

	if hasMore {
		jobs = jobs[:pageSize]
	}

	// Ensure an empty result is represented as [] rather than null.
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
