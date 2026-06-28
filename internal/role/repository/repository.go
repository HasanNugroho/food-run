package repository

import (
	"context"

	"github.com/yourusername/go-boilerplate/internal/role/entity"
)

type RoleRepository interface {
	FindAll(ctx context.Context) ([]entity.Role, error)
	FindByID(ctx context.Context, id string) (*entity.Role, error)
	FindByName(ctx context.Context, name string) (*entity.Role, error)
	FindByUserID(ctx context.Context, userID string) ([]entity.Role, error)
	FindUserIDsByRoleID(ctx context.Context, roleID string) ([]string, error)
	GetMergedPermissions(ctx context.Context, userID string) ([]string, error)
	Create(ctx context.Context, role *entity.Role) error
	Update(ctx context.Context, role *entity.Role) error
	Delete(ctx context.Context, id string) error
	DeleteByName(ctx context.Context, name string) error
	AssignToUser(ctx context.Context, userID, roleID string) error
	RevokeFromUser(ctx context.Context, userID, roleID string) error
}
