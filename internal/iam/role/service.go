package role

import (
	"context"
)

type Service interface {
	Create(ctx context.Context, name string, label string, level int) error
	GetByID(ctx context.Context, id string) (Role, error)
	List(ctx context.Context) ([]Role, error)
	Update(ctx context.Context, id string, name string, label string, level int) error
	Delete(ctx context.Context, id string) error
}

type roleService struct {
	repo Repository
}

func NewRoleService(repo Repository) *roleService {
	return &roleService{repo: repo}
}

func (s *roleService) Create(ctx context.Context, name string, label string, level int) error {
	return s.repo.Create(ctx, name, label, level)
}

func (s *roleService) GetByID(ctx context.Context, id string) (Role, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *roleService) List(ctx context.Context) ([]Role, error) {
	return s.repo.List(ctx)
}

func (s *roleService) Update(ctx context.Context, id string, name string, label string, level int) error {
	return s.repo.Update(ctx, id, name, label, level)
}

func (s *roleService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}