package models

import (
	"testing"

	"github.com/google/uuid"
)

func TestPropertyTypeConstants(t *testing.T) {
	tests := []struct {
		name         string
		propertyType PropertyType
		want         string
	}{
		{"building type", PropertyTypeBuilding, "building"},
		{"apartment type", PropertyTypeApartment, "apartment"},
		{"land type", PropertyTypeLand, "land"},
		{"parking type", PropertyTypeParking, "parking"},
		{"commercial type", PropertyTypeCommercial, "commercial"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.propertyType) != tt.want {
				t.Errorf("PropertyType = %v, want %v", tt.propertyType, tt.want)
			}
		})
	}
}

func TestPropertyCategoryConstants(t *testing.T) {
	tests := []struct {
		name     string
		category PropertyCategory
		want     string
	}{
		{"residential category", CategoryResidential, "residential"},
		{"commercial category", CategoryCommercial, "commercial"},
		{"industrial category", CategoryIndustrial, "industrial"},
		{"land category", CategoryLand, "land"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.category) != tt.want {
				t.Errorf("PropertyCategory = %v, want %v", tt.category, tt.want)
			}
		})
	}
}

func TestPropertyStatusConstants(t *testing.T) {
	tests := []struct {
		name   string
		status PropertyStatus
		want   string
	}{
		{"active status", StatusActive, "active"},
		{"under maintenance status", StatusUnderMaintenance, "under_maintenance"},
		{"sold status", StatusSold, "sold"},
		{"vacant status", StatusVacant, "vacant"},
		{"occupied status", StatusOccupied, "occupied"},
		{"inactive status", StatusInactive, "inactive"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.want {
				t.Errorf("PropertyStatus = %v, want %v", tt.status, tt.want)
			}
		})
	}
}

func TestPropertyStructCreation(t *testing.T) {
	t.Run("creates property with required fields", func(t *testing.T) {
		ownerID := uuid.New()
		property := Property{
			OwnerID:      ownerID,
			Title:        "Beautiful Downtown Apartment",
			Description:  "Modern apartment in the heart of the city",
			PropertyType: PropertyTypeApartment,
			Category:     CategoryResidential,
			Status:       StatusActive,
			Address:      "123 Main St",
			City:         "San Francisco",
			State:        "CA",
			Country:      "USA",
			ZipCode:      "94102",
			Currency:     "USD",
		}

		if property.Title != "Beautiful Downtown Apartment" {
			t.Errorf("Title = %v, want 'Beautiful Downtown Apartment'", property.Title)
		}
		if property.PropertyType != PropertyTypeApartment {
			t.Errorf("PropertyType = %v, want %v", property.PropertyType, PropertyTypeApartment)
		}
		if property.Status != StatusActive {
			t.Errorf("Status = %v, want %v", property.Status, StatusActive)
		}
	})

	t.Run("creates property with optional fields", func(t *testing.T) {
		bedrooms := 3
		bathrooms := 2
		sizeSqft := 1500.0
		price := 500000.0

		property := Property{
			Title:     "Spacious Family Home",
			Bedrooms:  &bedrooms,
			Bathrooms: &bathrooms,
			SizeSqft:  &sizeSqft,
			Price:     &price,
		}

		if *property.Bedrooms != 3 {
			t.Errorf("Bedrooms = %v, want 3", *property.Bedrooms)
		}
		if *property.Price != 500000.0 {
			t.Errorf("Price = %v, want 500000.0", *property.Price)
		}
	})
}

func TestPropertyLocationData(t *testing.T) {
	t.Run("stores location with coordinates", func(t *testing.T) {
		lat := 37.7749
		lon := -122.4194

		property := Property{
			Title:     "Property with GPS",
			Address:   "456 Market St",
			City:      "San Francisco",
			Latitude:  &lat,
			Longitude: &lon,
		}

		if *property.Latitude != 37.7749 {
			t.Errorf("Latitude = %v, want 37.7749", *property.Latitude)
		}
		if *property.Longitude != -122.4194 {
			t.Errorf("Longitude = %v, want -122.4194", *property.Longitude)
		}
	})
}

func TestPropertyFeatures(t *testing.T) {
	t.Run("property with amenities", func(t *testing.T) {
		property := Property{
			Title:       "Luxury Condo",
			IsFurnished: true,
			HasElevator: true,
			PetFriendly: true,
		}

		if !property.IsFurnished {
			t.Error("IsFurnished should be true")
		}
		if !property.HasElevator {
			t.Error("HasElevator should be true")
		}
		if !property.PetFriendly {
			t.Error("PetFriendly should be true")
		}
	})

	t.Run("property without amenities", func(t *testing.T) {
		property := Property{
			Title:       "Basic Apartment",
			IsFurnished: false,
			HasElevator: false,
			PetFriendly: false,
		}

		if property.IsFurnished {
			t.Error("IsFurnished should be false")
		}
		if property.HasElevator {
			t.Error("HasElevator should be false")
		}
		if property.PetFriendly {
			t.Error("PetFriendly should be false")
		}
	})
}

func TestPropertyMetrics(t *testing.T) {
	t.Run("calculates price per square foot", func(t *testing.T) {
		sizeSqft := 2000.0
		price := 600000.0

		property := Property{
			Title:    "Investment Property",
			SizeSqft: &sizeSqft,
			Price:    &price,
		}

		pricePerSqft := *property.Price / *property.SizeSqft
		expectedPricePerSqft := 300.0
		if pricePerSqft != expectedPricePerSqft {
			t.Errorf("Calculated price per sqft = %v, want %v", pricePerSqft, expectedPricePerSqft)
		}
	})

	t.Run("tracks view and favorite counts", func(t *testing.T) {
		property := Property{
			Title:         "Popular Property",
			ViewCount:     100,
			FavoriteCount: 25,
		}

		if property.ViewCount != 100 {
			t.Errorf("ViewCount = %v, want 100", property.ViewCount)
		}
		if property.FavoriteCount != 25 {
			t.Errorf("FavoriteCount = %v, want 25", property.FavoriteCount)
		}
	})
}

func TestPropertySizeConversion(t *testing.T) {
	t.Run("converts square feet to square meters", func(t *testing.T) {
		sizeSqft := 1000.0

		property := Property{
			Title:    "Size Conversion Test",
			SizeSqft: &sizeSqft,
		}

		// 1 sqft = 0.092903 sqm
		sizeSqm := *property.SizeSqft * 0.092903

		expectedSizeSqm := 92.903
		if sizeSqm < expectedSizeSqm-0.01 || sizeSqm > expectedSizeSqm+0.01 {
			t.Errorf("Calculated size in sqm = %v, want approximately %v", sizeSqm, expectedSizeSqm)
		}
	})
}
