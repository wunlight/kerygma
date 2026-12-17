package iam

import (
	"database/sql"
	"net/http"

	"github.com/wunlight/kerygma/internal/iam/auth"
	"github.com/wunlight/kerygma/internal/iam/permission"
	"github.com/wunlight/kerygma/internal/iam/role"
	"github.com/wunlight/kerygma/internal/iam/user"
)

type Module struct {
	Permission *permission.Handler
	Role       *role.Handler
	User       *user.Handler
	Auth       *auth.Handler
}

func NewModule(db *sql.DB, jwtSecret string) *Module {
	permRepo := permission.NewPermissionRepository(db)
	permService := permission.NewPermissionService(permRepo)
	permHandler := permission.NewHandler(permService)

	roleRepo := role.NewRoleRepository(db)
	roleService := role.NewRoleService(roleRepo)
	roleHandler := role.NewHandler(roleService)

	userRepo := user.NewUserRepository(db)
	userService := user.NewUserService(userRepo)
	userHandler := user.NewHandler(userService)

	authService := auth.NewAuthService(userRepo, roleRepo, jwtSecret)
	authHandler := auth.NewHandler(authService, jwtSecret)

	return &Module{
		Permission: permHandler,
		Role:       roleHandler,
		User:       userHandler,
		Auth:       authHandler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.Auth.RegisterRoutes(mux)
	m.Permission.RegisterRoutes(mux)
	m.Role.RegisterRoutes(mux)
	m.User.RegisterRoutes(mux)
}
