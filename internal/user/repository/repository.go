package repository

import (
	"context"

	"github.com/yourusername/go-boilerplate/internal/user/entity"
)

// UserRepository defines the data access contract
type UserRepository interface {
	FindAll(ctx context.Context, filter entity.UserFilter) ([]entity.User, int64, error)
	FindByID(ctx context.Context, id string) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	Create(ctx context.Context, user *entity.User, hashedPassword string) error
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id string) error
}
