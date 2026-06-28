package usecase

import (
	"context"
	"math"

	"github.com/yourusername/go-boilerplate/internal/asset/entity"
	assetusecase "github.com/yourusername/go-boilerplate/internal/asset/usecase"
	"github.com/yourusername/go-boilerplate/internal/place/repository"
	placeentity "github.com/yourusername/go-boilerplate/internal/place/entity"
	"github.com/yourusername/go-boilerplate/internal/shared/response"
)

type PlaceUsecase interface {
	GetPlaceDetail(ctx context.Context, placeID string) (map[string]any, error)
	ListPlaces(ctx context.Context, filter placeentity.ListPlacesFilter) ([]map[string]any, response.Meta, error)
	Create(ctx context.Context, input placeentity.CreatePlaceInput) (*placeentity.Place, error)
}

type placeUsecase struct {
	repo        repository.PlaceRepository
	assetUsecase assetusecase.AssetUsecase
}

func NewPlaceUsecase(repo repository.PlaceRepository, assetUC assetusecase.AssetUsecase) PlaceUsecase {
	return &placeUsecase{repo: repo, assetUsecase: assetUC}
}

// GetPlaceDetail returns a single place with its assets hydrated.
// Assets are fetched in one batch (GetByPlaceIDs via ResolveForPlaces).
func (u *placeUsecase) GetPlaceDetail(ctx context.Context, placeID string) (map[string]any, error) {
	place, err := u.repo.FindByID(ctx, placeID)
	if err != nil {
		return nil, err
	}

	item := placeToMap(place)
	items := []map[string]any{item}

	// ResolveForPlaces performs ONE query for all places in the slice.
	// For a single place this is still one query — not N+1.
	if err := u.assetUsecase.ResolveForPlaces(ctx, items); err != nil {
		return nil, err
	}

	return items[0], nil
}

// ListPlaces returns paginated places with all assets batch-hydrated.
// Total queries: 1 (count) + 1 (places) + 1 (assets for all places) = 3 — never N+1.
func (u *placeUsecase) ListPlaces(ctx context.Context, filter placeentity.ListPlacesFilter) ([]map[string]any, response.Meta, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 10
	}

	places, total, err := u.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, response.Meta{}, err
	}

	items := make([]map[string]any, len(places))
	for i, p := range places {
		items[i] = placeToMap(&p)
	}

	// One query for all assets across all returned places — ResolveForPlaces
	// collects all place IDs and calls GetByPlaceIDs once.
	if err := u.assetUsecase.ResolveForPlaces(ctx, items); err != nil {
		return nil, response.Meta{}, err
	}

	meta := response.Meta{
		Page:      filter.Page,
		Limit:     filter.Limit,
		Total:     total,
		TotalPage: int(math.Ceil(float64(total) / float64(filter.Limit))),
	}
	return items, meta, nil
}

func (u *placeUsecase) Create(ctx context.Context, input placeentity.CreatePlaceInput) (*placeentity.Place, error) {
	return u.repo.Create(ctx, input)
}

func placeToMap(p *placeentity.Place) map[string]any {
	m := map[string]any{
		"id":             p.ID,
		"name":           p.Name,
		"slug":           p.Slug,
		"category":       p.Category,
		"address":        p.Address,
		"city":           p.City,
		"lat":            p.Lat,
		"lng":            p.Lng,
		"avg_rating":     p.AvgRating,
		"total_checkins": p.TotalCheckins,
		"is_verified":    p.IsVerified,
		"created_at":     p.CreatedAt,
		// assets populated by ResolveForPlaces
		"assets": []entity.MinimalAsset{},
	}
	if p.Description != nil {
		m["description"] = *p.Description
	}
	if p.Province != nil {
		m["province"] = *p.Province
	}
	return m
}
