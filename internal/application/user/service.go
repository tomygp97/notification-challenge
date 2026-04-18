package user

import (
	"context"

	domainUser "github.com/tomygp97/notification-challenge/internal/domain/user"
)

type Service struct {
	userRepo UserRepository
}

func NewService(userRepo UserRepository) *Service {
	return &Service{userRepo: userRepo}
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
	//TODO: Hash password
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
