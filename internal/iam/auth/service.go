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
}

type authService struct {
	userRepo  user.Repository
	roleRepo  role.Repository
	secret    string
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

func (s *authService) generateToken(userID, email, roleName string, permissions []string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"role":    roleName,
		"perms":   permissions,
		"registered claims": jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			Issuer:    "kerygma",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}