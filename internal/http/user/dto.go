package user

import (
	"time"

	domainUser "github.com/tomygp97/notification-challenge/internal/domain/user"
)

type UserRequest struct {
	Name     string `json:"name" validate:"require"`
	Email    string `json:"email" validate:"require"`
	Password string `json:"password" validate:"require"`
}

type UserResponse struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type DeleteUserResponse struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

func toUserResponse(u domainUser.User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		DeletedAt: u.DeletedAt,
	}
}

type LoginRequest struct {
	Email    string `json:"email" validate:"require"`
	Password string `json:"password" validate:"require"`
}

type LoginResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token"`
}
