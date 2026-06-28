package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/go-boilerplate/internal/place/entity"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
)

type placeRecord struct {
	ID            string     `gorm:"column:id;primaryKey"`
	Name          string     `gorm:"column:name"`
	Slug          string     `gorm:"column:slug"`
	Category      string     `gorm:"column:category"`
	Description   *string    `gorm:"column:description"`
	Address       string     `gorm:"column:address"`
	City          string     `gorm:"column:city"`
	Province      *string    `gorm:"column:province"`
	Lat           float64    `gorm:"column:lat"`
	Lng           float64    `gorm:"column:lng"`
	AvgRating     float64    `gorm:"column:avg_rating"`
	TotalCheckins int        `gorm:"column:total_checkins"`
	IsVerified    bool       `gorm:"column:is_verified"`
	CreatedBy     *string    `gorm:"column:created_by"`
	CreatedAt     time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt     *time.Time `gorm:"column:deleted_at"`
}

func (placeRecord) TableName() string { return "places" }

func toPlace(r placeRecord) entity.Place {
	return entity.Place{
		ID:            r.ID,
		Name:          r.Name,
		Slug:          r.Slug,
		Category:      r.Category,
		Description:   r.Description,
		Address:       r.Address,
		City:          r.City,
		Province:      r.Province,
		Lat:           r.Lat,
		Lng:           r.Lng,
		AvgRating:     r.AvgRating,
		TotalCheckins: r.TotalCheckins,
		IsVerified:    r.IsVerified,
		CreatedAt:     r.CreatedAt,
	}
}

type gormPlaceRepo struct {
	db *gorm.DB
}

func NewPostgresPlaceRepository(db *gorm.DB) PlaceRepository {
	return &gormPlaceRepo{db: db}
}

func (r *gormPlaceRepo) Create(ctx context.Context, input entity.CreatePlaceInput) (*entity.Place, error) {
	rec := placeRecord{
		ID:          uuid.New().String(),
		Name:        input.Name,
		Slug:        input.Slug,
		Category:    input.Category,
		Description: input.Description,
		Address:     input.Address,
		City:        input.City,
		Province:    input.Province,
		Lat:         input.Lat,
		Lng:         input.Lng,
		CreatedBy:   &input.CreatedBy,
	}
	if err := r.db.WithContext(ctx).Create(&rec).Error; err != nil {
		return nil, apperror.Internal("failed to create place", err)
	}
	p := toPlace(rec)
	return &p, nil
}

func (r *gormPlaceRepo) FindByID(ctx context.Context, id string) (*entity.Place, error) {
	var rec placeRecord
	if err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("place")
		}
		return nil, apperror.Internal("failed to fetch place", err)
	}
	p := toPlace(rec)
	return &p, nil
}

func (r *gormPlaceRepo) FindBySlug(ctx context.Context, slug string) (*entity.Place, error) {
	var rec placeRecord
	if err := r.db.WithContext(ctx).
		Where("slug = ? AND deleted_at IS NULL", slug).
		First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("place")
		}
		return nil, apperror.Internal("failed to fetch place by slug", err)
	}
	p := toPlace(rec)
	return &p, nil
}

func (r *gormPlaceRepo) FindAll(ctx context.Context, filter entity.ListPlacesFilter) ([]entity.Place, int64, error) {
	base := r.db.WithContext(ctx).Model(&placeRecord{}).Where("deleted_at IS NULL")

	if filter.City != "" {
		base = base.Where("city = ?", filter.City)
	}
	if filter.Category != "" {
		base = base.Where("category = ?", filter.Category)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal("failed to count places", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	var records []placeRecord
	if err := base.Session(&gorm.Session{}).
		Order("created_at DESC").
		Offset(offset).Limit(filter.Limit).
		Find(&records).Error; err != nil {
		return nil, 0, apperror.Internal("failed to fetch places", err)
	}

	places := make([]entity.Place, len(records))
	for i, rec := range records {
		places[i] = toPlace(rec)
	}
	return places, total, nil
}
