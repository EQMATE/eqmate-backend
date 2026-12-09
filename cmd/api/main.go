
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"

	"github.com/EQMATE/eqmate-backend/internal/config"
	"github.com/EQMATE/eqmate-backend/internal/storage"
	"github.com/EQMATE/eqmate-backend/internal/handler"
)

// API holds dependencies required by HTTP handlers.
type API struct {
	storage *storage.MinIOStorage
}

func main() {
	// 1. Load application configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 2. Initialize MinIO Storage
	minioStorage, err := storage.NewMinIOStorage(cfg.MinIO)
	if err != nil {
		log.Fatalf("Failed to initialize MinIO: %v", err)
	}

	log.Println("MinIO connection established successfully")

	fileHandler := handler.NewFileHandler(minioStorage)

	// 3. Initialize API dependencies
	api := &API{
		storage: minioStorage,
	}

	// 4. Initialize Gin router
	router := gin.Default()

	router.Use(cors.New(cors.Config{
    AllowOrigins: []string{
        cfg.ViteFrontendURL,
    },
    AllowMethods: []string{
        "GET",
        "POST",
        "PUT",
        "PATCH",
        "DELETE",
        "OPTIONS",
    },
    AllowHeaders: []string{
        "Origin",
        "Content-Type",
        "Authorization",
    },
    AllowCredentials: true,
    MaxAge: 12 * time.Hour,
	}))

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "EQMATE Backend is running",
		})
	})
	router.GET("/health", api.health)

	router.POST("/api/v1/files", fileHandler.Upload)

	// 5. Start HTTP server
	log.Printf("Starting EQMATE API server at %s", cfg.HTTPAddr)

	if err := router.Run(cfg.HTTPAddr); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}

func (api *API) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
