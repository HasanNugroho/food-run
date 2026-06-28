package entity

import "time"

type AssetType string

const (
	AssetTypeImage AssetType = "image"
	AssetTypeVideo AssetType = "video"
)

// Asset is the full domain entity (not exposed directly in API responses).
type Asset struct {
	ID          string
	PlaceID     *string
	CheckinID   *string
	UploadedBy  string
	Type        AssetType
	R2Key       string
	Bucket      string
	IsPublic    bool
	PublicURL   *string
	MimeType    string
	SizeBytes   int32
	FileName    string
	Width       *int32
	Height      *int32
	DurationS   *int32
	IsPrimary   bool
	SortOrder   int32
	CreatedAt   time.Time
	DeletedAt   *time.Time
}

// MinimalAsset is the hydrated asset returned to API consumers.
// URL is always populated — either public_url (public assets) or a fresh presigned URL (private assets).
type MinimalAsset struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	MimeType  string `json:"mime_type"`
	Width     *int32 `json:"width,omitempty"`
	Height    *int32 `json:"height,omitempty"`
	IsPrimary bool   `json:"is_primary"`
	SortOrder int32  `json:"sort_order"`
	IsPublic  bool   `json:"is_public"`
}

// CreateAssetParams holds everything needed to persist a new asset.
type CreateAssetParams struct {
	PlaceID    *string
	CheckinID  *string
	UploadedBy string
	Type       AssetType
	R2Key      string
	Bucket     string
	IsPublic   bool
	PublicURL  *string
	MimeType   string
	SizeBytes  int32
	FileName   string
	Width      *int32
	Height     *int32
	DurationS  *int32
	IsPrimary  bool
	SortOrder  int32
}

// AssetFieldMapping describes how to hydrate asset IDs embedded in a map item.
// Used by AssetService.ResolveAssets.
type AssetFieldMapping struct {
	SourceField string // key in the map holding asset ID(s)
	TargetField string // key to write the resolved MinimalAsset(s) into
	IsArray     bool   // true when source holds []string instead of string
}
