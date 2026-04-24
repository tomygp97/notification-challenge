package notification

import (
	"context"

	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type Sender interface {
	Send(ctx context.Context, notification *domainNotification.Notification) error
}
