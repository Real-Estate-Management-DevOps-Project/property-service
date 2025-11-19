package handler

import (
	"property-service/internal/middleware"
	"property-service/internal/service"

	"github.com/gofiber/fiber/v2"
)

type ImportHandler struct {
	service *service.ImportService
}

func NewImportHandler(service *service.ImportService) *ImportHandler {
	return &ImportHandler{service: service}
}

func (h *ImportHandler) ImportCSV(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No file uploaded",
		})
	}

	fileContent, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to open file",
		})
	}
	defer fileContent.Close()

	properties, errors := h.service.ImportFromCSV(userID, fileContent)

	return c.JSON(fiber.Map{
		"success":    true,
		"imported":   len(properties),
		"errors":     len(errors),
		"properties": properties,
		"error_list": errors,
	})
}

func (h *ImportHandler) ImportJSON(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	body := c.Body()
	properties, errors := h.service.ImportBulkJSON(userID, body)

	return c.JSON(fiber.Map{
		"success":    true,
		"imported":   len(properties),
		"errors":     len(errors),
		"properties": properties,
		"error_list": errors,
	})
}
