package user

import (
	"context"
)

type Service interface {
	Create(ctx context.Context, name string, email string, passwordHash string, roleID string) error
	GetByID(ctx context.Context, id string) (User, error)
	List(ctx context.Context) ([]User, error)
	Update(ctx context.Context, id string, name string, email string, passwordHash string, roleID string) error
	Delete(ctx context.Context, id string) error
}

type userService struct {
	repo Repository
}

func NewUserService(repo Repository) *userService {
	return &userService{repo: repo}
}

func (s *userService) Create(ctx context.Context, name string, email string, passwordHash string, roleID string) error {
	return s.repo.Create(ctx, name, email, passwordHash, roleID)
}

func (s *userService) GetByID(ctx context.Context, id string) (User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *userService) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *userService) Update(ctx context.Context, id string, name string, email string, passwordHash string, roleID string) error {
	return s.repo.Update(ctx, id, name, email, passwordHash, roleID)
}

func (s *userService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}