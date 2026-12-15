package role

import (
	"context"
	"database/sql"
	"fmt"
)

type Repository interface {
	Create(ctx context.Context, name string, label string, level int) error
	GetByID(ctx context.Context, id string) (Role, error)
	List(ctx context.Context) ([]Role, error)
	Update(ctx context.Context, id string, name string, label string, level int) error
	Delete(ctx context.Context, id string) error
}

type roleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *roleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(ctx context.Context, name string, label string, level int) error {
	query := `INSERT INTO roles (name, label, level) VALUES ($1, $2, $3)`
	_, err := r.db.ExecContext(ctx, query, name, label, level)
	return err
}

func (r *roleRepository) GetByID(ctx context.Context, id string) (Role, error) {
	query := `SELECT id, name, label, level, created_at FROM roles WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var rl Role
	err := row.Scan(&rl.ID, &rl.Name, &rl.Label, &rl.Level, &rl.CreatedAt)
	if err != nil {
		return Role{}, fmt.Errorf("role get by id: %w", err)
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