package permission

import (
	"context"
	"fmt"
)

var errBlankKey = fmt.Errorf("key is blank")

type Service interface {
	Create(ctx context.Context, payload PermissionPayload) error
	GetByID(ctx context.Context, id string) (Permission, error)
	List(ctx context.Context) ([]Permission, error)
	Update(ctx context.Context, id string, payload PermissionPayload) error
	Delete(ctx context.Context, id string) error
}

type permissionService struct {
	repo Repository
}

func NewPermissionService(repo Repository) *permissionService {
	return &permissionService{repo: repo}
}

func (s *permissionService) Create(ctx context.Context, payload PermissionPayload) error {
	if payload.Key == "" {
		return errBlankKey
	}
	return s.repo.Create(ctx, payload)
}

func (s *permissionService) GetByID(ctx context.Context, id string) (Permission, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *permissionService) List(ctx context.Context) ([]Permission, error) {
	return s.repo.List(ctx)
}

func (s *permissionService) Update(ctx context.Context, id string, payload PermissionPayload) error {
	if payload.Key == "" {
		return errBlankKey
	}
	return s.repo.Update(ctx, id, payload)
}

func (s *permissionService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}