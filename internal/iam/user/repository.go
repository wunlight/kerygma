package user

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/alexedwards/argon2id"
)

type Repository interface {
	Create(ctx context.Context, name string, email string, passwordHash string, roleID string) error
	GetByID(ctx context.Context, id string) (User, error)
	List(ctx context.Context) ([]User, error)
	Update(ctx context.Context, id string, name string, roleID string) error
	Delete(ctx context.Context, id string) error
	HashPassword(password string) (string, error)
	VerifyPassword(ctx context.Context, password string) (bool, error)
	GetByEmail(ctx context.Context, email string) (User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *userRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, name string, email string, passwordHash string, roleID string) error {
	query := `INSERT INTO users (name, email, password_hash, role_id) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, name, email, passwordHash, roleID)
	return err
}

func (r *userRepository) GetByID(ctx context.Context, id string) (User, error) {
	query := `SELECT u.id, u.name, u.email, u.password_hash, u.role_id, r.name AS role_name, u.created_at FROM users u LEFT JOIN roles r ON u.role_id = r.id WHERE u.id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.RoleID, &u.RoleName, &u.CreatedAt)
	if err != nil {
		return User{}, fmt.Errorf("user get by id: %w", err)
	}
	return u, nil
}

func (r *userRepository) List(ctx context.Context) ([]User, error) {
	query := `SELECT u.id, u.name, u.email, u.password_hash, u.role_id, r.name AS role_name, u.created_at FROM users u LEFT JOIN roles r ON u.role_id = r.id ORDER BY u.created_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("user list: %w", err)
	}
	defer rows.Close()

	items := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.RoleID, &u.RoleName, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("user scan: %w", err)
		}
		items = append(items, u)
	}
	return items, rows.Err()
}

func (r *userRepository) Update(ctx context.Context, id string, name string, roleID string) error {
	query := `UPDATE users SET name = $1, role_id = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, name, roleID, id)
	return err
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *userRepository) HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}

func (r *userRepository) VerifyPassword(ctx context.Context, password string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, "placeholder")
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	query := `SELECT u.id, u.name, u.email, u.password_hash, u.role_id, r.name AS role_name, u.created_at FROM users u LEFT JOIN roles r ON u.role_id = r.id WHERE u.email = $1`
	row := r.db.QueryRowContext(ctx, query, email)

	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.RoleID, &u.RoleName, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return User{}, fmt.Errorf("user get by email: %w", err)
		}
		return User{}, fmt.Errorf("user get by email: %w", err)
	}
	return u, nil
}