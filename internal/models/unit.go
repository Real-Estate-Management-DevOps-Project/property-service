package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UnitStatus string

const (
	UnitStatusAvailable UnitStatus = "available"
	UnitStatusRented    UnitStatus = "rented"
	UnitStatusSold      UnitStatus = "sold"
	UnitStatusReserved  UnitStatus = "reserved"
)

type Unit struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	PropertyID uuid.UUID `gorm:"type:uuid;not null;index" json:"property_id"`

	// Unit Info
	UnitNumber string     `gorm:"size:50;not null" json:"unit_number"`
	Floor      *int       `json:"floor"`
	Status     UnitStatus `gorm:"type:varchar(50);default:'available'" json:"status"`

	// Details
	SizeSqft  *float64 `json:"size_sqft"`
	SizeSqm   *float64 `json:"size_sqm"`
	Bedrooms  *int     `json:"bedrooms"`
	Bathrooms *int     `json:"bathrooms"`

	// Pricing
	Price     *float64 `json:"price"`
	RentPrice *float64 `json:"rent_price"`
	Currency  string   `gorm:"size:3;default:'USD'" json:"currency"`

	// Features
	IsFurnished bool `gorm:"default:false" json:"is_furnished"`
	HasBalcony  bool `gorm:"default:false" json:"has_balcony"`

	// Tenant Info
	TenantID   *uuid.UUID `gorm:"type:uuid" json:"tenant_id,omitempty"`
	LeaseStart *time.Time `json:"lease_start,omitempty"`
	LeaseEnd   *time.Time `json:"lease_end,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Property Property `gorm:"foreignKey:PropertyID" json:"property,omitempty"`
	Media    []Media  `gorm:"foreignKey:UnitID;constraint:OnDelete:CASCADE" json:"media,omitempty"`
}

func (Unit) TableName() string {
	return "units"
}
