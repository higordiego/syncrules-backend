package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the application
type Config struct {
	// Server
	Port        int
	Environment string
	APIURL      string

	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// Authentication
	JWTSecret            string
	JWTRefreshSecret     string
	JWTExpiration        int // minutes
	JWTRefreshExpiration int // days

	// Google OAuth
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string

	// File Storage
	StorageType        string // "local" or "s3"
	LocalStoragePath   string // Path for local storage (e.g., "./storage/files")
	AWSRegion          string
	AWSAccessKeyID     string
	AWSSecretAccessKey string
	S3Bucket           string

	// Encryption
	EncryptionKey string

	// Observability
	JaegerURL    string
	OTLPEndpoint string // OpenTelemetry Collector endpoint
	OTLPInsecure bool   // Use insecure connection for OTLP
	LogLevel     string

	// Feature Flags
	EnableFileStorage bool
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Port:                 getEnvInt("PORT", 3001),
		Environment:          getEnv("ENVIRONMENT", "development"),
		APIURL:               getEnv("API_URL", "http://localhost:3001"),
		DatabaseURL:          getEnv("DATABASE_URL", ""),
		RedisURL:             getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:            getEnv("JWT_SECRET", ""),
		JWTRefreshSecret:     getEnv("JWT_REFRESH_SECRET", ""),
		JWTExpiration:        getEnvInt("JWT_EXPIRATION", 60),        // 1 hour
		JWTRefreshExpiration: getEnvInt("JWT_REFRESH_EXPIRATION", 7), // 7 days
		GoogleClientID:       getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:   getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:    getEnv("GOOGLE_REDIRECT_URL", ""),
		StorageType:          getEnv("STORAGE_TYPE", "local"), // Default to local for MVP
		LocalStoragePath:     getEnv("LOCAL_STORAGE_PATH", "./storage/files"),
		AWSRegion:            getEnv("AWS_REGION", "us-east-1"),
		AWSAccessKeyID:       getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretAccessKey:   getEnv("AWS_SECRET_ACCESS_KEY", ""),
		S3Bucket:             getEnv("AWS_S3_BUCKET", ""),
		EncryptionKey:        getEnv("ENCRYPTION_KEY", ""),
		JaegerURL:            getEnv("JAEGER_URL", ""),
		OTLPEndpoint:         getEnv("OTLP_ENDPOINT", "http://localhost:4318"),
		OTLPInsecure:         getEnvBool("OTLP_INSECURE", true),
		LogLevel:             getEnv("LOG_LEVEL", "info"),
		EnableFileStorage:    getEnvBool("ENABLE_FILE_STORAGE", false),
	}

	// Validate required fields
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	if cfg.JWTRefreshSecret == "" {
		return nil, fmt.Errorf("JWT_REFRESH_SECRET is required")
	}
	// Google OAuth is optional for development (can be mocked)
	// if cfg.GoogleClientID == "" {
	// 	return nil, fmt.Errorf("GOOGLE_CLIENT_ID is required")
	// }
	// if cfg.GoogleClientSecret == "" {
	// 	return nil, fmt.Errorf("GOOGLE_CLIENT_SECRET is required")
	// }
	if cfg.EncryptionKey == "" {
		return nil, fmt.Errorf("ENCRYPTION_KEY is required")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
