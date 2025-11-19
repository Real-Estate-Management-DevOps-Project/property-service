package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateUnitRequest struct {
	UnitNumber  string   `json:"unit_number" validate:"required"`
	Floor       *int     `json:"floor"`
	SizeSqft    *float64 `json:"size_sqft" validate:"omitempty,gt=0"`
	SizeSqm     *float64 `json:"size_sqm" validate:"omitempty,gt=0"`
	Bedrooms    *int     `json:"bedrooms" validate:"omitempty,gte=0"`
	Bathrooms   *int     `json:"bathrooms" validate:"omitempty,gte=0"`
	Price       *float64 `json:"price" validate:"omitempty,gt=0"`
	RentPrice   *float64 `json:"rent_price" validate:"omitempty,gt=0"`
	IsFurnished bool     `json:"is_furnished"`
	HasBalcony  bool     `json:"has_balcony"`
}

type UpdateUnitRequest struct {
	UnitNumber  *string  `json:"unit_number"`
	Floor       *int     `json:"floor"`
	Status      *string  `json:"status" validate:"omitempty,oneof=available rented sold reserved"`
	SizeSqft    *float64 `json:"size_sqft" validate:"omitempty,gt=0"`
	SizeSqm     *float64 `json:"size_sqm" validate:"omitempty,gt=0"`
	Bedrooms    *int     `json:"bedrooms" validate:"omitempty,gte=0"`
	Bathrooms   *int     `json:"bathrooms" validate:"omitempty,gte=0"`
	Price       *float64 `json:"price" validate:"omitempty,gt=0"`
	RentPrice   *float64 `json:"rent_price" validate:"omitempty,gt=0"`
	IsFurnished *bool    `json:"is_furnished"`
	HasBalcony  *bool    `json:"has_balcony"`
}

type AssignTenantRequest struct {
	TenantID   uuid.UUID `json:"tenant_id" validate:"required"`
	LeaseStart time.Time `json:"lease_start" validate:"required"`
	LeaseEnd   time.Time `json:"lease_end" validate:"required,gtfield=LeaseStart"`
}
