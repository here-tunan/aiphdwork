package storage

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/google/uuid"
	"phd-job-platform/internal/infrastructure/config"
)

// OSSService handles file uploads to Aliyun OSS
type OSSService struct {
	client     *oss.Client
	bucket     *oss.Bucket
	config     *config.OSSConfig
	bucketName string
}

// UploadResult represents the result of a file upload
type UploadResult struct {
	URL      string `json:"url"`
	Key      string `json:"key"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
}

// NewOSSService creates a new OSS service instance
func NewOSSService(cfg *config.OSSConfig) (*OSSService, error) {
	if cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" || cfg.BucketName == "" {
		return nil, fmt.Errorf("OSS configuration is incomplete")
	}

	// Create OSS client
	client, err := oss.New(cfg.Endpoint, cfg.AccessKeyID, cfg.AccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create OSS client: %w", err)
	}

	// Get bucket
	bucket, err := client.Bucket(cfg.BucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to get OSS bucket: %w", err)
	}

	return &OSSService{
		client:     client,
		bucket:     bucket,
		config:     cfg,
		bucketName: cfg.BucketName,
	}, nil
}

// UploadFile uploads a file to OSS
func (s *OSSService) UploadFile(file multipart.File, header *multipart.FileHeader, folder string) (*UploadResult, error) {
	// Validate file type
	if err := s.validateFileType(header.Filename); err != nil {
		return nil, err
	}

	// Validate file size (10MB limit)
	if header.Size > 10*1024*1024 {
		return nil, fmt.Errorf("file size exceeds 10MB limit")
	}

	// Generate unique file key
	key := s.generateFileKey(header.Filename, folder)

	// Upload file
	err := s.bucket.PutObject(key, file)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Generate file URL
	url := s.getFileURL(key)

	return &UploadResult{
		URL:      url,
		Key:      key,
		Size:     header.Size,
		MimeType: header.Header.Get("Content-Type"),
	}, nil
}

// UploadAvatar uploads user avatar
func (s *OSSService) UploadAvatar(file multipart.File, header *multipart.FileHeader, userID int64) (*UploadResult, error) {
	return s.UploadFile(file, header, fmt.Sprintf("avatars/%d", userID))
}

// UploadLogo uploads company logo
func (s *OSSService) UploadLogo(file multipart.File, header *multipart.FileHeader, companyID int64) (*UploadResult, error) {
	return s.UploadFile(file, header, fmt.Sprintf("logos/%d", companyID))
}

// DeleteFile deletes a file from OSS
func (s *OSSService) DeleteFile(key string) error {
	err := s.bucket.DeleteObject(key)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// GetPresignedURL generates a presigned URL for file access
func (s *OSSService) GetPresignedURL(key string, expiry time.Duration) (string, error) {
	signedURL, err := s.bucket.SignURL(key, oss.HTTPGet, int64(expiry.Seconds()))
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return signedURL, nil
}

// validateFileType validates allowed file types
func (s *OSSService) validateFileType(filename string) error {
	ext := strings.ToLower(filepath.Ext(filename))
	allowedTypes := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
		".svg":  true,
	}

	if !allowedTypes[ext] {
		return fmt.Errorf("unsupported file type: %s", ext)
	}
	return nil
}

// generateFileKey generates a unique file key
func (s *OSSService) generateFileKey(filename, folder string) string {
	ext := filepath.Ext(filename)
	timestamp := time.Now().Format("20060102150405")
	uuid := uuid.New().String()[:8]
	
	if folder != "" {
		return fmt.Sprintf("%s/%s_%s%s", folder, timestamp, uuid, ext)
	}
	return fmt.Sprintf("%s_%s%s", timestamp, uuid, ext)
}

// getFileURL generates the complete file URL
func (s *OSSService) getFileURL(key string) string {
	if s.config.Domain != "" {
		// Use custom domain if configured
		return fmt.Sprintf("https://%s/%s", s.config.Domain, key)
	}
	// Use default OSS domain
	return fmt.Sprintf("https://%s.%s/%s", s.bucketName, s.config.Endpoint, key)
}

// GetFileInfo gets file information
func (s *OSSService) GetFileInfo(key string) (http.Header, error) {
	return s.bucket.GetObjectMeta(key)
}