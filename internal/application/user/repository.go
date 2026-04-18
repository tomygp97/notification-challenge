package user

import (
	"context"

	domainUser "github.com/tomygp97/notification-challenge/internal/domain/user"
)

type UserRepository interface {
	GetUsers(ctx context.Context) ([]domainUser.User, error)
	GetUserByID(ctx context.Context, id string) (*domainUser.User, error)
	CreateUser(ctx context.Context, user *domainUser.User) error
	UpdateUser(ctx context.Context, user *domainUser.User) error
	DeleteUser(ctx context.Context, id string) (deleted bool, err error)
}
