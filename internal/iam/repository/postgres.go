package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
)

type userModel struct {
	ID       string `gorm:"column:id;primaryKey"`
	Name     string `gorm:"column:name"`
	Email    string `gorm:"column:email"`
	Role     string `gorm:"column:role"`
	Password string `gorm:"column:password"`
}

func (userModel) TableName() string { return "users" }

type gormAuthRepo struct {
	db *gorm.DB
}

func NewPostgresAuthRepository(db *gorm.DB) AuthRepository {
	return &gormAuthRepo{db: db}
}

func (r *gormAuthRepo) FindByEmail(ctx context.Context, email string) (*UserCredential, error) {
	var m userModel
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal("failed to fetch user", err)
	}
	return &UserCredential{
		ID:             m.ID,
		Name:           m.Name,
		Email:          m.Email,
		Role:           m.Role,
		HashedPassword: m.Password,
	}, nil
}

func (r *gormAuthRepo) FindByID(ctx context.Context, id string) (*UserCredential, error) {
	var m userModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal("failed to fetch user", err)
	}
	return &UserCredential{
		ID:             m.ID,
		Name:           m.Name,
		Email:          m.Email,
		Role:           m.Role,
		HashedPassword: m.Password,
	}, nil
}

func (r *gormAuthRepo) CreateUser(ctx context.Context, name, email, hashedPassword, role string) (string, error) {
	m := userModel{
		ID:       uuid.New().String(),
		Name:     name,
		Email:    email,
		Password: hashedPassword,
		Role:     role,
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return "", apperror.Internal("failed to create user", err)
	}
	return m.ID, nil
}

func (r *gormAuthRepo) UpdatePassword(ctx context.Context, userID, hashedPassword string) error {
	result := r.db.WithContext(ctx).Model(&userModel{ID: userID}).Updates(map[string]interface{}{
		"password":   hashedPassword,
		"updated_at": gorm.Expr("NOW()"),
	})
	if result.Error != nil {
		return apperror.Internal("failed to update password", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("user")
	}
	return nil
}
