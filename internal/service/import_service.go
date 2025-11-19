package service

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"property-service/internal/dto"
	"property-service/internal/models"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

type ImportService struct {
	propertyService *PropertyService
}

func NewImportService(propertyService *PropertyService) *ImportService {
	return &ImportService{
		propertyService: propertyService,
	}
}

func (s *ImportService) ImportFromCSV(ownerID uuid.UUID, reader io.Reader) ([]models.Property, []error) {
	csvReader := csv.NewReader(reader)
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, []error{err}
	}

	if len(records) < 2 {
		return nil, []error{errors.New("CSV file is empty or has no data rows")}
	}

	headers := records[0]
	var properties []models.Property
	var importErrors []error

	for i, record := range records[1:] {
		req, err := s.parseCSVRecord(headers, record)
		if err != nil {
			importErrors = append(importErrors, errors.New("row "+strconv.Itoa(i+2)+": "+err.Error()))
			continue
		}

		property, err := s.propertyService.CreateProperty(ownerID, req)
		if err != nil {
			importErrors = append(importErrors, errors.New("row "+strconv.Itoa(i+2)+": "+err.Error()))
			continue
		}

		properties = append(properties, *property)
	}

	return properties, importErrors
}

func (s *ImportService) ImportFromExcel(ownerID uuid.UUID, filePath string) ([]models.Property, []error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, []error{err}
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, []error{errors.New("no sheets found in Excel file")}
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, []error{err}
	}

	if len(rows) < 2 {
		return nil, []error{errors.New("Excel file is empty or has no data rows")}
	}

	headers := rows[0]
	var properties []models.Property
	var importErrors []error

	for i, row := range rows[1:] {
		req, err := s.parseCSVRecord(headers, row)
		if err != nil {
			importErrors = append(importErrors, errors.New("row "+strconv.Itoa(i+2)+": "+err.Error()))
			continue
		}

		property, err := s.propertyService.CreateProperty(ownerID, req)
		if err != nil {
			importErrors = append(importErrors, errors.New("row "+strconv.Itoa(i+2)+": "+err.Error()))
			continue
		}

		properties = append(properties, *property)
	}

	return properties, importErrors
}

func (s *ImportService) parseCSVRecord(headers, record []string) (*dto.CreatePropertyRequest, error) {
	data := make(map[string]string)
	for i, header := range headers {
		if i < len(record) {
			data[strings.ToLower(strings.TrimSpace(header))] = strings.TrimSpace(record[i])
		}
	}

	req := &dto.CreatePropertyRequest{}

	// Required fields
	req.Title = data["title"]
	if req.Title == "" {
		return nil, errors.New("title is required")
	}

	req.Address = data["address"]
	if req.Address == "" {
		return nil, errors.New("address is required")
	}

	req.City = data["city"]
	req.Country = data["country"]
	if req.Country == "" {
		return nil, errors.New("country is required")
	}

	// Property type
	propertyType := strings.ToLower(data["property_type"])
	switch propertyType {
	case "building", "apartment", "land", "parking", "commercial":
		req.PropertyType = models.PropertyType(propertyType)
	default:
		return nil, errors.New("invalid property_type")
	}

	// Category
	category := strings.ToLower(data["category"])
	switch category {
	case "residential", "commercial", "industrial", "land":
		req.Category = models.PropertyCategory(category)
	default:
		return nil, errors.New("invalid category")
	}

	// Optional fields
	req.Description = data["description"]
	req.State = data["state"]
	req.ZipCode = data["zip_code"]

	// Numeric fields
	if val := data["latitude"]; val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			req.Latitude = &f
		}
	}
	if val := data["longitude"]; val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			req.Longitude = &f
		}
	}
	if val := data["size_sqft"]; val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			req.SizeSqft = &f
		}
	}
	if val := data["bedrooms"]; val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			req.Bedrooms = &i
		}
	}
	if val := data["bathrooms"]; val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			req.Bathrooms = &i
		}
	}
	if val := data["floors"]; val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			req.Floors = &i
		}
	}
	if val := data["year_built"]; val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			req.YearBuilt = &i
		}
	}
	if val := data["parking_spots"]; val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			req.ParkingSpots = &i
		}
	}
	if val := data["price"]; val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			req.Price = &f
		}
	}

	// Boolean fields
	req.IsFurnished = strings.ToLower(data["is_furnished"]) == "true" || data["is_furnished"] == "1"
	req.HasElevator = strings.ToLower(data["has_elevator"]) == "true" || data["has_elevator"] == "1"
	req.PetFriendly = strings.ToLower(data["pet_friendly"]) == "true" || data["pet_friendly"] == "1"

	return req, nil
}

func (s *ImportService) ImportBulkJSON(ownerID uuid.UUID, data []byte) ([]models.Property, []error) {
	var bulkReq dto.BulkImportRequest
	if err := json.Unmarshal(data, &bulkReq); err != nil {
		return nil, []error{err}
	}

	var properties []models.Property
	var importErrors []error

	for i, req := range bulkReq.Properties {
		property, err := s.propertyService.CreateProperty(ownerID, &req)
		if err != nil {
			importErrors = append(importErrors, errors.New("property "+strconv.Itoa(i+1)+": "+err.Error()))
			continue
		}
		properties = append(properties, *property)
	}

	return properties, importErrors
}
