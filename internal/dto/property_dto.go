package dto

import (
	"property-service/internal/models"

	"github.com/google/uuid"
)

type CreatePropertyRequest struct {
	Title        string                  `json:"title" validate:"required,min=3,max=255"`
	Description  string                  `json:"description"`
	PropertyType models.PropertyType     `json:"property_type" validate:"required,oneof=building apartment land parking commercial"`
	Category     models.PropertyCategory `json:"category" validate:"required,oneof=residential commercial industrial land"`

	Address   string   `json:"address" validate:"required"`
	City      string   `json:"city" validate:"required"`
	State     string   `json:"state"`
	Country   string   `json:"country" validate:"required"`
	ZipCode   string   `json:"zip_code"`
	Latitude  *float64 `json:"latitude" validate:"omitempty,latitude"`
	Longitude *float64 `json:"longitude" validate:"omitempty,longitude"`

	SizeSqft     *float64 `json:"size_sqft" validate:"omitempty,gt=0"`
	SizeSqm      *float64 `json:"size_sqm" validate:"omitempty,gt=0"`
	Bedrooms     *int     `json:"bedrooms" validate:"omitempty,gte=0"`
	Bathrooms    *int     `json:"bathrooms" validate:"omitempty,gte=0"`
	Floors       *int     `json:"floors" validate:"omitempty,gt=0"`
	YearBuilt    *int     `json:"year_built" validate:"omitempty,gte=1800,lte=2100"`
	ParkingSpots *int     `json:"parking_spots" validate:"omitempty,gte=0"`

	Price    *float64 `json:"price" validate:"omitempty,gt=0"`
	Currency string   `json:"currency" validate:"omitempty,len=3"`

	IsFurnished bool `json:"is_furnished"`
	HasElevator bool `json:"has_elevator"`
	PetFriendly bool `json:"pet_friendly"`
	TotalUnits  *int `json:"total_units" validate:"omitempty,gt=0"`

	AmenityIDs []uuid.UUID `json:"amenity_ids"`
}

type UpdatePropertyRequest struct {
	Title       *string `json:"title" validate:"omitempty,min=3,max=255"`
	Description *string `json:"description"`
	Status      *string `json:"status" validate:"omitempty,oneof=active under_maintenance sold vacant occupied inactive"`

	Address   *string  `json:"address"`
	City      *string  `json:"city"`
	State     *string  `json:"state"`
	Country   *string  `json:"country"`
	ZipCode   *string  `json:"zip_code"`
	Latitude  *float64 `json:"latitude" validate:"omitempty,latitude"`
	Longitude *float64 `json:"longitude" validate:"omitempty,longitude"`

	SizeSqft     *float64 `json:"size_sqft" validate:"omitempty,gt=0"`
	SizeSqm      *float64 `json:"size_sqm" validate:"omitempty,gt=0"`
	Bedrooms     *int     `json:"bedrooms" validate:"omitempty,gte=0"`
	Bathrooms    *int     `json:"bathrooms" validate:"omitempty,gte=0"`
	Floors       *int     `json:"floors" validate:"omitempty,gt=0"`
	YearBuilt    *int     `json:"year_built" validate:"omitempty,gte=1800,lte=2100"`
	ParkingSpots *int     `json:"parking_spots" validate:"omitempty,gte=0"`

	Price    *float64 `json:"price" validate:"omitempty,gt=0"`
	Currency *string  `json:"currency" validate:"omitempty,len=3"`

	IsFurnished *bool `json:"is_furnished"`
	HasElevator *bool `json:"has_elevator"`
	PetFriendly *bool `json:"pet_friendly"`
}

type AddMediaRequest struct {
	Type         string `json:"type" validate:"required,oneof=image video 360"`
	URL          string `json:"url" validate:"required,url"`
	ThumbnailURL string `json:"thumbnail_url" validate:"omitempty,url"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	IsPrimary    bool   `json:"is_primary"`
}

type AddDocumentRequest struct {
	Type     string `json:"type" validate:"required,oneof=title_deed floor_plan blueprint certificate contract other"`
	Title    string `json:"title" validate:"required"`
	URL      string `json:"url" validate:"required,url"`
	FileName string `json:"file_name"`
}
