package senders

import (
	"context"
	"log/slog"

	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type SMSSender struct {
}

func NewSMSSender() *SMSSender {
	return &SMSSender{}
}

func (s *SMSSender) Send(ctx context.Context, n *domainNotification.Notification) error {
	_ = ctx

	if len(n.Content) > 160 {
		return domainNotification.ErrSMSContentTooLong
	}
	fakePhoneNumber := "+1234567890"

	slog.Info("SMS sent successfully", "user_id", n.UserID, "notification_id", n.ID, "phone_number", fakePhoneNumber)
	return nil
}
