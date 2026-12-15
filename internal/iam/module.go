package iam

import (
	"database/sql"
	"net/http"

	"github.com/wunlight/kerygma/internal/iam/permission"
	"github.com/wunlight/kerygma/internal/iam/role"
	"github.com/wunlight/kerygma/internal/iam/user"
)

type Module struct {
	Permission *permission.Handler
	Role       *role.Handler
	User       *user.Handler
}

func NewModule(db *sql.DB) *Module {
	permRepo := permission.NewPermissionRepository(db)
	permService := permission.NewPermissionService(permRepo)
	permHandler := permission.NewHandler(permService)

	roleRepo := role.NewRoleRepository(db)
	roleService := role.NewRoleService(roleRepo)
	roleHandler := role.NewHandler(roleService)

	userRepo := user.NewUserRepository(db)
	userService := user.NewUserService(userRepo)
	userHandler := user.NewHandler(userService)

	return &Module{
		Permission: permHandler,
		Role:       roleHandler,
		User:       userHandler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.Permission.RegisterRoutes(mux)
	m.Role.RegisterRoutes(mux)
	m.User.RegisterRoutes(mux)
}