package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"virtualfitting/handlers"
)

// setupTestRouter creates a test Gin router
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Static("/static", "./static")
	router.GET("/", func(c *gin.Context) {
		c.File("./static/index.html")
	})
	router.POST("/convert", handlers.ConvertHandler)
	return router
}

// TestGetRoot tests the GET / endpoint
func TestGetRoot(t *testing.T) {
	router := setupTestRouter()

	// Check if static files exist
	if _, err := os.Stat("./static/index.html"); os.IsNotExist(err) {
		t.Skip("Static files not found, skipping HTML test")
	}

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "text/html; charset=utf-8" {
		t.Errorf("Expected HTML content type, got %s", contentType)
	}
}

// TestConvertValidJPEG tests POST /convert with valid JPEG
func TestConvertValidJPEG(t *testing.T) {
	router := setupTestRouter()

	// Create a valid JPEG file
	jpegData, err := os.ReadFile("./testdata/sample.jpg")
	if err != nil {
		// Create minimal JPEG data if file doesn't exist
		jpegData = []byte{0xFF, 0xD8, 0xFF, 0xE0} // JPEG magic bytes
		jpegData = append(jpegData, make([]byte, 1000)...)
	}

	// Create form data
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("image", "test.jpg")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}

	_, err = io.Copy(part, bytes.NewReader(jpegData))
	if err != nil {
		t.Fatalf("Failed to copy JPEG data: %v", err)
	}
	writer.Close()

	// Create request
	req := httptest.NewRequest("POST", "/convert", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create response recorder
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "model/gltf+json" {
		t.Errorf("Expected Content-Type model/gltf+json, got %s", w.Header().Get("Content-Type"))
	}

	expectedDisposition := "attachment; filename=\"model.gltf\""
	if w.Header().Get("Content-Disposition") != expectedDisposition {
		t.Errorf("Expected Content-Disposition %s, got %s", expectedDisposition, w.Header().Get("Content-Disposition"))
	}

	// Check response body contains GLTF data
	if len(w.Body.Bytes()) == 0 {
		t.Error("Expected GLTF data in response body")
	}
}

// TestConvertNoFile tests POST /convert with no file
func TestConvertNoFile(t *testing.T) {
	router := setupTestRouter()

	// Create form data without file
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	writer.Close()

	// Create request
	req := httptest.NewRequest("POST", "/convert", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create response recorder
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

// TestConvertInvalidExtension tests POST /convert with non-JPEG file
func TestConvertInvalidExtension(t *testing.T) {
	router := setupTestRouter()

	// Create form data with PNG file
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("image", "test.png")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}

	_, err = io.WriteString(part, "not a jpeg")
	if err != nil {
		t.Fatalf("Failed to write data: %v", err)
	}
	writer.Close()

	// Create request
	req := httptest.NewRequest("POST", "/convert", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create response recorder
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

// TestConvertInvalidMIME tests POST /convert with invalid JPEG content
func TestConvertInvalidMIME(t *testing.T) {
	router := setupTestRouter()

	// Create form data with .jpg extension but not JPEG content
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("image", "test.jpg")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}

	// Write fake JPEG data (wrong magic bytes)
	_, err = io.WriteString(part, "not a valid jpeg file content")
	if err != nil {
		t.Fatalf("Failed to write data: %v", err)
	}
	writer.Close()

	// Create request
	req := httptest.NewRequest("POST", "/convert", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create response recorder
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

// TestConvertJpegExtension tests POST /convert with .jpeg extension
func TestConvertJpegExtension(t *testing.T) {
	router := setupTestRouter()

	// Create a valid JPEG file
	jpegData := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	jpegData = append(jpegData, make([]byte, 1000)...)

	// Create form data with .jpeg extension
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("image", "test.jpeg")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}

	_, err = io.Copy(part, bytes.NewReader(jpegData))
	if err != nil {
		t.Fatalf("Failed to copy JPEG data: %v", err)
	}
	writer.Close()

	// Create request
	req := httptest.NewRequest("POST", "/convert", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create response recorder
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// TestUploadedFilesSaved verifies that uploaded files are saved to temp directory
func TestUploadedFilesSaved(t *testing.T) {
	router := setupTestRouter()

	// Create temp directory
	tmpDir := "./tmp/uploads"
	os.MkdirAll(tmpDir, 0755)

	// Create a valid JPEG file
	jpegData := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	jpegData = append(jpegData, make([]byte, 1000)...)

	// Create form data
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("image", "test_upload.jpg")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}

	_, err = io.Copy(part, bytes.NewReader(jpegData))
	if err != nil {
		t.Fatalf("Failed to copy JPEG data: %v", err)
	}
	writer.Close()

	// Create request
	req := httptest.NewRequest("POST", "/convert", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create response recorder
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Check if file was saved
	savedPath := filepath.Join(tmpDir, "test_upload.jpg")
	if _, err := os.Stat(savedPath); os.IsNotExist(err) {
		t.Errorf("Expected uploaded file to be saved at %s", savedPath)
	}

	// Cleanup
	os.Remove(savedPath)
}
