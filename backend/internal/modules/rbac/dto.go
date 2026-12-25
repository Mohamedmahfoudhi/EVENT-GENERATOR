package rbac

type RoleResponse struct {
	Key         RoleKey      `json:"key"`
	Permissions []Permission `json:"permissions"`
}
