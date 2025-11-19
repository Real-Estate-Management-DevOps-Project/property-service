package repository

import (
	"property-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MediaRepository struct {
	db *gorm.DB
}

func NewMediaRepository(db *gorm.DB) *MediaRepository {
	return &MediaRepository{db: db}
}

func (r *MediaRepository) Create(media *models.Media) error {
	return r.db.Create(media).Error
}

func (r *MediaRepository) FindByPropertyID(propertyID uuid.UUID) ([]models.Media, error) {
	var media []models.Media
	err := r.db.Where("property_id = ?", propertyID).
		Order("is_primary DESC, display_order ASC").
		Find(&media).Error
	return media, err
}

func (r *MediaRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Media{}, id).Error
}

func (r *MediaRepository) SetPrimary(propertyID, mediaID uuid.UUID) error {
	// Remove primary flag from all media
	if err := r.db.Model(&models.Media{}).
		Where("property_id = ?", propertyID).
		Update("is_primary", false).Error; err != nil {
		return err
	}

	// Set new primary
	return r.db.Model(&models.Media{}).
		Where("id = ?", mediaID).
		Update("is_primary", true).Error
}
