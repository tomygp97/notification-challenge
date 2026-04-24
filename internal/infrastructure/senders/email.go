package senders

import (
	"bytes"
	"context"
	"log/slog"
	"net/mail"
	"text/template"

	appUser "github.com/tomygp97/notification-challenge/internal/application/user"
	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type EmailSender struct {
	users appUser.UserRepository
}

func NewEmailSender(users appUser.UserRepository) *EmailSender {
	return &EmailSender{users: users}
}

func (s *EmailSender) Send(ctx context.Context, n *domainNotification.Notification) error {
	u, err := s.users.GetUserByID(ctx, n.UserID)
	if err != nil {
		return err
	}
	if _, err := mail.ParseAddress(u.Email); err != nil {
		return domainNotification.ErrInvalidRecipient
	}

	tplStr := "Hello, {{.Name}}! {{.Title}} {{.Content}}"
	t := template.New("email")
	t, err = t.Parse(tplStr)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	err = t.Execute(&buf, map[string]string{
		"Name":    u.Name,
		"Title":   n.Title,
		"Content": n.Content,
	})
	if err != nil {
		return err
	}
	body := buf.String()
	slog.Info("Email sent successfully", "user_id", u.ID, "notification_id", n.ID, "email", u.Email, "body", body)

	return nil
}
