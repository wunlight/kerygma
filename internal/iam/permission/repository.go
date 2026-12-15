package permission

import (
	"context"
	"database/sql"
	"fmt"
)

type Repository interface {
	Create(ctx context.Context, text string) error
	GetByID(ctx context.Context, id string) (Permission, error)
	List(ctx context.Context) ([]Permission, error)
	Update(ctx context.Context, id string, text string) error
	Delete(ctx context.Context, id string) error
}

type permissionRepository struct {
	db *sql.DB
}

func NewPermissionRepository(db *sql.DB) *permissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) Create(ctx context.Context, text string) error {
	query := `INSERT INTO permissions (key, description) VALUES ($1, $2)`
	_, err := r.db.ExecContext(ctx, query, text, text)
	return err
}

func (r *permissionRepository) GetByID(ctx context.Context, id string) (Permission, error) {
	query := `SELECT id, key, description, created_at FROM permissions WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var p Permission
	err := row.Scan(&p.ID, &p.Key, &p.Description, &p.CreatedAt)
	if err != nil {
		return Permission{}, fmt.Errorf("permission get by id: %w", err)
	}
	return p, nil
}

func (r *permissionRepository) List(ctx context.Context) ([]Permission, error) {
	query := `SELECT id, key, description, created_at FROM permissions ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("permission list: %w", err)
	}
	defer rows.Close()

	items := make([]Permission, 0)
	for rows.Next() {
		var p Permission
		if err := rows.Scan(&p.ID, &p.Key, &p.Description, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("permission scan: %w", err)
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *permissionRepository) Update(ctx context.Context, id string, text string) error {
	query := `UPDATE permissions SET key = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, text, id)
	return err
}

func (r *permissionRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM permissions WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}