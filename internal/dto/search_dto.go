package dto

import "property-service/internal/models"

type PropertySearchRequest struct {
	Query        string                  `json:"query"`
	PropertyType models.PropertyType     `json:"property_type"`
	Category     models.PropertyCategory `json:"category"`
	Status       models.PropertyStatus   `json:"status"`

	City    string `json:"city"`
	State   string `json:"state"`
	Country string `json:"country"`

	MinPrice     *float64 `json:"min_price"`
	MaxPrice     *float64 `json:"max_price"`
	MinSize      *float64 `json:"min_size"`
	MaxSize      *float64 `json:"max_size"`
	MinBedrooms  *int     `json:"min_bedrooms"`
	MaxBedrooms  *int     `json:"max_bedrooms"`
	MinBathrooms *int     `json:"min_bathrooms"`

	IsFurnished *bool `json:"is_furnished"`
	HasElevator *bool `json:"has_elevator"`
	PetFriendly *bool `json:"pet_friendly"`

	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Radius    *float64 `json:"radius"` // in km

	SortBy    string `json:"sort_by"`    // price, size, created_at
	SortOrder string `json:"sort_order"` // asc, desc

	Page  int `json:"page"`
	Limit int `json:"limit"`
}

type PaginationResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}

type BulkImportRequest struct {
	Properties []CreatePropertyRequest `json:"properties" validate:"required,dive"`
}
