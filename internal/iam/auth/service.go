package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/wunlight/kerygma/internal/iam/user"
	"github.com/wunlight/kerygma/internal/iam/role"
	"github.com/golang-jwt/jwt/v5"
	"github.com/alexedwards/argon2id"
)

type Service interface {
	Login(ctx context.Context, email, password string) (user.UserResponse, string, error)
	Me(ctx context.Context, token string) (user.UserResponse, error)
}

type authService struct {
	userRepo user.Repository
	roleRepo role.Repository
	secret   string
}

func NewAuthService(userRepo user.Repository, roleRepo role.Repository, secret string) *authService {
	return &authService{userRepo: userRepo, roleRepo: roleRepo, secret: secret}
}

func (s *authService) Login(ctx context.Context, email, password string) (user.UserResponse, string, error) {
	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return user.UserResponse{}, "", fmt.Errorf("invalid email or password")
	}

	valid, err := argon2id.ComparePasswordAndHash(password, u.PasswordHash)
	if err != nil || !valid {
		return user.UserResponse{}, "", fmt.Errorf("invalid email or password")
	}

	perms, err := s.roleRepo.GetCurrentPermissions(ctx, u.RoleID)
	if err != nil {
		perms = []string{}
	}

	resp := user.UserResponse{
		ID:          u.ID,
		Name:        u.Name,
		Email:       u.Email,
		RoleName:    u.RoleName,
		Permissions: perms,
	}

	token, err := s.generateToken(u.ID, u.Email, u.RoleName, perms)
	if err != nil {
		return user.UserResponse{}, "", fmt.Errorf("failed to generate token")
	}
	return resp, token, nil
}

func (s *authService) Me(ctx context.Context, token string) (user.UserResponse, error) {
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	if err != nil {
		return user.UserResponse{}, fmt.Errorf("unauthorized")
	}


	expiresAt, ok := claims["expires_at"].(float64)
	if !ok {
		return user.UserResponse{}, fmt.Errorf("unauthorized")
	}

	expTime := time.Unix(int64(expiresAt), 0)
	if time.Now().After(expTime) {
		return user.UserResponse{}, fmt.Errorf("token expired")
	}


	userID := claims["user_id"].(string)
	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return user.UserResponse{}, fmt.Errorf("user not found")
	}


	perms, err := s.roleRepo.GetCurrentPermissions(ctx, u.RoleID)
	if err != nil {
		perms = []string{}
	}

	return user.UserResponse{
		ID:          u.ID,
		Name:        u.Name,
		Email:       u.Email,
		RoleName:    u.RoleName,
		Permissions: perms,
	}, nil
}

func (s *authService) generateToken(userID, email, roleName string, permissions []string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":   userID,
		"email":     email,
		"role":      roleName,
		"perms":     permissions,
		"expires_at": time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}