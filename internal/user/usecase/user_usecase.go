package usecase

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/user/entity"
	"github.com/yourusername/go-boilerplate/internal/user/repository"
)

type UserUsecase interface {
	GetAll(ctx context.Context, filter entity.UserFilter) ([]entity.User, int64, error)
	GetByID(ctx context.Context, id string) (*entity.User, error)
	Create(ctx context.Context, input entity.CreateUserInput) (*entity.User, error)
	Update(ctx context.Context, input entity.UpdateUserInput) (*entity.User, error)
	Delete(ctx context.Context, id string) error
}

type userUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) UserUsecase {
	return &userUsecase{repo: repo}
}

func (u *userUsecase) GetAll(ctx context.Context, filter entity.UserFilter) ([]entity.User, int64, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 10
	}
	return u.repo.FindAll(ctx, filter)
}

func (u *userUsecase) GetByID(ctx context.Context, id string) (*entity.User, error) {
	return u.repo.FindByID(ctx, id)
}

func (u *userUsecase) Create(ctx context.Context, input entity.CreateUserInput) (*entity.User, error) {
	// Check email uniqueness
	existing, err := u.repo.FindByEmail(ctx, input.Email)
	if err == nil && existing != nil {
		return nil, apperror.AlreadyExists("email")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.Internal("failed to hash password", err)
	}

	role := input.Role
	if role == "" {
		role = "user"
	}

	user := &entity.User{
		Name:  input.Name,
		Email: input.Email,
		Role:  role,
	}

	if err := u.repo.Create(ctx, user, string(hashed)); err != nil {
		return nil, apperror.Internal("failed to create user", err)
	}

	return user, nil
}

func (u *userUsecase) Update(ctx context.Context, input entity.UpdateUserInput) (*entity.User, error) {
	user, err := u.repo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	user.Name = input.Name

	if err := u.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (u *userUsecase) Delete(ctx context.Context, id string) error {
	_, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	return u.repo.Delete(ctx, id)
}
