package senders

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type PushSender struct {
}

func NewPushSender() *PushSender {
	return &PushSender{}
}

func (s *PushSender) Send(ctx context.Context, n *domainNotification.Notification) error {
	_ = ctx
	deviceToken := "dev_" + n.UserID
	if deviceToken == "" || len(deviceToken) < 10 || !strings.HasPrefix(deviceToken, "dev_") {
		return domainNotification.ErrInvalidDeviceToken
	}

	payload := map[string]any{
		"notification_id": n.ID,
		"user_id":         n.UserID,
		"title":           n.Title,
		"content":         n.Content,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	slog.Info("Push payload sent successfully", "user_id", n.UserID, "notification_id", n.ID, "payload", string(jsonPayload))
	return nil
}
