package user

import (
	"context"

	domainUser "github.com/tomygp97/notification-challenge/internal/domain/user"
)

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	CheckPassword(password, hash string) bool
}

type Service struct {
	userRepo       UserRepository
	passwordHasher PasswordHasher
}

func NewService(userRepo UserRepository, passwordHasher PasswordHasher) *Service {
	return &Service{userRepo: userRepo, passwordHasher: passwordHasher}
}

func (s *Service) GetUsers(ctx context.Context) ([]domainUser.User, error) {
	return s.userRepo.GetUsers(ctx)
}

func (s *Service) GetUserByID(ctx context.Context, id string) (*domainUser.User, error) {
	if id == "" {
		return nil, domainUser.ErrInvalidID
	}
	return s.userRepo.GetUserByID(ctx, id)
}

func (s *Service) CreateUser(ctx context.Context, name, email, password string) (*domainUser.User, error) {
	u, err := domainUser.NewUser(name, email, password)
	if err != nil {
		return nil, err
	}

	u.Password, err = s.passwordHasher.HashPassword(u.Password)
	if err != nil {
		return nil, err
	}
	return u, s.userRepo.CreateUser(ctx, u)
}

func (s *Service) UpdateUser(ctx context.Context, id string, name, email string) (*domainUser.User, error) {
	if id == "" {
		return nil, domainUser.ErrInvalidID
	}
	user, err := s.userRepo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := user.Update(name, email); err != nil {
		return nil, err
	}
	return user, s.userRepo.UpdateUser(ctx, user)
}

func (s *Service) DeleteUser(ctx context.Context, id string) (deleted bool, err error) {
	if id == "" {
		return false, domainUser.ErrInvalidID
	}
	return s.userRepo.DeleteUser(ctx, id)
}

func (s *Service) Login(ctx context.Context, email, password string) (*domainUser.User, error) {
	if email == "" {
		return nil, domainUser.ErrInvalidEmail
	}
	if password == "" {
		return nil, domainUser.ErrInvalidPassword
	}
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if !s.passwordHasher.CheckPassword(password, user.Password) {
		return nil, domainUser.ErrInvalidCredentials
	}
	return user, nil
}

func (s *Service) Logout(ctx context.Context, userID string) error {
	if userID == "" {
		return domainUser.ErrNotFound
	}
	return s.userRepo.IncrementTokenVersion(ctx, userID)
}
