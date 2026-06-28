package entity

import "time"

type Place struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Category      string    `json:"category"`
	Description   *string   `json:"description,omitempty"`
	Address       string    `json:"address"`
	City          string    `json:"city"`
	Province      *string   `json:"province,omitempty"`
	Lat           float64   `json:"lat"`
	Lng           float64   `json:"lng"`
	AvgRating     float64   `json:"avg_rating"`
	TotalCheckins int       `json:"total_checkins"`
	IsVerified    bool      `json:"is_verified"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreatePlaceInput struct {
	Name        string
	Slug        string
	Category    string
	Description *string
	Address     string
	City        string
	Province    *string
	Lat         float64
	Lng         float64
	CreatedBy   string
}

type ListPlacesFilter struct {
	Page     int
	Limit    int
	City     string
	Category string
}
