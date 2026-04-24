package senders

import (
	"context"

	appNotification "github.com/tomygp97/notification-challenge/internal/application/notification"
	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type MultiSender struct {
	byChannel map[domainNotification.Channel]appNotification.Sender
}

func NewMultiSender(byChannel map[domainNotification.Channel]appNotification.Sender) *MultiSender {
	return &MultiSender{byChannel: byChannel}
}

func (m *MultiSender) Send(ctx context.Context, n *domainNotification.Notification) error {
	s, ok := m.byChannel[n.Channel]
	if !ok {
		return domainNotification.ErrInvalidChannelValue
	}
	return s.Send(ctx, n)
}

