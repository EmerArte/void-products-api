package dto

// UploadImageRequest represents the request to upload an image
type UploadImageRequest struct {
	Folder string `form:"folder"` // Optional: folder path in Cloudinary
}

// UploadImageResponse represents the response after uploading an image
type UploadImageResponse struct {
	PublicID     string `json:"public_id"`
	URL          string `json:"url"`
	SecureURL    string `json:"secure_url"`
	Format       string `json:"format"`
	ResourceType string `json:"resource_type"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Bytes        int    `json:"bytes"`
}

// DeleteImageRequest represents the request to delete an image
type DeleteImageRequest struct {
	PublicID string `json:"public_id" binding:"required"`
}

// DeleteImageResponse represents the response after deleting an image
type DeleteImageResponse struct {
	Message string `json:"message"`
}
