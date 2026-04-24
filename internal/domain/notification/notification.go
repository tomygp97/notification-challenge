package notification

import (
	"time"

	"github.com/google/uuid"
)

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
	ChannelPush  Channel = "push"
)

type DeliveryStatus string

const (
	DeliveryStatusPending   DeliveryStatus = "pending"
	DeliveryStatusDelivered DeliveryStatus = "sent"
	DeliveryStatusFailed    DeliveryStatus = "failed"
)

type Notification struct {
	ID                  string
	Title               string
	Content             string
	Channel             Channel
	UserID              string         `db:"user_id"`
	DeliveryStatus      DeliveryStatus `db:"delivery_status"`
	DeliveryAttemptedAt time.Time      `db:"delivery_attempted_at"`
	DeliveredAt         time.Time      `db:"delivered_at"`
	DeliveryError       string         `db:"delivery_error"`
	CreatedAt           time.Time      `db:"created_at"`
	UpdatedAt           time.Time      `db:"updated_at"`
	DeletedAt           *time.Time     `db:"deleted_at"`
}

func NewNotification(title, content string, channel Channel, userID string) (*Notification, error) {
	switch {
	case title == "":
		return nil, ErrInvalidTitle
	case content == "":
		return nil, ErrInvalidContent
	case channel == "":
		return nil, ErrInvalidChannel
	case channel != ChannelEmail && channel != ChannelSMS && channel != ChannelPush:
		return nil, ErrInvalidChannelValue
	case userID == "":
		return nil, ErrInvalidUserID
	}
	return &Notification{
		ID:        uuid.New().String(),
		Title:     title,
		Content:   content,
		Channel:   channel,
		UserID:    userID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		DeletedAt: nil,
	}, nil
}

func (n *Notification) Update(title, content string, channel Channel, userID string) error {
	switch {
	case title == "":
		return ErrInvalidTitle
	case content == "":
		return ErrInvalidContent
	case channel == "":
		return ErrInvalidChannel
	case channel != ChannelEmail && channel != ChannelSMS && channel != ChannelPush:
		return ErrInvalidChannelValue
	case userID == "":
		return ErrInvalidUserID
	}
	n.Title = title
	n.Content = content
	n.Channel = channel
	n.UserID = userID
	n.UpdatedAt = time.Now().UTC()
	return nil
}
