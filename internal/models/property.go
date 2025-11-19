package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PropertyType string
type PropertyCategory string
type PropertyStatus string

const (
	PropertyTypeBuilding   PropertyType = "building"
	PropertyTypeApartment  PropertyType = "apartment"
	PropertyTypeLand       PropertyType = "land"
	PropertyTypeParking    PropertyType = "parking"
	PropertyTypeCommercial PropertyType = "commercial"
)

const (
	CategoryResidential PropertyCategory = "residential"
	CategoryCommercial  PropertyCategory = "commercial"
	CategoryIndustrial  PropertyCategory = "industrial"
	CategoryLand        PropertyCategory = "land"
)

const (
	StatusActive           PropertyStatus = "active"
	StatusUnderMaintenance PropertyStatus = "under_maintenance"
	StatusSold             PropertyStatus = "sold"
	StatusVacant           PropertyStatus = "vacant"
	StatusOccupied         PropertyStatus = "occupied"
	StatusInactive         PropertyStatus = "inactive"
)

type Property struct {
	ID      uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	OwnerID uuid.UUID `gorm:"type:uuid;not null;index" json:"owner_id"`

	// Basic Info
	Title        string           `gorm:"size:255;not null" json:"title"`
	Description  string           `gorm:"type:text" json:"description"`
	PropertyType PropertyType     `gorm:"type:varchar(50);not null" json:"property_type"`
	Category     PropertyCategory `gorm:"type:varchar(50);not null" json:"category"`
	Status       PropertyStatus   `gorm:"type:varchar(50);default:'active'" json:"status"`

	// Location
	Address   string   `gorm:"size:500" json:"address"`
	City      string   `gorm:"size:100" json:"city"`
	State     string   `gorm:"size:100" json:"state"`
	Country   string   `gorm:"size:100" json:"country"`
	ZipCode   string   `gorm:"size:20" json:"zip_code"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`

	// Property Details
	SizeSqft     *float64 `json:"size_sqft"`
	SizeSqm      *float64 `json:"size_sqm"`
	Bedrooms     *int     `json:"bedrooms"`
	Bathrooms    *int     `json:"bathrooms"`
	Floors       *int     `json:"floors"`
	YearBuilt    *int     `json:"year_built"`
	ParkingSpots *int     `json:"parking_spots"`

	// Pricing
	Price        *float64 `json:"price"`
	Currency     string   `gorm:"size:3;default:'USD'" json:"currency"`
	PricePerSqft *float64 `json:"price_per_sqft"`

	// Additional Info
	IsFurnished bool `gorm:"default:false" json:"is_furnished"`
	HasElevator bool `gorm:"default:false" json:"has_elevator"`
	PetFriendly bool `gorm:"default:false" json:"pet_friendly"`
	TotalUnits  *int `json:"total_units"` // For buildings

	// Metadata
	ViewCount     int `gorm:"default:0" json:"view_count"`
	FavoriteCount int `gorm:"default:0" json:"favorite_count"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Units     []Unit            `gorm:"foreignKey:PropertyID;constraint:OnDelete:CASCADE" json:"units,omitempty"`
	Amenities []PropertyAmenity `gorm:"foreignKey:PropertyID;constraint:OnDelete:CASCADE" json:"amenities,omitempty"`
	Media     []Media           `gorm:"foreignKey:PropertyID;constraint:OnDelete:CASCADE" json:"media,omitempty"`
	Documents []Document        `gorm:"foreignKey:PropertyID;constraint:OnDelete:CASCADE" json:"documents,omitempty"`
}

func (Property) TableName() string {
	return "properties"
}
