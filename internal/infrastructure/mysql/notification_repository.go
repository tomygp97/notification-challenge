package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
)

type NotificationRepository struct {
	db *sqlx.DB
}

func NewNotificationRepository(db *sqlx.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) GetNotificationsByUserID(ctx context.Context, userID string) ([]domainNotification.Notification, error) {
	q := `SELECT id, title, content, channel, user_id, created_at, updated_at, deleted_at FROM notifications WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at DESC`

	notifications := []domainNotification.Notification{}
	err := r.db.SelectContext(ctx, &notifications, q, userID)
	if err != nil {
		return nil, err
	}
	return notifications, nil
}

func (r *NotificationRepository) GetNotificationByID(ctx context.Context, id string) (*domainNotification.Notification, error) {
	q := `SELECT id, title, content, channel, user_id, created_at, updated_at FROM notifications WHERE id = ? AND deleted_at IS NULL`

	var notification domainNotification.Notification
	err := r.db.GetContext(ctx, &notification, q, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domainNotification.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &notification, nil
}

func (r *NotificationRepository) CreateNotification(ctx context.Context, notification *domainNotification.Notification) error {
	q := `INSERT INTO notifications (id, title, content, channel, user_id) VALUES (?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q, notification.ID, notification.Title, notification.Content, notification.Channel, notification.UserID)
	if err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) UpdateNotification(ctx context.Context, notification *domainNotification.Notification) error {
	q := `UPDATE notifications SET title = ?, content = ?, channel = ?, user_id = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`
	result, err := r.db.ExecContext(ctx, q, notification.Title, notification.Content, notification.Channel, notification.UserID, notification.ID, notification.UserID)
	if err != nil {
		return err
	}
	if err := checkRowsAffected(result, domainNotification.ErrNotFound); err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) DeleteNotification(ctx context.Context, id, userID string) (deleted bool, err error) {
	q := `UPDATE notifications SET deleted_at = NOW() WHERE id = ? AND user_id = ? AND deleted_at IS NULL`
	result, err := r.db.ExecContext(ctx, q, id, userID)
	if err != nil {
		return false, err
	}
	if err := checkRowsAffected(result, domainNotification.ErrNotFound); err != nil {
		return false, err
	}
	return true, nil
}

func (r *NotificationRepository) MarkSent(ctx context.Context, id string, attemptedAt time.Time) error {
	q := `UPDATE notifications SET delivery_status = 'sent', delivery_attempted_at = ?, delivered_at = ? WHERE id = ? AND deleted_at IS NULL`
	_, err := r.db.ExecContext(ctx, q, attemptedAt, attemptedAt, id)
	if err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) MarkFailed(ctx context.Context, id string, attemptedAt time.Time, errMsg string) error {
	q := `UPDATE notifications SET delivery_status = 'failed', delivery_attempted_at = ?, delivered_at = NULL, delivery_error = ? WHERE id = ? AND deleted_at IS NULL`
	_, err := r.db.ExecContext(ctx, q, attemptedAt, errMsg, id)
	if err != nil {
		return err
	}
	return nil
}
