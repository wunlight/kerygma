package user

type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	RoleID       string `json:"-"`
	RoleName     string `json:"role_name"`
	CreatedAt    string `json:"created_at"`
}

type UserResponse struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	RoleName  string   `json:"role_name"`
	Permissions []string `json:"permissions"`
}

type CreatePayload struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	RoleID   string `json:"role_id"`
}

type UpdatePayload struct {
	Name   string `json:"name"`
	RoleID string `json:"role_id"`
}
