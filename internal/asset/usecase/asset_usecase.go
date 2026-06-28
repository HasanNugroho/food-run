package usecase

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/go-boilerplate/internal/asset/entity"
	"github.com/yourusername/go-boilerplate/internal/asset/repository"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/shared/storage/r2"
)

const (
	presignTTL  = time.Hour
	MaxFileSize = 5 * 1024 * 1024 // 5 MB
)

var allowedMimeTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// AssetUsecase is the public interface consumed by handlers and other usecases.
type AssetUsecase interface {
	UploadForPlace(ctx context.Context, params UploadParams) (*entity.MinimalAsset, error)
	UploadForCheckin(ctx context.Context, params UploadParams) (*entity.MinimalAsset, error)
	Delete(ctx context.Context, assetID, uploaderID string) error
	GetByIDs(ctx context.Context, ids []string) ([]entity.MinimalAsset, error)
	// ResolveAssets batch-hydrates asset IDs embedded in map items — one DB round-trip.
	// N+1 is forbidden: all IDs across all items and all mappings are fetched in a single query.
	ResolveAssets(ctx context.Context, items []map[string]any, mappings []entity.AssetFieldMapping) error
	// ResolveForPlaces is a list-optimised variant: fetches all assets for multiple places
	// in one query, groups them, and populates the "assets" key in each item.
	// items must contain an "id" key holding the place ID string.
	ResolveForPlaces(ctx context.Context, items []map[string]any) error
}

// UploadParams carries everything the upload flow needs.
type UploadParams struct {
	Body      io.Reader
	Size      int64
	MimeType  string
	FileName  string
	PlaceID   *string // exactly one of PlaceID / CheckinID must be set
	CheckinID *string
	UploaderID string
	IsPublic  bool
	IsPrimary bool
}

type assetUsecase struct {
	repo repository.AssetRepository
	r2   *r2.Client
}

func NewAssetUsecase(repo repository.AssetRepository, r2Client *r2.Client) AssetUsecase {
	return &assetUsecase{repo: repo, r2: r2Client}
}

// ValidateMime returns an error if the MIME type is not allowed.
func ValidateMime(mime string) error {
	if !allowedMimeTypes[mime] {
		return apperror.Validation("only jpeg, png, webp images are allowed")
	}
	return nil
}

func (u *assetUsecase) UploadForPlace(ctx context.Context, params UploadParams) (*entity.MinimalAsset, error) {
	if params.PlaceID == nil {
		return nil, apperror.Validation("place_id is required")
	}
	ext := strings.ToLower(filepath.Ext(params.FileName))
	params.FileName = filepath.Base(params.FileName)
	r2Key := fmt.Sprintf("assets/places/%s/%s%s", *params.PlaceID, uuid.New().String(), ext)
	return u.upload(ctx, r2Key, params)
}

func (u *assetUsecase) UploadForCheckin(ctx context.Context, params UploadParams) (*entity.MinimalAsset, error) {
	if params.CheckinID == nil {
		return nil, apperror.Validation("checkin_id is required")
	}
	ext := strings.ToLower(filepath.Ext(params.FileName))
	params.FileName = filepath.Base(params.FileName)
	r2Key := fmt.Sprintf("assets/checkins/%s/%s%s", *params.CheckinID, uuid.New().String(), ext)
	return u.upload(ctx, r2Key, params)
}

func (u *assetUsecase) upload(ctx context.Context, r2Key string, params UploadParams) (*entity.MinimalAsset, error) {
	// Buffer once so we can decode dimensions and then stream to R2
	buf, err := io.ReadAll(io.LimitReader(params.Body, MaxFileSize+1))
	if err != nil {
		return nil, apperror.Internal("failed to read file", err)
	}

	var width, height *int32
	if img, _, decErr := image.DecodeConfig(bytes.NewReader(buf)); decErr == nil {
		w, h := int32(img.Width), int32(img.Height)
		width, height = &w, &h
	}

	// 1. Upload to R2
	if err := u.r2.Upload(ctx, r2Key, bytes.NewReader(buf), params.MimeType, params.Size); err != nil {
		return nil, err
	}

	var publicURL *string
	if params.IsPublic {
		s := u.r2.PublicURL(r2Key)
		publicURL = &s
	}

	// 2. Persist metadata — roll back R2 object on DB failure
	sizeBytes := int32(params.Size)
	asset, err := u.repo.Create(ctx, entity.CreateAssetParams{
		PlaceID:    params.PlaceID,
		CheckinID:  params.CheckinID,
		UploadedBy: params.UploaderID,
		Type:       entity.AssetTypeImage,
		R2Key:      r2Key,
		Bucket:     u.r2.Bucket(),
		IsPublic:   params.IsPublic,
		PublicURL:  publicURL,
		MimeType:   params.MimeType,
		SizeBytes:  sizeBytes,
		FileName:   params.FileName,
		Width:      width,
		Height:     height,
		IsPrimary:  params.IsPrimary,
		SortOrder:  0,
	})
	if err != nil {
		_ = u.r2.Delete(context.Background(), r2Key) // best-effort rollback
		return nil, fmt.Errorf("asset.upload db: %w", err)
	}

	return u.toMinimal(ctx, asset)
}

func (u *assetUsecase) Delete(ctx context.Context, assetID, uploaderID string) error {
	asset, err := u.repo.GetByID(ctx, assetID)
	if err != nil {
		return err
	}

	n, err := u.repo.SoftDelete(ctx, assetID, uploaderID)
	if err != nil {
		return err
	}
	if n == 0 {
		return apperror.Forbidden("not owner or asset already deleted")
	}

	// Best-effort R2 deletion; a sweep job handles stragglers
	_ = u.r2.Delete(context.Background(), asset.R2Key)
	return nil
}

// GetByIDs batch-fetches assets and resolves their URLs.
// Public assets: use stored public_url (no R2 call).
// Private assets: generate a fresh presigned URL (1 h TTL).
func (u *assetUsecase) GetByIDs(ctx context.Context, ids []string) ([]entity.MinimalAsset, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	// Deduplicate while preserving order
	seen := make(map[string]struct{}, len(ids))
	unique := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			unique = append(unique, id)
		}
	}

	assets, err := u.repo.GetByIDs(ctx, unique)
	if err != nil {
		return nil, err
	}

	// Build index for O(1) lookup, then return in input order
	index := make(map[string]entity.Asset, len(assets))
	for _, a := range assets {
		index[a.ID] = a
	}

	result := make([]entity.MinimalAsset, 0, len(ids))
	for _, id := range ids {
		a, ok := index[id]
		if !ok {
			continue
		}
		m, err := u.toMinimal(ctx, &a)
		if err != nil {
			return nil, err
		}
		result = append(result, *m)
	}
	return result, nil
}

// ResolveAssets hydrates asset IDs embedded in map items — ONE batch query for all IDs.
//
// Example:
//
//	items = []map[string]any{{"cover_asset_id": "uuid-1"}, {"cover_asset_id": "uuid-2"}}
//	mappings = []AssetFieldMapping{{SourceField: "cover_asset_id", TargetField: "cover_asset"}}
//	→ each item gains item["cover_asset"] = MinimalAsset{...}
func (u *assetUsecase) ResolveAssets(ctx context.Context, items []map[string]any, mappings []entity.AssetFieldMapping) error {
	if len(items) == 0 || len(mappings) == 0 {
		return nil
	}

	// Collect all IDs across every item and every mapping
	allIDs := make([]string, 0)
	for _, item := range items {
		for _, m := range mappings {
			if m.IsArray {
				if ids, ok := item[m.SourceField].([]string); ok {
					allIDs = append(allIDs, ids...)
				}
			} else {
				if id, ok := item[m.SourceField].(string); ok && id != "" {
					allIDs = append(allIDs, id)
				}
			}
		}
	}

	if len(allIDs) == 0 {
		return nil
	}

	// Single batch fetch + URL resolution
	resolved, err := u.GetByIDs(ctx, allIDs)
	if err != nil {
		return err
	}

	assetMap := make(map[string]entity.MinimalAsset, len(resolved))
	for _, a := range resolved {
		assetMap[a.ID] = a
	}

	// Hydrate each item in-place
	for _, item := range items {
		for _, m := range mappings {
			if m.IsArray {
				if ids, ok := item[m.SourceField].([]string); ok {
					out := make([]entity.MinimalAsset, 0, len(ids))
					for _, id := range ids {
						if a, ok := assetMap[id]; ok {
							out = append(out, a)
						}
					}
					item[m.TargetField] = out
				}
			} else {
				if id, ok := item[m.SourceField].(string); ok && id != "" {
					if a, ok := assetMap[id]; ok {
						item[m.TargetField] = a
					}
				}
			}
		}
	}
	return nil
}

// ResolveForPlaces fetches all assets for the given place items in a SINGLE query,
// groups them by place_id, and writes []MinimalAsset into item["assets"].
// Each item must have an "id" key containing the place ID string.
func (u *assetUsecase) ResolveForPlaces(ctx context.Context, items []map[string]any) error {
	if len(items) == 0 {
		return nil
	}

	placeIDs := make([]string, 0, len(items))
	for _, item := range items {
		if id, ok := item["id"].(string); ok && id != "" {
			placeIDs = append(placeIDs, id)
		}
	}
	if len(placeIDs) == 0 {
		return nil
	}

	// Single query for all places
	assets, err := u.repo.GetByPlaceIDs(ctx, placeIDs)
	if err != nil {
		return err
	}

	// Group raw assets by place_id and resolve URLs
	byPlace := make(map[string][]entity.MinimalAsset)
	for i := range assets {
		a := &assets[i]
		if a.PlaceID == nil {
			continue
		}
		m, err := u.toMinimal(ctx, a)
		if err != nil {
			return err
		}
		byPlace[*a.PlaceID] = append(byPlace[*a.PlaceID], *m)
	}

	for _, item := range items {
		id, _ := item["id"].(string)
		if list, ok := byPlace[id]; ok {
			item["assets"] = list
		} else {
			item["assets"] = []entity.MinimalAsset{}
		}
	}
	return nil
}

// toMinimal converts a domain Asset to the API-facing MinimalAsset, resolving the URL.
func (u *assetUsecase) toMinimal(ctx context.Context, a *entity.Asset) (*entity.MinimalAsset, error) {
	var url string
	if a.IsPublic && a.PublicURL != nil {
		url = *a.PublicURL // stored at upload time — no R2 call needed
	} else {
		var err error
		url, err = u.r2.PresignURL(ctx, a.R2Key, presignTTL)
		if err != nil {
			return nil, apperror.Internal("failed to presign asset URL", err)
		}
	}
	return &entity.MinimalAsset{
		ID:        a.ID,
		URL:       url,
		MimeType:  a.MimeType,
		Width:     a.Width,
		Height:    a.Height,
		IsPrimary: a.IsPrimary,
		SortOrder: a.SortOrder,
		IsPublic:  a.IsPublic,
	}, nil
}
