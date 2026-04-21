package user

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           string
	Name         string
	Email        string
	Password     string
	TokenVersion int        `db:"token_version"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at"`
}

func NewUser(name, email, password string) (*User, error) {
	switch {
	case name == "":
		return nil, ErrInvalidName
	case email == "":
		return nil, ErrInvalidEmail
	case password == "":
		return nil, ErrInvalidPassword
	}
	return &User{
		ID:        uuid.New().String(),
		Name:      name,
		Email:     email,
		Password:  password,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		DeletedAt: nil,
	}, nil
}

func (u *User) Update(name string, email string) error {
	switch {
	case name == "":
		return ErrInvalidName
	case email == "":
		return ErrInvalidEmail
	}

	u.Name = name
	u.Email = email
	u.UpdatedAt = time.Now().UTC()
	return nil
}
