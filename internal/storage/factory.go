package storage

import (
	"fmt"
	"strings"

	"github.com/syncrules/backend/internal/config"
)

// NewStorage creates a storage instance based on configuration
func NewStorage(cfg *config.Config) (Storage, error) {
	storageType := strings.ToLower(cfg.StorageType)
	if storageType == "" {
		storageType = string(StorageTypeLocal) // Default to local
	}

	switch storageType {
	case "local":
		if cfg.LocalStoragePath == "" {
			return nil, fmt.Errorf("LOCAL_STORAGE_PATH is required when using local storage")
		}
		return NewLocalStorage(cfg.LocalStoragePath)

	case "s3":
		if cfg.S3Bucket == "" {
			return nil, fmt.Errorf("AWS_S3_BUCKET is required when using S3 storage")
		}
		if cfg.AWSAccessKeyID == "" || cfg.AWSSecretAccessKey == "" {
			return nil, fmt.Errorf("AWS credentials are required when using S3 storage")
		}
		return NewS3Storage(
			cfg.AWSRegion,
			cfg.S3Bucket,
			cfg.AWSAccessKeyID,
			cfg.AWSSecretAccessKey,
		)

	default:
		return nil, fmt.Errorf("invalid storage type: %s (must be 'local' or 's3')", cfg.StorageType)
	}
}

