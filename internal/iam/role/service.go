package role

import (
	"context"
	"fmt"
)

type Service interface {
	Create(ctx context.Context, payload RolePayload) error
	GetByID(ctx context.Context, id string) (Role, error)
	List(ctx context.Context) ([]Role, error)
	Update(ctx context.Context, id string, payload RolePayload) error
	Delete(ctx context.Context, id string) error
}

type roleService struct {
	repo Repository
}

func NewRoleService(repo Repository) *roleService {
	return &roleService{repo: repo}
}

func (s *roleService) Create(ctx context.Context, payload RolePayload) error {
	id, err := s.repo.Create(ctx, payload.Name, payload.Label, payload.Level)
	if err != nil {
		return fmt.Errorf("create role: %w", err)
	}
	if err := s.repo.AssignPermissions(ctx, id, payload.PermissionIDs); err != nil {
		return fmt.Errorf("assign permissions: %w", err)
	}
	return nil
}

func (s *roleService) GetByID(ctx context.Context, id string) (Role, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *roleService) List(ctx context.Context) ([]Role, error) {
	return s.repo.List(ctx)
}

func (s *roleService) Update(ctx context.Context, id string, payload RolePayload) error {
	if err := s.repo.Update(ctx, id, payload.Name, payload.Label, payload.Level); err != nil {
		return fmt.Errorf("update role: %w", err)
	}

	currentPerms, err := s.repo.GetCurrentPermissions(ctx, id)
	if err != nil {
		return fmt.Errorf("get current permissions: %w", err)
	}

	currentMap := make(map[string]bool)
	for _, p := range currentPerms {
		currentMap[p] = true
	}

	newMap := make(map[string]bool)
	for _, p := range payload.PermissionIDs {
		newMap[p] = true
	}

	for _, pid := range currentPerms {
		if !newMap[pid] {
			if err := s.repo.RevokePermissions(ctx, id, []string{pid}); err != nil {
				return fmt.Errorf("revoke permission %s: %w", pid, err)
			}
		}
	}

	for _, pid := range payload.PermissionIDs {
		if !currentMap[pid] {
			if err := s.repo.AssignPermissions(ctx, id, []string{pid}); err != nil {
				return fmt.Errorf("assign permission %s: %w", pid, err)
			}
		}
	}

	return nil
}

func (s *roleService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
