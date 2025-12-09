package service

import (
	"errors"
	"log"
	"math"
	"property-service/internal/dto"
	"property-service/internal/models"
	"property-service/internal/repository"

	"github.com/google/uuid"
)

type PropertyService struct {
	repo      *repository.PropertyRepository
	unitRepo  *repository.UnitRepository
	mediaRepo *repository.MediaRepository
	docRepo   *repository.DocumentRepository
}

func NewPropertyService(
	repo *repository.PropertyRepository,
	unitRepo *repository.UnitRepository,
	mediaRepo *repository.MediaRepository,
	docRepo *repository.DocumentRepository,
) *PropertyService {
	return &PropertyService{
		repo:      repo,
		unitRepo:  unitRepo,
		mediaRepo: mediaRepo,
		docRepo:   docRepo,
	}
}

func (s *PropertyService) CreateProperty(ownerID uuid.UUID, req *dto.CreatePropertyRequest) (*models.Property, error) {
	property := &models.Property{
		OwnerID:      ownerID,
		Title:        req.Title,
		Description:  req.Description,
		PropertyType: req.PropertyType,
		Category:     req.Category,
		Status:       models.StatusActive,
		Address:      req.Address,
		City:         req.City,
		State:        req.State,
		Country:      req.Country,
		ZipCode:      req.ZipCode,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		SizeSqft:     req.SizeSqft,
		SizeSqm:      req.SizeSqm,
		Bedrooms:     req.Bedrooms,
		Bathrooms:    req.Bathrooms,
		Floors:       req.Floors,
		YearBuilt:    req.YearBuilt,
		ParkingSpots: req.ParkingSpots,
		Price:        req.Price,
		IsFurnished:  req.IsFurnished,
		HasElevator:  req.HasElevator,
		PetFriendly:  req.PetFriendly,
		TotalUnits:   req.TotalUnits,
	}

	if req.Currency != "" {
		property.Currency = req.Currency
	}

	// Calculate price per sqft
	if req.Price != nil && req.SizeSqft != nil && *req.SizeSqft > 0 {
		pricePerSqft := *req.Price / *req.SizeSqft
		property.PricePerSqft = &pricePerSqft
	}

	if err := s.repo.Create(property); err != nil {
		return nil, err
	}

	// Add amenities
	if len(req.AmenityIDs) > 0 {
		if err := s.repo.AddAmenities(property.ID, req.AmenityIDs); err != nil {
			return nil, err
		}
	}

	return s.repo.FindByID(property.ID)
}

func (s *PropertyService) GetPropertyByID(id uuid.UUID) (*models.Property, error) {
	property, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Increment view count
	go func() {
		if err := s.repo.IncrementViewCount(id); err != nil {
			log.Printf("failed to increment view count: %v", err)
		}
	}()

	return property, nil
}

func (s *PropertyService) GetPropertiesByOwner(ownerID uuid.UUID, page, limit int) (*dto.PaginationResponse, error) {
	offset := (page - 1) * limit
	properties, total, err := s.repo.FindByOwnerID(ownerID, limit, offset)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.PaginationResponse{
		Data:       properties,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *PropertyService) UpdateProperty(id, ownerID uuid.UUID, req *dto.UpdatePropertyRequest) (*models.Property, error) {
	property, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Check ownership
	if property.OwnerID != ownerID {
		return nil, errors.New("unauthorized: you don't own this property")
	}

	// Update fields
	if req.Title != nil {
		property.Title = *req.Title
	}
	if req.Description != nil {
		property.Description = *req.Description
	}
	if req.Status != nil {
		property.Status = models.PropertyStatus(*req.Status)
	}
	if req.Address != nil {
		property.Address = *req.Address
	}
	if req.City != nil {
		property.City = *req.City
	}
	if req.State != nil {
		property.State = *req.State
	}
	if req.Country != nil {
		property.Country = *req.Country
	}
	if req.ZipCode != nil {
		property.ZipCode = *req.ZipCode
	}
	if req.Latitude != nil {
		property.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		property.Longitude = req.Longitude
	}
	if req.SizeSqft != nil {
		property.SizeSqft = req.SizeSqft
	}
	if req.SizeSqm != nil {
		property.SizeSqm = req.SizeSqm
	}
	if req.Bedrooms != nil {
		property.Bedrooms = req.Bedrooms
	}
	if req.Bathrooms != nil {
		property.Bathrooms = req.Bathrooms
	}
	if req.Floors != nil {
		property.Floors = req.Floors
	}
	if req.YearBuilt != nil {
		property.YearBuilt = req.YearBuilt
	}
	if req.ParkingSpots != nil {
		property.ParkingSpots = req.ParkingSpots
	}
	if req.Price != nil {
		property.Price = req.Price

		// Recalculate price per sqft
		if property.SizeSqft != nil && *property.SizeSqft > 0 {
			pricePerSqft := *req.Price / *property.SizeSqft
			property.PricePerSqft = &pricePerSqft
		}
	}
	if req.Currency != nil {
		property.Currency = *req.Currency
	}
	if req.IsFurnished != nil {
		property.IsFurnished = *req.IsFurnished
	}
	if req.HasElevator != nil {
		property.HasElevator = *req.HasElevator
	}
	if req.PetFriendly != nil {
		property.PetFriendly = *req.PetFriendly
	}

	if err := s.repo.Update(property); err != nil {
		return nil, err
	}

	return s.repo.FindByID(property.ID)
}

func (s *PropertyService) DeleteProperty(id, ownerID uuid.UUID, hard bool) error {
	property, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if property.OwnerID != ownerID {
		return errors.New("unauthorized: you don't own this property")
	}

	if hard {
		return s.repo.Delete(id)
	}
	return s.repo.SoftDelete(id)
}

func (s *PropertyService) SearchProperties(req *dto.PropertySearchRequest) (*dto.PaginationResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	properties, total, err := s.repo.Search(req)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.Limit)))

	return &dto.PaginationResponse{
		Data:       properties,
		Total:      total,
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

func (s *PropertyService) AddMedia(propertyID, ownerID uuid.UUID, req *dto.AddMediaRequest) (*models.Media, error) {
	property, err := s.repo.FindByID(propertyID)
	if err != nil {
		return nil, err
	}

	if property.OwnerID != ownerID {
		return nil, errors.New("unauthorized")
	}

	media := &models.Media{
		PropertyID:   &propertyID,
		Type:         models.MediaType(req.Type),
		URL:          req.URL,
		ThumbnailURL: req.ThumbnailURL,
		Title:        req.Title,
		Description:  req.Description,
		IsPrimary:    req.IsPrimary,
	}

	if err := s.mediaRepo.Create(media); err != nil {
		return nil, err
	}

	return media, nil
}

func (s *PropertyService) DeleteMedia(mediaID, ownerID uuid.UUID) error {
	// TODO: Verify ownership through property
	return s.mediaRepo.Delete(mediaID)
}

func (s *PropertyService) AddDocument(propertyID, ownerID uuid.UUID, req *dto.AddDocumentRequest) (*models.Document, error) {
	property, err := s.repo.FindByID(propertyID)
	if err != nil {
		return nil, err
	}

	if property.OwnerID != ownerID {
		return nil, errors.New("unauthorized")
	}

	document := &models.Document{
		PropertyID: propertyID,
		Type:       models.DocumentType(req.Type),
		Title:      req.Title,
		URL:        req.URL,
		FileName:   req.FileName,
		UploadedBy: ownerID,
	}

	if err := s.docRepo.Create(document); err != nil {
		return nil, err
	}

	return document, nil
}

func (s *PropertyService) GetOwnerStatistics(ownerID uuid.UUID) (map[string]interface{}, error) {
	return s.repo.GetStatsByOwner(ownerID)
}
