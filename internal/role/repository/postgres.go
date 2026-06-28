package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-boilerplate/internal/role/entity"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
)

type postgresRoleRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRoleRepository(db *pgxpool.Pool) RoleRepository {
	return &postgresRoleRepo{db: db}
}

func (r *postgresRoleRepo) FindAll(ctx context.Context) ([]entity.Role, error) {
	q := `SELECT id, name, permissions, created_at, updated_at FROM roles ORDER BY name`
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, apperror.Internal("failed to fetch roles", err)
	}
	defer rows.Close()

	var roles []entity.Role
	for rows.Next() {
		var role entity.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Permissions, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, apperror.Internal("failed to scan role", err)
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (r *postgresRoleRepo) FindByID(ctx context.Context, id string) (*entity.Role, error) {
	q := `SELECT id, name, permissions, created_at, updated_at FROM roles WHERE id = $1`
	var role entity.Role
	err := r.db.QueryRow(ctx, q, id).Scan(&role.ID, &role.Name, &role.Permissions, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NotFound("role")
		}
		return nil, apperror.Internal("failed to fetch role", err)
	}
	return &role, nil
}

func (r *postgresRoleRepo) FindByName(ctx context.Context, name string) (*entity.Role, error) {
	q := `SELECT id, name, permissions, created_at, updated_at FROM roles WHERE name = $1`
	var role entity.Role
	err := r.db.QueryRow(ctx, q, name).Scan(&role.ID, &role.Name, &role.Permissions, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NotFound("role")
		}
		return nil, apperror.Internal("failed to fetch role by name", err)
	}
	return &role, nil
}

func (r *postgresRoleRepo) FindByUserID(ctx context.Context, userID string) ([]entity.Role, error) {
	q := `
		SELECT r.id, r.name, r.permissions, r.created_at, r.updated_at
		FROM roles r
		INNER JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1
		ORDER BY r.name
	`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, apperror.Internal("failed to fetch user roles", err)
	}
	defer rows.Close()

	var roles []entity.Role
	for rows.Next() {
		var role entity.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Permissions, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, apperror.Internal("failed to scan role", err)
		}
		roles = append(roles, role)
	}
	return roles, nil
}

// FindUserIDsByRoleID returns all user IDs that currently have the given role assigned.
// Used to bulk-invalidate RBAC caches when a role's permissions change.
func (r *postgresRoleRepo) FindUserIDsByRoleID(ctx context.Context, roleID string) ([]string, error) {
	q := `SELECT user_id FROM user_roles WHERE role_id = $1`
	rows, err := r.db.Query(ctx, q, roleID)
	if err != nil {
		return nil, apperror.Internal("failed to fetch users for role", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, apperror.Internal("failed to scan user_id", err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// GetMergedPermissions returns a deduplicated union of all permissions
// granted to the user across all assigned roles.
func (r *postgresRoleRepo) GetMergedPermissions(ctx context.Context, userID string) ([]string, error) {
	q := `
		SELECT ARRAY(
			SELECT DISTINCT unnest(r.permissions)
			FROM roles r
			INNER JOIN user_roles ur ON ur.role_id = r.id
			WHERE ur.user_id = $1
		)
	`
	var perms []string
	if err := r.db.QueryRow(ctx, q, userID).Scan(&perms); err != nil {
		return nil, apperror.Internal("failed to fetch user permissions", err)
	}
	if perms == nil {
		perms = []string{}
	}
	return perms, nil
}

func (r *postgresRoleRepo) Create(ctx context.Context, role *entity.Role) error {
	role.ID = uuid.New().String()
	q := `
		INSERT INTO roles (id, name, permissions, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(ctx, q, role.ID, role.Name, role.Permissions).Scan(&role.CreatedAt, &role.UpdatedAt)
}

func (r *postgresRoleRepo) Update(ctx context.Context, role *entity.Role) error {
	q := `
		UPDATE roles SET name = $1, permissions = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING updated_at
	`
	err := r.db.QueryRow(ctx, q, role.Name, role.Permissions, role.ID).Scan(&role.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperror.NotFound("role")
		}
		return apperror.Internal("failed to update role", err)
	}
	return nil
}

func (r *postgresRoleRepo) Delete(ctx context.Context, id string) error {
	q := `DELETE FROM roles WHERE id = $1`
	tag, err := r.db.Exec(ctx, q, id)
	if err != nil {
		return apperror.Internal("failed to delete role", err)
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("role")
	}
	return nil
}

// DeleteByName refuses to delete the protected system roles.
func (r *postgresRoleRepo) DeleteByName(ctx context.Context, name string) error {
	if name == "superadmin" || name == "user" {
		return apperror.Forbidden("cannot delete protected role: " + name)
	}
	q := `DELETE FROM roles WHERE name = $1`
	tag, err := r.db.Exec(ctx, q, name)
	if err != nil {
		return apperror.Internal("failed to delete role by name", err)
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("role")
	}
	return nil
}

func (r *postgresRoleRepo) AssignToUser(ctx context.Context, userID, roleID string) error {
	q := `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	if _, err := r.db.Exec(ctx, q, userID, roleID); err != nil {
		return apperror.Internal("failed to assign role to user", err)
	}
	return nil
}

func (r *postgresRoleRepo) RevokeFromUser(ctx context.Context, userID, roleID string) error {
	q := `DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`
	tag, err := r.db.Exec(ctx, q, userID, roleID)
	if err != nil {
		return apperror.Internal("failed to revoke role from user", err)
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("user_role assignment")
	}
	return nil
}
