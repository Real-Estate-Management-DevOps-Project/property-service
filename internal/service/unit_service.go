package service

import (
	"errors"
	"property-service/internal/dto"
	"property-service/internal/models"
	"property-service/internal/repository"

	"github.com/google/uuid"
)

type UnitService struct {
	unitRepo     *repository.UnitRepository
	propertyRepo *repository.PropertyRepository
}

func NewUnitService(
	unitRepo *repository.UnitRepository,
	propertyRepo *repository.PropertyRepository,
) *UnitService {
	return &UnitService{
		unitRepo:     unitRepo,
		propertyRepo: propertyRepo,
	}
}

func (s *UnitService) CreateUnit(propertyID, ownerID uuid.UUID, req *dto.CreateUnitRequest) (*models.Unit, error) {
	property, err := s.propertyRepo.FindByID(propertyID)
	if err != nil {
		return nil, err
	}

	if property.OwnerID != ownerID {
		return nil, errors.New("unauthorized")
	}

	unit := &models.Unit{
		PropertyID:  propertyID,
		UnitNumber:  req.UnitNumber,
		Floor:       req.Floor,
		Status:      models.UnitStatusAvailable,
		SizeSqft:    req.SizeSqft,
		SizeSqm:     req.SizeSqm,
		Bedrooms:    req.Bedrooms,
		Bathrooms:   req.Bathrooms,
		Price:       req.Price,
		RentPrice:   req.RentPrice,
		IsFurnished: req.IsFurnished,
		HasBalcony:  req.HasBalcony,
	}

	if err := s.unitRepo.Create(unit); err != nil {
		return nil, err
	}

	return s.unitRepo.FindByID(unit.ID)
}

func (s *UnitService) GetUnitsByProperty(propertyID uuid.UUID) ([]models.Unit, error) {
	return s.unitRepo.FindByPropertyID(propertyID)
}

func (s *UnitService) UpdateUnit(unitID, ownerID uuid.UUID, req *dto.UpdateUnitRequest) (*models.Unit, error) {
	unit, err := s.unitRepo.FindByID(unitID)
	if err != nil {
		return nil, err
	}

	property, err := s.propertyRepo.FindByID(unit.PropertyID)
	if err != nil {
		return nil, err
	}

	if property.OwnerID != ownerID {
		return nil, errors.New("unauthorized")
	}

	if req.UnitNumber != nil {
		unit.UnitNumber = *req.UnitNumber
	}
	if req.Floor != nil {
		unit.Floor = req.Floor
	}
	if req.Status != nil {
		unit.Status = models.UnitStatus(*req.Status)
	}
	if req.SizeSqft != nil {
		unit.SizeSqft = req.SizeSqft
	}
	if req.SizeSqm != nil {
		unit.SizeSqm = req.SizeSqm
	}
	if req.Bedrooms != nil {
		unit.Bedrooms = req.Bedrooms
	}
	if req.Bathrooms != nil {
		unit.Bathrooms = req.Bathrooms
	}
	if req.Price != nil {
		unit.Price = req.Price
	}
	if req.RentPrice != nil {
		unit.RentPrice = req.RentPrice
	}
	if req.IsFurnished != nil {
		unit.IsFurnished = *req.IsFurnished
	}
	if req.HasBalcony != nil {
		unit.HasBalcony = *req.HasBalcony
	}

	if err := s.unitRepo.Update(unit); err != nil {
		return nil, err
	}

	return s.unitRepo.FindByID(unit.ID)
}

func (s *UnitService) AssignTenant(unitID, ownerID uuid.UUID, req *dto.AssignTenantRequest) (*models.Unit, error) {
	unit, err := s.unitRepo.FindByID(unitID)
	if err != nil {
		return nil, err
	}

	property, err := s.propertyRepo.FindByID(unit.PropertyID)
	if err != nil {
		return nil, err
	}

	if property.OwnerID != ownerID {
		return nil, errors.New("unauthorized")
	}

	unit.TenantID = &req.TenantID
	unit.LeaseStart = &req.LeaseStart
	unit.LeaseEnd = &req.LeaseEnd
	unit.Status = models.UnitStatusRented

	if err := s.unitRepo.Update(unit); err != nil {
		return nil, err
	}

	return s.unitRepo.FindByID(unit.ID)
}

func (s *UnitService) DeleteUnit(unitID, ownerID uuid.UUID) error {
	unit, err := s.unitRepo.FindByID(unitID)
	if err != nil {
		return err
	}

	property, err := s.propertyRepo.FindByID(unit.PropertyID)
	if err != nil {
		return err
	}

	if property.OwnerID != ownerID {
		return errors.New("unauthorized")
	}

	return s.unitRepo.Delete(unitID)
}
