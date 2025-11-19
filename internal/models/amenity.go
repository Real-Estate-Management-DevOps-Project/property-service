package models

import (
	"time"

	"github.com/google/uuid"
)

type Amenity struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"size:100;uniqueIndex;not null" json:"name"`
	Category    string    `gorm:"size:50" json:"category"`
	Icon        string    `gorm:"size:50" json:"icon"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Amenity) TableName() string {
	return "amenities"
}

type PropertyAmenity struct {
	PropertyID uuid.UUID `gorm:"type:uuid;primaryKey" json:"property_id"`
	AmenityID  uuid.UUID `gorm:"type:uuid;primaryKey" json:"amenity_id"`
	Quantity   *int      `json:"quantity"`
	Notes      string    `gorm:"type:text" json:"notes"`
	CreatedAt  time.Time `json:"created_at"`

	Property Property `gorm:"foreignKey:PropertyID" json:"-"`
	Amenity  Amenity  `gorm:"foreignKey:AmenityID" json:"amenity"`
}

func (PropertyAmenity) TableName() string {
	return "property_amenities"
}
