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
	DeliveryStatus      domainNotification.DeliveryStatus `json:"delivery_status"`
	DeliveryAttemptedAt *time.Time                        `json:"delivery_attempted_at,omitempty"`
	DeliveredAt         *time.Time                        `json:"delivered_at,omitempty"`
	DeliveryError       string                            `json:"delivery_error,omitempty"`
	CreatedAt time.Time                  `json:"created_at"`
	UpdatedAt time.Time                  `json:"updated_at"`
	DeletedAt *time.Time                 `json:"deleted_at,omitempty"`
}

type DeleteNotificationResponse struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

func toNotificationResponse(n domainNotification.Notification) NotificationResponse {
	var attemptedAt *time.Time
	if !n.DeliveryAttemptedAt.IsZero() {
		t := n.DeliveryAttemptedAt
		attemptedAt = &t
	}
	var deliveredAt *time.Time
	if !n.DeliveredAt.IsZero() {
		t := n.DeliveredAt
		deliveredAt = &t
	}
	return NotificationResponse{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Channel:   n.Channel,
		UserID:    n.UserID,
		DeliveryStatus:      n.DeliveryStatus,
		DeliveryAttemptedAt: attemptedAt,
		DeliveredAt:         deliveredAt,
		DeliveryError:       n.DeliveryError,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
		DeletedAt: n.DeletedAt,
	}
}
