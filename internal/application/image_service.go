package application

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/alandavd/calart/calartapi/internal/ports"
	"github.com/alandavd/calart/calartapi/pkg/config"
)

type imageService struct {
	config config.Config
}

func NewImageService(cfg config.Config) ports.ImageRepository {
	// Ensure upload directory exists
	if err := os.MkdirAll(cfg.ImageStoragePath(), 0755); err != nil {
		panic(fmt.Sprintf("failed to create upload directory: %v", err))
	}
	return &imageService{
		config: cfg,
	}
}

// UploadImage handles the upload of an image file
func (s *imageService) UploadImage(file *multipart.FileHeader) (string, error) {
	// Validate file
	if err := s.validateFile(file); err != nil {
		return "", err
	}

	// Generate unique filename
	filename, err := s.generateUniqueFilename(file.Filename)
	if err != nil {
		return "", fmt.Errorf("failed to generate filename: %w", err)
	}
	filePath := filepath.Join(s.config.ImageStoragePath(), filename)
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// Create destination file
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to copy file content: %w", err)
	}
	return filename, nil
}

// GetImagePath returns the full path to an image file
func (s *imageService) GetImagePath(filename string) string {
	return filepath.Join(s.config.ImageStoragePath(), filename)
}

// DeleteImage removes an image file from storage
func (s *imageService) DeleteImage(filename string) error {
	filePath := s.GetImagePath(filename)
	return os.Remove(filePath)
}

// validateFile checks if the uploaded file meets our requirements
func (s *imageService) validateFile(file *multipart.FileHeader) error {
	// Check file size
	if file.Size > s.config.MaxImageSize() {
		return fmt.Errorf("file size %d exceeds maximum allowed size %d", file.Size, s.config.MaxImageSize())
	}

	// Check file type
	contentType := file.Header.Get("Content-Type")
	if !s.isAllowedImageType(contentType) {
		return fmt.Errorf("file type %s is not allowed", contentType)
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !s.isAllowedExtension(ext) {
		return fmt.Errorf("file extension %s is not allowed", ext)
	}

	return nil
}

// isAllowedImageType checks if the MIME type is allowed
func (s *imageService) isAllowedImageType(contentType string) bool {
	for _, allowedType := range s.config.AllowedImageTypes() {
		if contentType == allowedType {
			return true
		}
	}
	return false
}

// isAllowedExtension checks if the file extension is allowed
func (s *imageService) isAllowedExtension(ext string) bool {
	allowedExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	for _, allowedExt := range allowedExtensions {
		if ext == allowedExt {
			return true
		}
	}
	return false
}

// generateUniqueFilename creates a unique filename to prevent conflicts
func (s *imageService) generateUniqueFilename(originalName string) (string, error) {
	// Generate random bytes
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	// Convert to hex string
	randomHex := hex.EncodeToString(randomBytes)

	// Get file extension
	ext := filepath.Ext(originalName)

	// Create unique filename
	filename := randomHex + ext

	return filename, nil
}

// ServeImage serves an image file via HTTP
func (s *imageService) ServeImage(w http.ResponseWriter, r *http.Request, filename string) error {
	filePath := s.GetImagePath(filename)
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("image not found")
	}
	http.ServeFile(w, r, filePath)
	return nil
}
