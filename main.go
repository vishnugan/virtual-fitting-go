package main

import (
	"log"
	"os"
	"virtualfitting/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Create temporary directory for uploads
	tmpDir := "./tmp/uploads"
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		log.Fatalf("Failed to create tmp directory: %v", err)
	}

	// Initialize Gin router
	router := gin.Default()

	// Set up max upload size (10MB)
	router.MaxMultipartMemory = 10 << 20

	// Serve static files
	router.Static("/static", "./static")

	// GET / - Serve the HTML page
	router.GET("/", func(c *gin.Context) {
		c.File("./static/index.html")
	})

	// POST /convert - Handle JPEG to GLTF conversion
	router.POST("/convert", handlers.ConvertHandler)

	// Start server on port 8080
	log.Println("Server starting on http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
