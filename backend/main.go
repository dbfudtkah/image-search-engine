package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	godotenv.Load()

	// Get configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://imageuser:imagepass123@localhost:5432/image_search"
	}

	// Initialize database
	db, err := InitDatabase(dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Gin router
	router := gin.Default()

	// CORS middleware
	router.Use(CORSMiddleware())

	// Routes
	api := router.Group("/api")
	{
		// Image routes
		images := api.Group("/images")
		{
			images.POST("/upload", UploadImageHandler(db))
			images.GET("", GetImagesHandler(db))
			images.GET("/:id", GetImageHandler(db))
			images.DELETE("/:id", DeleteImageHandler(db))
			images.PUT("/:id/tags", UpdateImageTagsHandler(db))
		}

		// Search routes
		search := api.Group("/search")
		{
			search.GET("", SearchImagesHandler(db))
			search.GET("/advanced", AdvancedSearchHandler(db))
		}

		// Tag routes
		tags := api.Group("/tags")
		{
			tags.GET("", GetTagsHandler(db))
			tags.POST("", CreateTagHandler(db))
		}

		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}

	log.Printf("Server running on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

// CORS middleware
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
