package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

// InsertNotification stores a notification. Pass a pgx.Tx to make it part of
// the caller's transaction (so a status change and its notification either both
// succeed or both fail), or the pool to insert on its own.
func InsertNotification(ctx context.Context, db DBTX, n models.NewNotification) error {
	payload := n.Payload
	if payload == nil {
		payload = map[string]any{}
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode notification payload: %w", err)
	}

	_, err = db.Exec(ctx, `
		INSERT INTO public.notifications
			(recipient_id, type, title, body, target_url, payload)
		VALUES
			($1::uuid, $2::public.notification_type, $3, NULLIF($4, ''), NULLIF($5, ''), $6::jsonb)
	`, n.RecipientID, n.Type, n.Title, n.Body, n.TargetURL, string(payloadJSON))
	if err != nil {
		return fmt.Errorf("insert notification: %w", err)
	}

	return nil
}

// NotificationRepository reads and updates a user's own notifications.
type NotificationRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationRepository(pool *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{pool: pool}
}

// List returns the user's notifications, newest first.
func (r *NotificationRepository) List(
	ctx context.Context,
	userID string,
	unreadOnly bool,
	limit int,
	offset int,
) ([]models.Notification, error) {

	rows, err := r.pool.Query(ctx, `
		SELECT
			id::text,
			type::text,
			title,
			COALESCE(body, ''),
			COALESCE(target_url, ''),
			payload::text,
			read_at,
			created_at
		FROM public.notifications
		WHERE recipient_id = $1::uuid
		  AND ($2 = FALSE OR read_at IS NULL)
		ORDER BY created_at DESC, id
		LIMIT $3 OFFSET $4
	`, userID, unreadOnly, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	items := make([]models.Notification, 0)

	for rows.Next() {
		var item models.Notification
		var payloadText string

		if err := rows.Scan(
			&item.ID, &item.Type, &item.Title, &item.Body, &item.TargetURL,
			&payloadText, &item.ReadAt, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}

		item.IsRead = item.ReadAt != nil
		item.Payload = map[string]any{}
		_ = json.Unmarshal([]byte(payloadText), &item.Payload)

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read notifications: %w", err)
	}

	return items, nil
}

// UnreadCount returns how many unread notifications the user has.
func (r *NotificationRepository) UnreadCount(ctx context.Context, userID string) (int, error) {
	var count int

	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM public.notifications
		WHERE recipient_id = $1::uuid AND read_at IS NULL
	`, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}

	return count, nil
}

// MarkRead marks one of the user's notifications as read.
// It returns false when the notification does not exist or is not the user's.
func (r *NotificationRepository) MarkRead(ctx context.Context, userID, notificationID string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE public.notifications
		SET read_at = COALESCE(read_at, now())
		WHERE id = $1::uuid AND recipient_id = $2::uuid
	`, notificationID, userID)
	if err != nil {
		return false, fmt.Errorf("mark notification read: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

// MarkAllRead marks all of the user's unread notifications as read.
func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID string) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE public.notifications
		SET read_at = now()
		WHERE recipient_id = $1::uuid AND read_at IS NULL
	`, userID)
	if err != nil {
		return 0, fmt.Errorf("mark all notifications read: %w", err)
	}

	return tag.RowsAffected(), nil
}
