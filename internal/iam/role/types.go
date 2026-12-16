package role

type Role struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Level       int      `json:"level"`
	CreatedAt   string   `json:"created_at"`
	PermissionIDs []string `json:"permission_ids"`
}

type RolePayload struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Level       int      `json:"level"`
	PermissionIDs []string `json:"permission_ids"`
}