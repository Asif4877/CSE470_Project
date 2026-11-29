package services

import (
	"context"
	"errors"
	"testing"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

type fakeJobRepository struct {
	receivedLimit  int32
	receivedOffset int64
	jobs           []models.JobListItem
	err            error
}

func (f *fakeJobRepository) ListPublished(
	ctx context.Context,
	limit int32,
	offset int64,
) ([]models.JobListItem, error) {

	f.receivedLimit = limit
	f.receivedOffset = offset

	return f.jobs, f.err
}

func TestListPublishedPagination(t *testing.T) {

	fakeRepo := &fakeJobRepository{
		jobs: make([]models.JobListItem, 21),
	}

	service := NewJobService(fakeRepo)

	result, err := service.ListPublished(
		context.Background(),
		2,
		20,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if fakeRepo.receivedLimit != 21 {
		t.Errorf(
			"expected limit 21, got %d",
			fakeRepo.receivedLimit,
		)
	}

	if fakeRepo.receivedOffset != 20 {
		t.Errorf(
			"expected offset 20, got %d",
			fakeRepo.receivedOffset,
		)
	}

	if len(result.Data) != 20 {
		t.Errorf(
			"expected 20 returned jobs, got %d",
			len(result.Data),
		)
	}

	if !result.Pagination.HasMore {
		t.Error("expected has_more to be true")
	}

}

func TestListPublishedInvalidPagination(t *testing.T) {

	fakeRepo := &fakeJobRepository{}

	service := NewJobService(fakeRepo)

	_, err := service.ListPublished(
		context.Background(),
		0,
		20,
	)

	if !errors.Is(err, ErrInvalidPagination) {
		t.Errorf(
			"expected ErrInvalidPagination, got %v",
			err,
		)
	}

}

func TestListPublishedMaximumPageSize(t *testing.T) {

	fakeRepo := &fakeJobRepository{}

	service := NewJobService(fakeRepo)

	_, err := service.ListPublished(
		context.Background(),
		1,
		100,
	)

	if !errors.Is(err, ErrInvalidPagination) {
		t.Errorf(
			"expected ErrInvalidPagination, got %v",
			err,
		)
	}

}
