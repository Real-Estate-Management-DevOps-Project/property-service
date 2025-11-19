package repository

import (
	"property-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UnitRepository struct {
	db *gorm.DB
}

func NewUnitRepository(db *gorm.DB) *UnitRepository {
	return &UnitRepository{db: db}
}

func (r *UnitRepository) Create(unit *models.Unit) error {
	return r.db.Create(unit).Error
}

func (r *UnitRepository) FindByID(id uuid.UUID) (*models.Unit, error) {
	var unit models.Unit
	err := r.db.Preload("Property").Preload("Media").First(&unit, id).Error
	return &unit, err
}

func (r *UnitRepository) FindByPropertyID(propertyID uuid.UUID) ([]models.Unit, error) {
	var units []models.Unit
	err := r.db.Where("property_id = ?", propertyID).
		Preload("Media", "is_primary = ?", true).
		Order("unit_number ASC").
		Find(&units).Error
	return units, err
}

func (r *UnitRepository) Update(unit *models.Unit) error {
	return r.db.Save(unit).Error
}

func (r *UnitRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Unit{}, id).Error
}

func (r *UnitRepository) GetAvailableUnits(propertyID uuid.UUID) ([]models.Unit, error) {
	var units []models.Unit
	err := r.db.Where("property_id = ? AND status = ?", propertyID, models.UnitStatusAvailable).
		Find(&units).Error
	return units, err
}

func (r *UnitRepository) BulkCreate(units []models.Unit) error {
	return r.db.Create(&units).Error
}
