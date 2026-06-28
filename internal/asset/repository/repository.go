package repository

import (
	"context"

	"github.com/yourusername/go-boilerplate/internal/asset/entity"
)

type AssetRepository interface {
	Create(ctx context.Context, params entity.CreateAssetParams) (*entity.Asset, error)
	GetByID(ctx context.Context, id string) (*entity.Asset, error)
	GetByIDs(ctx context.Context, ids []string) ([]entity.Asset, error)
	GetByPlaceID(ctx context.Context, placeID string) ([]entity.Asset, error)
	GetByCheckinID(ctx context.Context, checkinID string) ([]entity.Asset, error)
	GetByPlaceIDs(ctx context.Context, placeIDs []string) ([]entity.Asset, error)
	SoftDelete(ctx context.Context, id, uploadedBy string) (int64, error)
	SetPrimary(ctx context.Context, placeID, assetID string) error
}
