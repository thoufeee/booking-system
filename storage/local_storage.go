package storage

import (
	"context"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// to storage service image on local

type LocalImageStorage struct {
	UploadDir string
	BaseURL   string
	MaxSize   int64
}

func NewLocalImageStorage(uploadDir, baseURL string) *LocalImageStorage {
	return &LocalImageStorage{
		UploadDir: uploadDir,
		BaseURL:   strings.TrimRight(baseURL, "/"),
		MaxSize:   5 * 1024 * 1024, // 5 MB
	}
}

func (s *LocalImageStorage) Upload(
	ctx context.Context,
	file multipart.File,
	header *multipart.FileHeader,
) (string, string, error) {

	if file == nil || header == nil {
		return "", "", fmt.Errorf("image file is required")
	}

	if header.Size <= 0 || header.Size > s.MaxSize {
		return "", "", fmt.Errorf("image must be between 1 byte and 5 MB")
	}

	// Read and validate actual file content
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", "", fmt.Errorf("failed to read image: %w", err)
	}

	contentType := http.DetectContentType(buffer[:n])

	extension, err := extensionForImage(contentType)
	if err != nil {
		return "", "", err
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", "", fmt.Errorf("failed to reset image: %w", err)
	}

	if err := os.MkdirAll(s.UploadDir, 0755); err != nil {
		return "", "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	filename := uuid.NewString() + extension
	imageKey := filepath.Join("trainer-services", filename)
	destination := filepath.Join(s.UploadDir, filename)

	out, err := os.Create(destination)
	if err != nil {
		return "", "", fmt.Errorf("failed to create image: %w", err)
	}

	written, copyErr := io.Copy(out, io.LimitReader(file, s.MaxSize+1))
	closeErr := out.Close()

	if copyErr != nil {
		_ = os.Remove(destination)
		return "", "", fmt.Errorf("failed to save image: %w", copyErr)
	}

	if closeErr != nil {
		_ = os.Remove(destination)
		return "", "", fmt.Errorf("failed to close image: %w", closeErr)
	}

	if written > s.MaxSize {
		_ = os.Remove(destination)
		return "", "", fmt.Errorf("image exceeds maximum size")
	}

	imageURL := s.BaseURL + "/" + filename

	return imageURL, imageKey, nil
}

func (s *LocalImageStorage) Delete(
	ctx context.Context,
	imageKey string,
) error {

	if imageKey == "" {
		return nil
	}

	// Prevent path traversal
	filename := filepath.Base(imageKey)
	if filename == "." || filename == string(filepath.Separator) {
		return fmt.Errorf("invalid image key")
	}

	path := filepath.Join(s.UploadDir, filename)

	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete image: %w", err)
	}

	return nil
}

func extensionForImage(contentType string) (string, error) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	case "image/webp":
		return ".webp", nil
	default:
		// No SVG or GIF uploads for this endpoint
		return "", fmt.Errorf("unsupported image format")
	}
}

var _ = mime.TypeByExtension
