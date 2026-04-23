package notification

import (
	"time"

	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type NotificationRequest struct {
	Title   string                     `json:"title" validate:"require"`
	Content string                     `json:"content" validate:"require"`
	Channel domainNotification.Channel `json:"channel" validate:"require"`
	UserID  string                     `json:"user_id" validate:"require"`
}

type NotificationResponse struct {
	ID        string                     `json:"id"`
	Title     string                     `json:"title"`
	Content   string                     `json:"content"`
	Channel   domainNotification.Channel `json:"channel"`
	UserID    string                     `json:"user_id"`
	CreatedAt time.Time                  `json:"created_at"`
	UpdatedAt time.Time                  `json:"updated_at"`
	DeletedAt *time.Time                 `json:"deleted_at,omitempty"`
}

type DeleteNotificationResponse struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

func toNotificationResponse(n domainNotification.Notification) NotificationResponse {
	return NotificationResponse{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Channel:   n.Channel,
		UserID:    n.UserID,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
		DeletedAt: n.DeletedAt,
	}
}
