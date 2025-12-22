package storage

import (
	"context"
	"io"
)

// StorageType represents the type of storage backend
type StorageType string

const (
	StorageTypeLocal StorageType = "local"
	StorageTypeS3    StorageType = "s3"
)

// Storage defines the interface for file storage operations
type Storage interface {
	// Upload uploads a file to storage and returns the file path/URL
	Upload(ctx context.Context, key string, reader io.Reader, contentType string) (string, error)

	// Download downloads a file from storage
	Download(ctx context.Context, key string) (io.ReadCloser, error)

	// Delete deletes a file from storage
	Delete(ctx context.Context, key string) error

	// Exists checks if a file exists in storage
	Exists(ctx context.Context, key string) (bool, error)

	// GetURL returns the URL/path for accessing a file
	GetURL(ctx context.Context, key string) (string, error)
}

