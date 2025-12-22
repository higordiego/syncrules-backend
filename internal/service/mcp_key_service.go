package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
	"golang.org/x/crypto/pbkdf2"
)

// MCPKeyService handles MCP key operations
type MCPKeyService struct {
	mcpKeyRepo   repository.MCPKeyRepository
	activityRepo repository.ActivityRepository
	config       *config.Config
}

// NewMCPKeyService creates a new MCP key service
func NewMCPKeyService(
	mcpKeyRepo repository.MCPKeyRepository,
	activityRepo repository.ActivityRepository,
	cfg *config.Config,
) *MCPKeyService {
	return &MCPKeyService{
		mcpKeyRepo:   mcpKeyRepo,
		activityRepo: activityRepo,
		config:       cfg,
	}
}

// CreateKey creates a new MCP key
func (s *MCPKeyService) CreateKey(ctx context.Context, userID uuid.UUID, name, key, description string) (*domain.MCPKey, error) {
	// Normalize and validate key
	key = domain.NormalizeKey(key)
	if !domain.ValidateKeyFormat(key) {
		return nil, domain.NewAppError(domain.ErrCodeInvalidKeyFormat, "Invalid key format")
	}

	// Encrypt key
	encryptedKey, keyHash, err := s.encryptKey(key, userID.String())
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to encrypt key").WithError(err)
	}

	// Create MCP key
	mcpKey := &domain.MCPKey{
		ID:           uuid.New(),
		UserID:       userID,
		Name:         name,
		KeyEncrypted: encryptedKey,
		KeyHash:      keyHash,
		KeyMasked:    domain.MaskKey(key),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if description != "" {
		mcpKey.Description = &description
	}

	if err := s.mcpKeyRepo.Create(ctx, mcpKey); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create MCP key").WithError(err)
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeKey, fmt.Sprintf("MCP key \"%s\" created", name), &domain.ActivityMetadata{
		KeyID: &mcpKey.ID,
	})

	return mcpKey, nil
}

// GetKey gets an MCP key by ID (unmasked)
func (s *MCPKeyService) GetKey(ctx context.Context, userID, keyID uuid.UUID) (*domain.MCPKey, error) {
	key, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "MCP key not found")
	}

	if key.UserID != userID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Decrypt key for display
	decryptedKey, err := s.decryptKey(key.KeyEncrypted, userID.String())
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to decrypt key").WithError(err)
	}

	key.KeyMasked = decryptedKey // Return full key
	return key, nil
}

// ListKeys lists all MCP keys for a user (masked)
func (s *MCPKeyService) ListKeys(ctx context.Context, userID uuid.UUID) ([]*domain.MCPKey, error) {
	keys, err := s.mcpKeyRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to list keys").WithError(err)
	}

	// Mask all keys
	for _, key := range keys {
		key.KeyMasked = domain.MaskKey(key.KeyEncrypted) // Simplified - in production decrypt then mask
	}

	return keys, nil
}

// UpdateKey updates an MCP key
func (s *MCPKeyService) UpdateKey(ctx context.Context, userID, keyID uuid.UUID, name, description string) (*domain.MCPKey, error) {
	key, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "MCP key not found")
	}

	if key.UserID != userID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Update fields
	if name != "" {
		key.Name = name
	}
	if description != "" {
		key.Description = &description
	}

	if err := s.mcpKeyRepo.Update(ctx, key); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update MCP key").WithError(err)
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeKey, fmt.Sprintf("MCP key \"%s\" updated", key.Name), &domain.ActivityMetadata{
		KeyID: &key.ID,
	})

	return key, nil
}

// DeleteKey deletes an MCP key
func (s *MCPKeyService) DeleteKey(ctx context.Context, userID, keyID uuid.UUID) error {
	key, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "MCP key not found")
	}

	if key.UserID != userID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	if err := s.mcpKeyRepo.Delete(ctx, keyID); err != nil {
		return domain.NewAppError(domain.ErrCodeInternal, "Failed to delete MCP key").WithError(err)
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeKey, fmt.Sprintf("MCP key \"%s\" deleted", key.Name), &domain.ActivityMetadata{
		KeyID: &key.ID,
	})

	return nil
}

// ValidateKey validates an MCP key
func (s *MCPKeyService) ValidateKey(ctx context.Context, userID, keyID uuid.UUID) (bool, error) {
	key, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return false, domain.NewAppError(domain.ErrCodeNotFound, "MCP key not found")
	}

	if key.UserID != userID {
		return false, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Update last used
	_ = s.mcpKeyRepo.UpdateLastUsed(ctx, keyID)

	// TODO: Test connection to MCP server
	return true, nil
}

func (s *MCPKeyService) encryptKey(key, userID string) (string, string, error) {
	// Derive encryption key from user ID and master key
	salt := []byte(userID)
	keyMaterial := pbkdf2.Key([]byte(s.config.EncryptionKey), salt, 10000, 32, sha256.New)

	block, err := aes.NewCipher(keyMaterial)
	if err != nil {
		return "", "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(key), nil)
	encrypted := base64.StdEncoding.EncodeToString(ciphertext)

	// Create hash for validation
	hash := sha256.Sum256([]byte(key))
	keyHash := base64.StdEncoding.EncodeToString(hash[:])

	return encrypted, keyHash, nil
}

func (s *MCPKeyService) decryptKey(encryptedKey, userID string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedKey)
	if err != nil {
		return "", err
	}

	// Derive encryption key
	salt := []byte(userID)
	keyMaterial := pbkdf2.Key([]byte(s.config.EncryptionKey), salt, 10000, 32, sha256.New)

	block, err := aes.NewCipher(keyMaterial)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

func (s *MCPKeyService) logActivity(ctx context.Context, userID uuid.UUID, activityType domain.ActivityType, description string, metadata *domain.ActivityMetadata) {
	metadataJSON, err := metadata.ToJSON()
	if err != nil {
		return
	}

	activity := &domain.Activity{
		ID:          uuid.New(),
		UserID:      userID,
		Type:        activityType,
		Description: description,
		Metadata:    metadataJSON,
		Timestamp:   time.Now(),
	}

	_ = s.activityRepo.Create(ctx, activity)
}
