package rbac

import (
	"context"

	"gorm.io/gorm"

	"instantevent/internal/platform/database"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) RoleByKey(ctx context.Context, key RoleKey) (Role, error) {
	var role Role
	err := database.Conn(ctx, r.db).Where("key = ?", key).Take(&role).Error
	return role, err
}

func (r *Repository) List(ctx context.Context) ([]RoleResponse, error) {
	var rows []struct {
		Key           RoleKey
		PermissionKey Permission
	}
	err := database.Conn(ctx, r.db).Raw(`
		SELECT r.key, rp.permission_key
		FROM roles r JOIN role_permissions rp ON rp.role_id = r.id
		ORDER BY r.position, rp.permission_key`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	var roles []RoleResponse
	for _, row := range rows {
		if len(roles) == 0 || roles[len(roles)-1].Key != row.Key {
			roles = append(roles, RoleResponse{Key: row.Key})
		}
		last := &roles[len(roles)-1]
		last.Permissions = append(last.Permissions, row.PermissionKey)
	}
	return roles, nil
}
