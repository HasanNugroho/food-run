package usecase

import (
	"context"

	"github.com/yourusername/go-boilerplate/internal/role/entity"
	"github.com/yourusername/go-boilerplate/internal/role/repository"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
)

type RoleUsecase interface {
	GetAll(ctx context.Context) ([]entity.Role, error)
	GetByID(ctx context.Context, id string) (*entity.Role, error)
	GetByUserID(ctx context.Context, userID string) ([]entity.Role, error)
	// GetUserIDsByRoleID returns all users that have the given role — used for cache invalidation.
	GetUserIDsByRoleID(ctx context.Context, roleID string) ([]string, error)
	// GetMergedPermissions satisfies middleware.PermissionFetcher
	GetMergedPermissions(ctx context.Context, userID string) ([]string, error)
	// AssignDefaultRoleToUser satisfies iam/usecase.DefaultRoleAssigner
	AssignDefaultRoleToUser(ctx context.Context, userID string) error
	Create(ctx context.Context, input entity.CreateRoleInput) (*entity.Role, error)
	Update(ctx context.Context, input entity.UpdateRoleInput) (*entity.Role, error)
	Delete(ctx context.Context, id string) error
	AssignToUser(ctx context.Context, userID, roleID string) error
	RevokeFromUser(ctx context.Context, userID, roleID string) error
}

type roleUsecase struct {
	repo repository.RoleRepository
}

func NewRoleUsecase(repo repository.RoleRepository) RoleUsecase {
	return &roleUsecase{repo: repo}
}

func (u *roleUsecase) GetAll(ctx context.Context) ([]entity.Role, error) {
	return u.repo.FindAll(ctx)
}

func (u *roleUsecase) GetByID(ctx context.Context, id string) (*entity.Role, error) {
	return u.repo.FindByID(ctx, id)
}

func (u *roleUsecase) GetByUserID(ctx context.Context, userID string) ([]entity.Role, error) {
	return u.repo.FindByUserID(ctx, userID)
}

func (u *roleUsecase) GetUserIDsByRoleID(ctx context.Context, roleID string) ([]string, error) {
	return u.repo.FindUserIDsByRoleID(ctx, roleID)
}

func (u *roleUsecase) GetMergedPermissions(ctx context.Context, userID string) ([]string, error) {
	return u.repo.GetMergedPermissions(ctx, userID)
}

// AssignDefaultRoleToUser assigns the built-in "user" role to a newly registered user.
func (u *roleUsecase) AssignDefaultRoleToUser(ctx context.Context, userID string) error {
	role, err := u.repo.FindByName(ctx, "user")
	if err != nil {
		return apperror.Internal("default role 'user' not found", err)
	}
	return u.repo.AssignToUser(ctx, userID, role.ID)
}

func (u *roleUsecase) Create(ctx context.Context, input entity.CreateRoleInput) (*entity.Role, error) {
	existing, err := u.repo.FindByName(ctx, input.Name)
	if err == nil && existing != nil {
		return nil, apperror.AlreadyExists("role")
	}

	if input.Permissions == nil {
		input.Permissions = []string{}
	}

	role := &entity.Role{
		Name:        input.Name,
		Permissions: input.Permissions,
	}
	if err := u.repo.Create(ctx, role); err != nil {
		return nil, apperror.Internal("failed to create role", err)
	}
	return role, nil
}

func (u *roleUsecase) Update(ctx context.Context, input entity.UpdateRoleInput) (*entity.Role, error) {
	role, err := u.repo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	if input.Name != role.Name {
		existing, err := u.repo.FindByName(ctx, input.Name)
		if err == nil && existing != nil {
			return nil, apperror.AlreadyExists("role name")
		}
	}

	role.Name = input.Name
	role.Permissions = input.Permissions
	if role.Permissions == nil {
		role.Permissions = []string{}
	}

	if err := u.repo.Update(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (u *roleUsecase) Delete(ctx context.Context, id string) error {
	role, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if role.Name == "superadmin" || role.Name == "user" {
		return apperror.Forbidden("cannot delete protected role: " + role.Name)
	}
	return u.repo.Delete(ctx, id)
}

func (u *roleUsecase) AssignToUser(ctx context.Context, userID, roleID string) error {
	if _, err := u.repo.FindByID(ctx, roleID); err != nil {
		return err
	}
	return u.repo.AssignToUser(ctx, userID, roleID)
}

func (u *roleUsecase) RevokeFromUser(ctx context.Context, userID, roleID string) error {
	return u.repo.RevokeFromUser(ctx, userID, roleID)
}
