package models

import "time"

// Notification types (database enum notification_type).
const (
	NotificationApplicationStatus   = "application_status"
	NotificationInterviewInvitation = "interview_invitation"
	NotificationCompanyVerification = "company_verification"
	NotificationJobModeration       = "job_moderation"
	NotificationSystem              = "system"
)

// Notification is one in-app notification shown in the notification center.
type Notification struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	TargetURL string         `json:"target_url"`
	Payload   map[string]any `json:"payload"`
	IsRead    bool           `json:"is_read"`
	ReadAt    *time.Time     `json:"read_at"`
	CreatedAt time.Time      `json:"created_at"`
}

// NewNotification is the data needed to store a notification.
type NewNotification struct {
	RecipientID string
	Type        string
	Title       string
	Body        string
	TargetURL   string // an in-app path such as /candidate/applications
	Payload     map[string]any
}

// NotificationPage is one page of a user's notifications.
type NotificationPage struct {
	Data        []Notification `json:"data"`
	UnreadCount int            `json:"unread_count"`
	Page        int            `json:"page"`
	PageSize    int            `json:"page_size"`
	HasMore     bool           `json:"has_more"`
}
