package permission

type Permission struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

type PermissionPayload struct {
	Key        string `json:"key"`
	Description string `json:"description,omitempty"`
}