package user

import (
	"context"
	"fmt"
)

type Service interface {
	Create(ctx context.Context, payload CreatePayload) error
	GetByID(ctx context.Context, id string) (User, error)
	List(ctx context.Context) ([]User, error)
	Update(ctx context.Context, id string, payload UpdatePayload) error
	Delete(ctx context.Context, id string) error
}

type userService struct {
	repo Repository
}

func NewUserService(repo Repository) *userService {
	return &userService{repo: repo}
}

func (s *userService) Create(ctx context.Context, payload CreatePayload) error {
	hashedPassword, err := s.repo.HashPassword(payload.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return s.repo.Create(ctx, payload.Name, payload.Email, hashedPassword, payload.RoleID)
}

func (s *userService) GetByID(ctx context.Context, id string) (User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *userService) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *userService) Update(ctx context.Context, id string, payload UpdatePayload) error {
	return s.repo.Update(ctx, id, payload.Name, payload.RoleID)
}

func (s *userService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}