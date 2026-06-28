package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourusername/go-boilerplate/internal/asset/entity"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
)

type assetRecord struct {
	ID         string     `gorm:"column:id;primaryKey"`
	PlaceID    *string    `gorm:"column:place_id"`
	CheckinID  *string    `gorm:"column:checkin_id"`
	UploadedBy string     `gorm:"column:uploaded_by"`
	Type       string     `gorm:"column:type"`
	R2Key      string     `gorm:"column:r2_key"`
	Bucket     string     `gorm:"column:bucket"`
	IsPublic   bool       `gorm:"column:is_public"`
	PublicURL  *string    `gorm:"column:public_url"`
	MimeType   string     `gorm:"column:mime_type"`
	SizeBytes  int32      `gorm:"column:size_bytes"`
	FileName   string     `gorm:"column:file_name"`
	Width      *int32     `gorm:"column:width"`
	Height     *int32     `gorm:"column:height"`
	DurationS  *int32     `gorm:"column:duration_s"`
	IsPrimary  bool       `gorm:"column:is_primary"`
	SortOrder  int32      `gorm:"column:sort_order"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime"`
	DeletedAt  *time.Time `gorm:"column:deleted_at"`
}

func (assetRecord) TableName() string { return "assets" }

func toAsset(r assetRecord) entity.Asset {
	return entity.Asset{
		ID:         r.ID,
		PlaceID:    r.PlaceID,
		CheckinID:  r.CheckinID,
		UploadedBy: r.UploadedBy,
		Type:       entity.AssetType(r.Type),
		R2Key:      r.R2Key,
		Bucket:     r.Bucket,
		IsPublic:   r.IsPublic,
		PublicURL:  r.PublicURL,
		MimeType:   r.MimeType,
		SizeBytes:  r.SizeBytes,
		FileName:   r.FileName,
		Width:      r.Width,
		Height:     r.Height,
		DurationS:  r.DurationS,
		IsPrimary:  r.IsPrimary,
		SortOrder:  r.SortOrder,
		CreatedAt:  r.CreatedAt,
		DeletedAt:  r.DeletedAt,
	}
}

type gormAssetRepo struct {
	db *gorm.DB
}

func NewPostgresAssetRepository(db *gorm.DB) AssetRepository {
	return &gormAssetRepo{db: db}
}

func (r *gormAssetRepo) Create(ctx context.Context, params entity.CreateAssetParams) (*entity.Asset, error) {
	rec := assetRecord{
		ID:         uuid.New().String(),
		PlaceID:    params.PlaceID,
		CheckinID:  params.CheckinID,
		UploadedBy: params.UploadedBy,
		Type:       string(params.Type),
		R2Key:      params.R2Key,
		Bucket:     params.Bucket,
		IsPublic:   params.IsPublic,
		PublicURL:  params.PublicURL,
		MimeType:   params.MimeType,
		SizeBytes:  params.SizeBytes,
		FileName:   params.FileName,
		Width:      params.Width,
		Height:     params.Height,
		DurationS:  params.DurationS,
		IsPrimary:  params.IsPrimary,
		SortOrder:  params.SortOrder,
	}
	if err := r.db.WithContext(ctx).Create(&rec).Error; err != nil {
		return nil, apperror.Internal("failed to create asset", err)
	}
	a := toAsset(rec)
	return &a, nil
}

func (r *gormAssetRepo) GetByID(ctx context.Context, id string) (*entity.Asset, error) {
	var rec assetRecord
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&rec).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("asset")
		}
		return nil, apperror.Internal("failed to fetch asset", err)
	}
	a := toAsset(rec)
	return &a, nil
}

func (r *gormAssetRepo) GetByIDs(ctx context.Context, ids []string) ([]entity.Asset, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var records []assetRecord
	if err := r.db.WithContext(ctx).
		Where("id IN ? AND deleted_at IS NULL", ids).
		Find(&records).Error; err != nil {
		return nil, apperror.Internal("failed to fetch assets by ids", err)
	}
	assets := make([]entity.Asset, len(records))
	for i, rec := range records {
		assets[i] = toAsset(rec)
	}
	return assets, nil
}

func (r *gormAssetRepo) GetByPlaceID(ctx context.Context, placeID string) ([]entity.Asset, error) {
	var records []assetRecord
	if err := r.db.WithContext(ctx).
		Where("place_id = ? AND deleted_at IS NULL", placeID).
		Order("is_primary DESC, sort_order ASC, created_at ASC").
		Find(&records).Error; err != nil {
		return nil, apperror.Internal("failed to fetch assets for place", err)
	}
	assets := make([]entity.Asset, len(records))
	for i, rec := range records {
		assets[i] = toAsset(rec)
	}
	return assets, nil
}

func (r *gormAssetRepo) GetByCheckinID(ctx context.Context, checkinID string) ([]entity.Asset, error) {
	var records []assetRecord
	if err := r.db.WithContext(ctx).
		Where("checkin_id = ? AND deleted_at IS NULL", checkinID).
		Order("is_primary DESC, sort_order ASC, created_at ASC").
		Find(&records).Error; err != nil {
		return nil, apperror.Internal("failed to fetch assets for checkin", err)
	}
	assets := make([]entity.Asset, len(records))
	for i, rec := range records {
		assets[i] = toAsset(rec)
	}
	return assets, nil
}

// GetByPlaceIDs fetches all non-deleted assets for multiple places in a single query.
// Used by list endpoints to avoid N+1 — one call for all places, not one per place.
func (r *gormAssetRepo) GetByPlaceIDs(ctx context.Context, placeIDs []string) ([]entity.Asset, error) {
	if len(placeIDs) == 0 {
		return nil, nil
	}
	var records []assetRecord
	if err := r.db.WithContext(ctx).
		Where("place_id IN ? AND deleted_at IS NULL", placeIDs).
		Order("is_primary DESC, sort_order ASC, created_at ASC").
		Find(&records).Error; err != nil {
		return nil, apperror.Internal("failed to batch fetch place assets", err)
	}
	assets := make([]entity.Asset, len(records))
	for i, rec := range records {
		assets[i] = toAsset(rec)
	}
	return assets, nil
}

func (r *gormAssetRepo) SoftDelete(ctx context.Context, id, uploadedBy string) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&assetRecord{}).
		Where("id = ? AND uploaded_by = ? AND deleted_at IS NULL", id, uploadedBy).
		Update("deleted_at", gorm.Expr("NOW()"))
	if result.Error != nil {
		return 0, apperror.Internal("failed to delete asset", result.Error)
	}
	return result.RowsAffected, nil
}

// SetPrimary atomically clears all primaries for a place then marks the target.
func (r *gormAssetRepo) SetPrimary(ctx context.Context, placeID, assetID string) error {
	return r.db.WithContext(ctx).Exec(`
		WITH unset AS (
			UPDATE assets SET is_primary = FALSE
			WHERE place_id = ? AND deleted_at IS NULL
		)
		UPDATE assets SET is_primary = TRUE
		WHERE id = ? AND place_id = ?
	`, placeID, assetID, placeID).Error
}
