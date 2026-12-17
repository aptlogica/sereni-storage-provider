// Copyright 2026-2030 Aptlogica Technologies Pvt Ltd
// Licensed under the Apache License, Version 2.0
// Websites: https://www.aptlogica.com | https://www.serenibase.com
// Support: support@aptlogica.com | support@serenibase.com
package routes

import (
	"github.com/aptlogica/sereni-storage-provider/internal/api/handlers"
	"github.com/aptlogica/sereni-storage-provider/internal/api/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// Blank import for its init() side effect: registers the generated Swagger spec used by ginSwagger above.
	_ "github.com/aptlogica/sereni-storage-provider/docs"
)

// SetupRoutes adds the routes. The storage endpoints need apiKey when it is set; health and the docs never do.
func SetupRoutes(router *gin.Engine, storageHandler *handlers.StorageHandler, healthHandler *handlers.HealthHandler, apiKey string) {
	// Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	{
		api.GET("/health", healthHandler.Health)

		storage := api.Group("/storage", middleware.APIKeyMiddleware(apiKey))
		{
			storage.POST("/upload", storageHandler.Upload)
			storage.GET("/download", storageHandler.Download)          // /download?path=...
			storage.DELETE("/delete", storageHandler.Delete)           // /delete?path=...
			storage.GET("/consumption", storageHandler.GetConsumption) // /consumption?path=...
		}
	}
}
