package repository

import (
	"context"

	"github.com/yourusername/go-boilerplate/internal/place/entity"
)

type PlaceRepository interface {
	Create(ctx context.Context, input entity.CreatePlaceInput) (*entity.Place, error)
	FindByID(ctx context.Context, id string) (*entity.Place, error)
	FindBySlug(ctx context.Context, slug string) (*entity.Place, error)
	FindAll(ctx context.Context, filter entity.ListPlacesFilter) ([]entity.Place, int64, error)
}
