package role

import (
	"context"
	"database/sql"
	"fmt"
)

type Repository interface {
	Create(ctx context.Context, name string, label string, level int) (string, error)
	GetByID(ctx context.Context, id string) (Role, error)
	List(ctx context.Context) ([]Role, error)
	Update(ctx context.Context, id string, name string, label string, level int) error
	Delete(ctx context.Context, id string) error
	AssignPermissions(ctx context.Context, roleID string, permissionIDs []string) error
	RevokePermissions(ctx context.Context, roleID string, permissionIDs []string) error
	GetCurrentPermissions(ctx context.Context, roleID string) ([]string, error)
}

type roleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *roleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(ctx context.Context, name string, label string, level int) (string, error) {
	query := `INSERT INTO roles (name, label, level) VALUES ($1, $2, $3) RETURNING id`
	var id string
	err := r.db.QueryRowContext(ctx, query, name, label, level).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create role: %w", err)
	}
	return id, nil
}

func (r *roleRepository) GetByID(ctx context.Context, id string) (Role, error) {
	query := `SELECT id, name, label, level, created_at FROM roles WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var rl Role
	err := row.Scan(&rl.ID, &rl.Name, &rl.Label, &rl.Level, &rl.CreatedAt)
	if err != nil {
		return Role{}, fmt.Errorf("role get by id: %w", err)
	}

	// Fetch permission IDs for this role
	rl.PermissionIDs, err = r.getPermissionIDs(ctx, rl.ID)
	if err != nil {
		return Role{}, fmt.Errorf("get role permissions: %w", err)
	}

	return rl, nil
}

func (r *roleRepository) List(ctx context.Context) ([]Role, error) {
	query := `SELECT id, name, label, level, created_at FROM roles ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("role list: %w", err)
	}
	defer rows.Close()

	items := make([]Role, 0)
	for rows.Next() {
		var rl Role
		if err := rows.Scan(&rl.ID, &rl.Name, &rl.Label, &rl.Level, &rl.CreatedAt); err != nil {
			return nil, fmt.Errorf("role scan: %w", err)
		}
		rl.PermissionIDs = []string{}
		items = append(items, rl)
	}
	return items, rows.Err()
}

func (r *roleRepository) Update(ctx context.Context, id string, name string, label string, level int) error {
	query := `UPDATE roles SET name = $1, label = $2, level = $3 WHERE id = $4`
	_, err := r.db.ExecContext(ctx, query, name, label, level, id)
	return err
}

func (r *roleRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM roles WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *roleRepository) AssignPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	query := `INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)`
	for _, pid := range permissionIDs {
		_, err := r.db.ExecContext(ctx, query, roleID, pid)
		if err != nil {
			return fmt.Errorf("assign permission %s: %w", pid, err)
		}
	}
	return nil
}

func (r *roleRepository) RevokePermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	query := `DELETE FROM role_permissions WHERE role_id = $1 AND permission_id = $2`
	for _, pid := range permissionIDs {
		_, err := r.db.ExecContext(ctx, query, roleID, pid)
		if err != nil {
			return fmt.Errorf("revoke permission %s: %w", pid, err)
		}
	}
	return nil
}

func (r *roleRepository) GetCurrentPermissions(ctx context.Context, roleID string) ([]string, error) {
	query := `SELECT permission_id FROM role_permissions WHERE role_id = $1`
	rows, err := r.db.QueryContext(ctx, query, roleID)
	if err != nil {
		return nil, fmt.Errorf("get current permissions: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan permission id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// getPermissionIDs fetches permission IDs from role_permissions table
func (r *roleRepository) getPermissionIDs(ctx context.Context, roleID string) ([]string, error) {
	query := `SELECT permission_id FROM role_permissions WHERE role_id = $1`
	rows, err := r.db.QueryContext(ctx, query, roleID)
	if err != nil {
		return nil, fmt.Errorf("get permission ids: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan permission id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}