package notification

import (
	"context"
	"time"

	"github.com/tomygp97/notification-challenge/internal/application/user"
	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type Service struct {
	notificationRepo NotificationRepository
	userRepo         user.UserRepository
	senders          Sender
}

func NewService(notificationRepo NotificationRepository, userRepo user.UserRepository, senders Sender) *Service {
	return &Service{notificationRepo: notificationRepo, userRepo: userRepo, senders: senders}
}

func (s *Service) GetNotificationsByUserID(ctx context.Context, userID string) ([]domainNotification.Notification, error) {
	if userID == "" {
		return nil, domainNotification.ErrInvalidUserID
	}
	return s.notificationRepo.GetNotificationsByUserID(ctx, userID)
}

func (s *Service) GetNotificationByID(ctx context.Context, id string) (*domainNotification.Notification, error) {
	if id == "" {
		return nil, domainNotification.ErrInvalidID
	}
	return s.notificationRepo.GetNotificationByID(ctx, id)
}

func (s *Service) CreateNotification(ctx context.Context, title, content string, channel domainNotification.Channel, userID string) (*domainNotification.Notification, error) {
	if userID == "" {
		return nil, domainNotification.ErrInvalidUserID
	}
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	notification, err := domainNotification.NewNotification(title, content, channel, user.ID)
	if err != nil {
		return nil, err
	}

	if err := s.notificationRepo.CreateNotification(ctx, notification); err != nil {
		return nil, err
	}

	attemptedAt := time.Now().UTC()
	err = s.senders.Send(ctx, notification)

	if err == nil {
		notification.DeliveryStatus = domainNotification.DeliveryStatusDelivered
		notification.DeliveryAttemptedAt = attemptedAt
		notification.DeliveredAt = attemptedAt
		notification.DeliveryError = ""
		if err := s.notificationRepo.MarkSent(ctx, notification.ID, attemptedAt); err != nil {
			return nil, err
		}
		return notification, nil
	}
	notification.DeliveryStatus = domainNotification.DeliveryStatusFailed
	notification.DeliveryAttemptedAt = attemptedAt
	notification.DeliveredAt = time.Time{}
	notification.DeliveryError = err.Error()
	if err2 := s.notificationRepo.MarkFailed(ctx, notification.ID, attemptedAt, err.Error()); err2 != nil {
		return nil, err2
	}
	return notification, nil
}

func (s *Service) UpdateNotification(ctx context.Context, id string, title, content string, channel domainNotification.Channel, userID string) (*domainNotification.Notification, error) {
	if id == "" {
		return nil, domainNotification.ErrInvalidID
	}
	if userID == "" {
		return nil, domainNotification.ErrInvalidUserID
	}
	notification, err := s.notificationRepo.GetNotificationByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if notification.UserID != userID {
		return nil, domainNotification.ErrForbidden
	}
	if err := notification.Update(title, content, channel, userID); err != nil {
		return nil, err
	}
	return notification, s.notificationRepo.UpdateNotification(ctx, notification)
}

func (s *Service) DeleteNotification(ctx context.Context, id string, userID string) (deleted bool, err error) {
	if id == "" {
		return false, domainNotification.ErrInvalidID
	}
	if userID == "" {
		return false, domainNotification.ErrInvalidUserID
	}
	notification, err := s.notificationRepo.GetNotificationByID(ctx, id)
	if err != nil {
		return false, err
	}
	if notification.UserID != userID {
		return false, domainNotification.ErrForbidden
	}
	return s.notificationRepo.DeleteNotification(ctx, id, userID)
}
