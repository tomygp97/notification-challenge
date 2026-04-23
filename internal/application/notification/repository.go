package notification

import (
	"context"

	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type NotificationRepository interface {
	GetNotificationsByUserID(ctx context.Context, userID string) ([]domainNotification.Notification, error)
	GetNotificationByID(ctx context.Context, id string) (*domainNotification.Notification, error)
	CreateNotification(ctx context.Context, notification *domainNotification.Notification) error
	UpdateNotification(ctx context.Context, notification *domainNotification.Notification) error
	DeleteNotification(ctx context.Context, id, userID string) (deleted bool, err error)
}
