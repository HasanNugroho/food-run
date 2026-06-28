package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/yourusername/go-boilerplate/internal/role/entity"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
)

type roleRecord struct {
	ID          string         `gorm:"column:id;primaryKey"`
	Name        string         `gorm:"column:name"`
	Permissions pq.StringArray `gorm:"type:text[];column:permissions"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;autoUpdateTime"`
}

func (roleRecord) TableName() string { return "roles" }

func toRole(r roleRecord) entity.Role {
	perms := []string(r.Permissions)
	if perms == nil {
		perms = []string{}
	}
	return entity.Role{
		ID:          r.ID,
		Name:        r.Name,
		Permissions: perms,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

type gormRoleRepo struct {
	db *gorm.DB
}

func NewPostgresRoleRepository(db *gorm.DB) RoleRepository {
	return &gormRoleRepo{db: db}
}

func (r *gormRoleRepo) FindAll(ctx context.Context) ([]entity.Role, error) {
	var records []roleRecord
	if err := r.db.WithContext(ctx).Order("name").Find(&records).Error; err != nil {
		return nil, apperror.Internal("failed to fetch roles", err)
	}
	roles := make([]entity.Role, len(records))
	for i, rec := range records {
		roles[i] = toRole(rec)
	}
	return roles, nil
}

func (r *gormRoleRepo) FindByID(ctx context.Context, id string) (*entity.Role, error) {
	var rec roleRecord
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("role")
		}
		return nil, apperror.Internal("failed to fetch role", err)
	}
	role := toRole(rec)
	return &role, nil
}

func (r *gormRoleRepo) FindByName(ctx context.Context, name string) (*entity.Role, error) {
	var rec roleRecord
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("role")
		}
		return nil, apperror.Internal("failed to fetch role by name", err)
	}
	role := toRole(rec)
	return &role, nil
}

func (r *gormRoleRepo) FindByUserID(ctx context.Context, userID string) ([]entity.Role, error) {
	var records []roleRecord
	err := r.db.WithContext(ctx).
		Joins("INNER JOIN user_roles ur ON ur.role_id = roles.id").
		Where("ur.user_id = ?", userID).
		Order("roles.name").
		Find(&records).Error
	if err != nil {
		return nil, apperror.Internal("failed to fetch user roles", err)
	}
	roles := make([]entity.Role, len(records))
	for i, rec := range records {
		roles[i] = toRole(rec)
	}
	return roles, nil
}

func (r *gormRoleRepo) FindUserIDsByRoleID(ctx context.Context, roleID string) ([]string, error) {
	type row struct {
		UserID string `gorm:"column:user_id"`
	}
	var rows []row
	if err := r.db.WithContext(ctx).
		Raw("SELECT user_id FROM user_roles WHERE role_id = ?", roleID).
		Scan(&rows).Error; err != nil {
		return nil, apperror.Internal("failed to fetch users for role", err)
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.UserID
	}
	return ids, nil
}

func (r *gormRoleRepo) GetMergedPermissions(ctx context.Context, userID string) ([]string, error) {
	sqlRows, err := r.db.WithContext(ctx).Raw(`
		SELECT ARRAY(
			SELECT DISTINCT unnest(r.permissions)
			FROM roles r
			INNER JOIN user_roles ur ON ur.role_id = r.id
			WHERE ur.user_id = ?
		)`, userID).Rows()
	if err != nil {
		return nil, apperror.Internal("failed to fetch user permissions", err)
	}
	defer sqlRows.Close()

	if sqlRows.Next() {
		var perms pq.StringArray
		if err := sqlRows.Scan(&perms); err != nil {
			return nil, apperror.Internal("failed to scan permissions", err)
		}
		if perms == nil {
			return []string{}, nil
		}
		return []string(perms), nil
	}
	return []string{}, nil
}

func (r *gormRoleRepo) Create(ctx context.Context, role *entity.Role) error {
	role.ID = uuid.New().String()
	rec := roleRecord{
		ID:          role.ID,
		Name:        role.Name,
		Permissions: pq.StringArray(role.Permissions),
	}
	if err := r.db.WithContext(ctx).Create(&rec).Error; err != nil {
		return apperror.Internal("failed to create role", err)
	}
	role.CreatedAt = rec.CreatedAt
	role.UpdatedAt = rec.UpdatedAt
	return nil
}

func (r *gormRoleRepo) Update(ctx context.Context, role *entity.Role) error {
	result := r.db.WithContext(ctx).Model(&roleRecord{ID: role.ID}).Updates(map[string]interface{}{
		"name":        role.Name,
		"permissions": pq.StringArray(role.Permissions),
	})
	if result.Error != nil {
		return apperror.Internal("failed to update role", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("role")
	}
	return nil
}

func (r *gormRoleRepo) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&roleRecord{}, "id = ?", id)
	if result.Error != nil {
		return apperror.Internal("failed to delete role", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("role")
	}
	return nil
}

func (r *gormRoleRepo) DeleteByName(ctx context.Context, name string) error {
	if name == "superadmin" || name == "user" {
		return apperror.Forbidden("cannot delete protected role: " + name)
	}
	result := r.db.WithContext(ctx).Where("name = ?", name).Delete(&roleRecord{})
	if result.Error != nil {
		return apperror.Internal("failed to delete role by name", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("role")
	}
	return nil
}

func (r *gormRoleRepo) AssignToUser(ctx context.Context, userID, roleID string) error {
	err := r.db.WithContext(ctx).Exec(
		"INSERT INTO user_roles (user_id, role_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
		userID, roleID,
	).Error
	if err != nil {
		return apperror.Internal("failed to assign role to user", err)
	}
	return nil
}

func (r *gormRoleRepo) RevokeFromUser(ctx context.Context, userID, roleID string) error {
	result := r.db.WithContext(ctx).Exec(
		"DELETE FROM user_roles WHERE user_id = ? AND role_id = ?",
		userID, roleID,
	)
	if result.Error != nil {
		return apperror.Internal("failed to revoke role from user", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("user_role assignment")
	}
	return nil
}
