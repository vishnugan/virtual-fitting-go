package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"virtualfitting/internal/converter"

	"github.com/gin-gonic/gin"
)

// ConvertHandler handles the POST /convert endpoint
func ConvertHandler(c *gin.Context) {
	// Get the uploaded file from the form
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image file provided"})
		return
	}

	// Validate file extension
	fileName := file.Filename
	ext := strings.ToLower(filepath.Ext(fileName))
	if ext != ".jpg" && ext != ".jpeg" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid file type. Only .jpg and .jpeg files are allowed.",
		})
		return
	}

	// Open the file
	openFile, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to open uploaded file"})
		return
	}
	defer openFile.Close()

	// Read file header to validate MIME type
	header := make([]byte, 512)
	n, err := openFile.Read(header)
	if err != nil && err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read file"})
		return
	}

	// Check JPEG MIME type (JPEG files start with FF D8 FF)
	if n < 3 || header[0] != 0xFF || header[1] != 0xD8 || header[2] != 0xFF {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "File is not a valid JPEG image",
		})
		return
	}

	// Reset file position for saving
	openFile.Seek(0, 0)

	// Save the uploaded file to temporary directory
	tmpDir := "./tmp/uploads"
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create temp directory"})
		return
	}

	tmpFilePath := filepath.Join(tmpDir, file.Filename)
	dst, err := os.Create(tmpFilePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save uploaded file"})
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, openFile); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to write file to disk"})
		return
	}

	// Get the mock GLTF model
	gltfData, err := converter.GenerateGLTF()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate GLTF model"})
		return
	}

	// Set response headers for GLTF download
	c.Header("Content-Disposition", "attachment; filename=\"model.gltf\"")
	c.Header("Content-Type", "model/gltf+json")

	// Send GLTF data
	c.Data(http.StatusOK, "model/gltf+json", gltfData)
}
