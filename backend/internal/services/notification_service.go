package services

import (
	"context"
	"strings"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

type notificationStore interface {
	List(ctx context.Context, userID string, unreadOnly bool, limit, offset int) ([]models.Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	MarkRead(ctx context.Context, userID, notificationID string) (bool, error)
	MarkAllRead(ctx context.Context, userID string) (int64, error)
}

// NotificationService implements the notification center rules: users only ever
// see and change their own notifications.
type NotificationService struct {
	store notificationStore
}

func NewNotificationService(store notificationStore) *NotificationService {
	return &NotificationService{store: store}
}

// List returns one page of the user's notifications plus the unread total.
func (s *NotificationService) List(
	ctx context.Context,
	userID string,
	unreadOnly bool,
	page int,
	pageSize int,
) (models.NotificationPage, error) {

	if page < 1 || pageSize < 1 || pageSize > MaxPageSize {
		return models.NotificationPage{}, apperrors.Validation("invalid pagination parameters")
	}

	// Ask for one extra row to learn whether another page exists.
	items, err := s.store.List(ctx, userID, unreadOnly, pageSize+1, (page-1)*pageSize)
	if err != nil {
		return models.NotificationPage{}, err
	}

	hasMore := len(items) > pageSize
	if hasMore {
		items = items[:pageSize]
	}

	unread, err := s.store.UnreadCount(ctx, userID)
	if err != nil {
		return models.NotificationPage{}, err
	}

	return models.NotificationPage{
		Data:        items,
		UnreadCount: unread,
		Page:        page,
		PageSize:    pageSize,
		HasMore:     hasMore,
	}, nil
}

func (s *NotificationService) UnreadCount(ctx context.Context, userID string) (int, error) {
	return s.store.UnreadCount(ctx, userID)
}

func (s *NotificationService) MarkRead(ctx context.Context, userID, notificationID string) error {
	if !IsUUID(notificationID) {
		return apperrors.Validation("invalid notification ID")
	}

	found, err := s.store.MarkRead(ctx, userID, notificationID)
	if err != nil {
		return err
	}

	if !found {
		return apperrors.NotFound("notification not found")
	}

	return nil
}

func (s *NotificationService) MarkAllRead(ctx context.Context, userID string) (int64, error) {
	return s.store.MarkAllRead(ctx, userID)
}

// SafeTargetURL returns url when it is an in-app path (starts with a single
// slash) and "" otherwise, so a notification can never link off-site.
func SafeTargetURL(url string) string {
	if strings.HasPrefix(url, "/") && !strings.HasPrefix(url, "//") {
		return url
	}

	return ""
}
