package repository

import (
	"property-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DocumentRepository struct {
	db *gorm.DB
}

func NewDocumentRepository(db *gorm.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

func (r *DocumentRepository) Create(document *models.Document) error {
	return r.db.Create(document).Error
}

func (r *DocumentRepository) FindByPropertyID(propertyID uuid.UUID) ([]models.Document, error) {
	var documents []models.Document
	err := r.db.Where("property_id = ?", propertyID).
		Order("created_at DESC").
		Find(&documents).Error
	return documents, err
}

func (r *DocumentRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Document{}, id).Error
}
