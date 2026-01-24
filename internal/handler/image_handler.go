package handler

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/emerarteaga/products-api/internal/dto"
	"github.com/emerarteaga/products-api/internal/infra/cloudinary"
	"github.com/emerarteaga/products-api/internal/infra/logger"
	"github.com/emerarteaga/products-api/internal/response"
	"github.com/gin-gonic/gin"
)

// ImageHandler handles HTTP requests for image uploads
type ImageHandler struct {
	cloudinaryClient *cloudinary.Client
}

// NewImageHandler creates a new image handler
func NewImageHandler(cloudinaryClient *cloudinary.Client) *ImageHandler {
	return &ImageHandler{cloudinaryClient: cloudinaryClient}
}

// Upload handles POST /api/v1/images/upload
func (h *ImageHandler) Upload(c *gin.Context) {
	// Parse multipart form
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		logger.Warn("failed to get file from request", "error", err)
		response.Error(c, http.StatusBadRequest, err, "Image file is required")
		return
	}
	defer file.Close()

	// Validate file type (optional but recommended)
	contentType := header.Header.Get("Content-Type")
	if !isValidImageType(contentType) {
		logger.Warn("invalid file type", "content_type", contentType)
		response.Error(c, http.StatusBadRequest, fmt.Errorf("invalid file type"), "Only image files are allowed (JPEG, PNG, GIF, WebP)")
		return
	}

	// Get optional folder from form
	folder := c.PostForm("folder")
	if folder == "" {
		folder = "uploads" // Default folder
	}

	// Generate a unique filename (remove extension, Cloudinary will handle it)
	originalFilename := header.Filename
	filenameWithoutExt := strings.TrimSuffix(originalFilename, filepath.Ext(originalFilename))
	// Sanitize filename (replace spaces and special chars)
	filename := sanitizeFilename(filenameWithoutExt)

	// Upload to Cloudinary
	result, err := h.cloudinaryClient.Upload(c.Request.Context(), file, filename, folder)
	if err != nil {
		logger.Error("failed to upload image", "error", err, "filename", originalFilename)
		response.Error(c, http.StatusInternalServerError, err, "Failed to upload image")
		return
	}

	// Create response
	resp := dto.UploadImageResponse{
		PublicID:     result.PublicID,
		URL:          result.URL,
		SecureURL:    result.SecureURL,
		Format:       result.Format,
		ResourceType: result.ResourceType,
		Width:        result.Width,
		Height:       result.Height,
		Bytes:        result.Bytes,
	}

	logger.Info("image uploaded successfully", "public_id", result.PublicID, "original_filename", originalFilename)
	response.Success(c, http.StatusOK, resp, "Image uploaded successfully")
}

// Delete handles DELETE /api/v1/images
func (h *ImageHandler) Delete(c *gin.Context) {
	var req dto.DeleteImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("invalid request body", "error", err)
		response.Error(c, http.StatusBadRequest, err, "Public ID is required")
		return
	}

	// Delete from Cloudinary
	err := h.cloudinaryClient.Delete(c.Request.Context(), req.PublicID)
	if err != nil {
		logger.Error("failed to delete image", "error", err, "public_id", req.PublicID)
		response.Error(c, http.StatusInternalServerError, err, "Failed to delete image")
		return
	}

	resp := dto.DeleteImageResponse{
		Message: "Image deleted successfully",
	}

	logger.Info("image deleted successfully", "public_id", req.PublicID)
	response.Success(c, http.StatusOK, resp, "Image deleted successfully")
}

// isValidImageType checks if the content type is a valid image type
func isValidImageType(contentType string) bool {
	validTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}
	return validTypes[contentType]
}

// sanitizeFilename removes or replaces invalid characters from filename
func sanitizeFilename(filename string) string {
	// Replace spaces with underscores
	filename = strings.ReplaceAll(filename, " ", "_")
	// Remove special characters (keep only alphanumeric, underscore, and hyphen)
	var result strings.Builder
	for _, char := range filename {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '_' || char == '-' {
			result.WriteRune(char)
		}
	}
	return result.String()
}
