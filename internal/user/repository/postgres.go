package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/user/entity"
)

type userRecord struct {
	ID        string    `gorm:"column:id;primaryKey"`
	Name      string    `gorm:"column:name"`
	Email     string    `gorm:"column:email"`
	Password  string    `gorm:"column:password"`
	Role      string    `gorm:"column:role"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (userRecord) TableName() string { return "users" }

func toUser(r userRecord) entity.User {
	return entity.User{
		ID:        r.ID,
		Name:      r.Name,
		Email:     r.Email,
		Role:      r.Role,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

type gormUserRepo struct {
	db *gorm.DB
}

func NewPostgresUserRepository(db *gorm.DB) UserRepository {
	return &gormUserRepo{db: db}
}

func (r *gormUserRepo) FindAll(ctx context.Context, filter entity.UserFilter) ([]entity.User, int64, error) {
	base := r.db.WithContext(ctx).Model(&userRecord{})
	if filter.Role != "" {
		base = base.Where("role = ?", filter.Role)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal("failed to count users", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	var records []userRecord
	if err := base.Session(&gorm.Session{}).Order("created_at DESC").Offset(offset).Limit(filter.Limit).Find(&records).Error; err != nil {
		return nil, 0, apperror.Internal("failed to fetch users", err)
	}

	users := make([]entity.User, len(records))
	for i, rec := range records {
		users[i] = toUser(rec)
	}
	return users, total, nil
}

func (r *gormUserRepo) FindByID(ctx context.Context, id string) (*entity.User, error) {
	var rec userRecord
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal("failed to fetch user", err)
	}
	u := toUser(rec)
	return &u, nil
}

func (r *gormUserRepo) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	var rec userRecord
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal("failed to fetch user by email", err)
	}
	u := toUser(rec)
	return &u, nil
}

func (r *gormUserRepo) Create(ctx context.Context, user *entity.User, hashedPassword string) error {
	user.ID = uuid.New().String()
	rec := userRecord{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Password: hashedPassword,
		Role:     user.Role,
	}
	if err := r.db.WithContext(ctx).Create(&rec).Error; err != nil {
		return apperror.Internal("failed to create user", err)
	}
	user.CreatedAt = rec.CreatedAt
	user.UpdatedAt = rec.UpdatedAt
	return nil
}

func (r *gormUserRepo) Update(ctx context.Context, user *entity.User) error {
	result := r.db.WithContext(ctx).Model(&userRecord{ID: user.ID}).Updates(map[string]interface{}{
		"name": user.Name,
	})
	if result.Error != nil {
		return apperror.Internal("failed to update user", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("user")
	}
	return nil
}

func (r *gormUserRepo) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&userRecord{}, "id = ?", id)
	if result.Error != nil {
		return apperror.Internal("failed to delete user", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("user")
	}
	return nil
}
