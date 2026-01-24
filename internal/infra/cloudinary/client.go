package cloudinary

import (
	"context"
	"fmt"
	"io"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/emerarteaga/products-api/internal/config"
	"github.com/emerarteaga/products-api/internal/infra/logger"
)

// Client wraps the Cloudinary client
type Client struct {
	cld *cloudinary.Cloudinary
}

// UploadResult contains the result of an upload operation
type UploadResult struct {
	PublicID     string `json:"public_id"`
	URL          string `json:"url"`
	SecureURL    string `json:"secure_url"`
	Format       string `json:"format"`
	ResourceType string `json:"resource_type"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Bytes        int    `json:"bytes"`
}

// NewClient creates a new Cloudinary client
func NewClient(cfg *config.CloudinaryConfig) (*Client, error) {
	if cfg.CloudName == "" || cfg.APIKey == "" || cfg.APISecret == "" {
		return nil, fmt.Errorf("cloudinary configuration is incomplete")
	}

	cld, err := cloudinary.NewFromParams(cfg.CloudName, cfg.APIKey, cfg.APISecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create cloudinary client: %w", err)
	}

	logger.Info("cloudinary client initialized", "cloud_name", cfg.CloudName)
	return &Client{cld: cld}, nil
}

// Upload uploads a file to Cloudinary
func (c *Client) Upload(ctx context.Context, file io.Reader, filename string, folder string) (*UploadResult, error) {
	uploadParams := uploader.UploadParams{
		PublicID: filename,
		Folder:   folder,
	}

	result, err := c.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		logger.Error("failed to upload to cloudinary", "error", err, "filename", filename)
		return nil, fmt.Errorf("failed to upload to cloudinary: %w", err)
	}

	logger.Info("file uploaded to cloudinary", "public_id", result.PublicID, "url", result.SecureURL)

	return &UploadResult{
		PublicID:     result.PublicID,
		URL:          result.URL,
		SecureURL:    result.SecureURL,
		Format:       result.Format,
		ResourceType: result.ResourceType,
		Width:        result.Width,
		Height:       result.Height,
		Bytes:        result.Bytes,
	}, nil
}

// Delete deletes a file from Cloudinary by public ID
func (c *Client) Delete(ctx context.Context, publicID string) error {
	deleteParams := uploader.DestroyParams{
		PublicID: publicID,
	}

	result, err := c.cld.Upload.Destroy(ctx, deleteParams)
	if err != nil {
		logger.Error("failed to delete from cloudinary", "error", err, "public_id", publicID)
		return fmt.Errorf("failed to delete from cloudinary: %w", err)
	}

	if result.Result != "ok" {
		logger.Warn("cloudinary delete result not ok", "result", result.Result, "public_id", publicID)
		return fmt.Errorf("cloudinary delete failed with result: %s", result.Result)
	}

	logger.Info("file deleted from cloudinary", "public_id", publicID)
	return nil
}
