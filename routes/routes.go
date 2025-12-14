package routes

import (
	"property-service/internal/database"
	"property-service/internal/handler"
	"property-service/internal/middleware"
	"property-service/internal/repository"
	"property-service/internal/service"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	// Initialize repositories
	propertyRepo := repository.NewPropertyRepository(database.GetDB())
	unitRepo := repository.NewUnitRepository(database.GetDB())
	mediaRepo := repository.NewMediaRepository(database.GetDB())
	docRepo := repository.NewDocumentRepository(database.GetDB())

	// Initialize services
	propertyService := service.NewPropertyService(propertyRepo, unitRepo, mediaRepo, docRepo)
	unitService := service.NewUnitService(unitRepo, propertyRepo)
	importService := service.NewImportService(propertyService)

	// Initialize handlers
	propertyHandler := handler.NewPropertyHandler(propertyService)
	unitHandler := handler.NewUnitHandler(unitService)
	importHandler := handler.NewImportHandler(importService)

	// Health check
	app.Get("/health", propertyHandler.HealthCheck)

	// API routes
	api := app.Group("/api")

	// Public property routes
	api.Get("/properties/search", propertyHandler.SearchProperties)
	api.Get("/properties/:propertyId/units", unitHandler.GetUnits)

	// Protected property routes
	properties := api.Group("/properties", middleware.AuthMiddleware())
	properties.Post("/", propertyHandler.CreateProperty)
	properties.Get("/my", propertyHandler.GetMyProperties)
	properties.Put("/:id", propertyHandler.UpdateProperty)
	properties.Delete("/:id", propertyHandler.DeleteProperty)
	properties.Get("/stats", propertyHandler.GetStatistics)

	// Media management
	properties.Post("/:id/media", propertyHandler.AddMedia)
	properties.Delete("/:id/media/:mediaId", propertyHandler.DeleteMedia)

	// Document management
	properties.Post("/:id/documents", propertyHandler.AddDocument)

	// Unit management
	properties.Post("/:propertyId/units", unitHandler.CreateUnit)
	properties.Put("/units/:id", unitHandler.UpdateUnit)
	properties.Delete("/units/:id", unitHandler.DeleteUnit)
	properties.Post("/units/:id/assign-tenant", unitHandler.AssignTenant)

	// Public get property (after protected routes to avoid conflict with /my)
	api.Get("/properties/:id", propertyHandler.GetProperty)

	// Bulk import
	imports := api.Group("/import", middleware.AuthMiddleware())
	imports.Post("/csv", importHandler.ImportCSV)
	imports.Post("/json", importHandler.ImportJSON)
}
