package repository

import (
	"fmt"
	"property-service/internal/dto"
	"property-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PropertyRepository struct {
	db *gorm.DB
}

func NewPropertyRepository(db *gorm.DB) *PropertyRepository {
	return &PropertyRepository{db: db}
}

func (r *PropertyRepository) Create(property *models.Property) error {
	return r.db.Create(property).Error
}

func (r *PropertyRepository) FindByID(id uuid.UUID) (*models.Property, error) {
	var property models.Property
	err := r.db.Preload("Units").
		Preload("Amenities.Amenity").
		Preload("Media").
		Preload("Documents").
		First(&property, id).Error
	return &property, err
}

func (r *PropertyRepository) FindByOwnerID(ownerID uuid.UUID, limit, offset int) ([]models.Property, int64, error) {
	var properties []models.Property
	var total int64

	db := r.db.Model(&models.Property{}).Where("owner_id = ?", ownerID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Preload("Media", "is_primary = ?", true).
		Limit(limit).Offset(offset).
		Order("created_at DESC").
		Find(&properties).Error

	return properties, total, err
}

func (r *PropertyRepository) Update(property *models.Property) error {
	return r.db.Save(property).Error
}

func (r *PropertyRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Property{}, id).Error
}

func (r *PropertyRepository) SoftDelete(id uuid.UUID) error {
	return r.db.Model(&models.Property{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *PropertyRepository) Search(req *dto.PropertySearchRequest) ([]models.Property, int64, error) {
	var properties []models.Property
	var total int64

	query := r.db.Model(&models.Property{})

	// Text search
	if req.Query != "" {
		searchPattern := "%" + req.Query + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ? OR address ILIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	// Filters
	if req.PropertyType != "" {
		query = query.Where("property_type = ?", req.PropertyType)
	}
	if req.Category != "" {
		query = query.Where("category = ?", req.Category)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	// Location filters
	if req.City != "" {
		query = query.Where("city ILIKE ?", "%"+req.City+"%")
	}
	if req.State != "" {
		query = query.Where("state ILIKE ?", "%"+req.State+"%")
	}
	if req.Country != "" {
		query = query.Where("country ILIKE ?", "%"+req.Country+"%")
	}

	// Price range
	if req.MinPrice != nil {
		query = query.Where("price >= ?", *req.MinPrice)
	}
	if req.MaxPrice != nil {
		query = query.Where("price <= ?", *req.MaxPrice)
	}

	// Size range
	if req.MinSize != nil {
		query = query.Where("size_sqft >= ?", *req.MinSize)
	}
	if req.MaxSize != nil {
		query = query.Where("size_sqft <= ?", *req.MaxSize)
	}

	// Room filters
	if req.MinBedrooms != nil {
		query = query.Where("bedrooms >= ?", *req.MinBedrooms)
	}
	if req.MaxBedrooms != nil {
		query = query.Where("bedrooms <= ?", *req.MaxBedrooms)
	}
	if req.MinBathrooms != nil {
		query = query.Where("bathrooms >= ?", *req.MinBathrooms)
	}

	// Boolean filters
	if req.IsFurnished != nil {
		query = query.Where("is_furnished = ?", *req.IsFurnished)
	}
	if req.HasElevator != nil {
		query = query.Where("has_elevator = ?", *req.HasElevator)
	}
	if req.PetFriendly != nil {
		query = query.Where("pet_friendly = ?", *req.PetFriendly)
	}

	// Geolocation search (radius in km)
	if req.Latitude != nil && req.Longitude != nil && req.Radius != nil {
		// Using PostGIS for geolocation
		query = query.Where(
			"ST_DWithin(ST_MakePoint(longitude, latitude)::geography, ST_MakePoint(?, ?)::geography, ?)",
			*req.Longitude, *req.Latitude, *req.Radius*1000, // Convert km to meters
		)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Sorting
	orderBy := "created_at DESC"
	if req.SortBy != "" {
		order := "ASC"
		if req.SortOrder == "desc" {
			order = "DESC"
		}
		orderBy = fmt.Sprintf("%s %s", req.SortBy, order)
	}

	// Pagination
	offset := (req.Page - 1) * req.Limit
	err := query.Preload("Media", "is_primary = ?", true).
		Order(orderBy).
		Limit(req.Limit).
		Offset(offset).
		Find(&properties).Error

	return properties, total, err
}

func (r *PropertyRepository) IncrementViewCount(id uuid.UUID) error {
	return r.db.Model(&models.Property{}).Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

func (r *PropertyRepository) AddAmenities(propertyID uuid.UUID, amenityIDs []uuid.UUID) error {
	for _, amenityID := range amenityIDs {
		pa := models.PropertyAmenity{
			PropertyID: propertyID,
			AmenityID:  amenityID,
		}
		if err := r.db.Create(&pa).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *PropertyRepository) RemoveAmenity(propertyID, amenityID uuid.UUID) error {
	return r.db.Where("property_id = ? AND amenity_id = ?", propertyID, amenityID).
		Delete(&models.PropertyAmenity{}).Error
}

func (r *PropertyRepository) GetStatsByOwner(ownerID uuid.UUID) (map[string]interface{}, error) {
	var stats struct {
		TotalProperties int64
		ActiveCount     int64
		SoldCount       int64
		TotalValue      float64
	}

	r.db.Model(&models.Property{}).
		Where("owner_id = ?", ownerID).
		Count(&stats.TotalProperties)

	r.db.Model(&models.Property{}).
		Where("owner_id = ? AND status = ?", ownerID, models.StatusActive).
		Count(&stats.ActiveCount)

	r.db.Model(&models.Property{}).
		Where("owner_id = ? AND status = ?", ownerID, models.StatusSold).
		Count(&stats.SoldCount)

	r.db.Model(&models.Property{}).
		Where("owner_id = ?", ownerID).
		Select("COALESCE(SUM(price), 0)").
		Scan(&stats.TotalValue)

	return map[string]interface{}{
		"total_properties": stats.TotalProperties,
		"active_count":     stats.ActiveCount,
		"sold_count":       stats.SoldCount,
		"total_value":      stats.TotalValue,
	}, nil
}
