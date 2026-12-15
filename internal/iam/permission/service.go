package permission

import (
	"context"
)

type Service interface {
	Create(ctx context.Context, text string) error
	GetByID(ctx context.Context, id string) (Permission, error)
	List(ctx context.Context) ([]Permission, error)
	Update(ctx context.Context, id string, text string) error
	Delete(ctx context.Context, id string) error
}

type permissionService struct {
	repo Repository
}

func NewPermissionService(repo Repository) *permissionService {
	return &permissionService{repo: repo}
}

func (s *permissionService) Create(ctx context.Context, text string) error {
	return s.repo.Create(ctx, text)
}

func (s *permissionService) GetByID(ctx context.Context, id string) (Permission, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *permissionService) List(ctx context.Context) ([]Permission, error) {
	return s.repo.List(ctx)
}

func (s *permissionService) Update(ctx context.Context, id string, text string) error {
	return s.repo.Update(ctx, id, text)
}

func (s *permissionService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}