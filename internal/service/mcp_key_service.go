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
	projectRepo  repository.ProjectRepository
	activityRepo repository.ActivityRepository
	config       *config.Config
}

// NewMCPKeyService creates a new MCP key service
func NewMCPKeyService(
	mcpKeyRepo repository.MCPKeyRepository,
	projectRepo repository.ProjectRepository,
	activityRepo repository.ActivityRepository,
	cfg *config.Config,
) *MCPKeyService {
	return &MCPKeyService{
		mcpKeyRepo:   mcpKeyRepo,
		projectRepo:  projectRepo,
		activityRepo: activityRepo,
		config:       cfg,
	}
}

// CreateKeyRequest represents a request to create an MCP key
type CreateKeyRequest struct {
	Name        string
	Description *string
	Scope       domain.MCPKeyScope
	AccountID   *uuid.UUID
	AccountIDs  []uuid.UUID
	ProjectID   *uuid.UUID
	ProjectIDs  []uuid.UUID
}

// CreateKey creates a new MCP key (key is generated automatically)
func (s *MCPKeyService) CreateKey(ctx context.Context, userID uuid.UUID, req CreateKeyRequest) (*domain.MCPKey, error) {
	// Validate account ID is provided
	if req.AccountID == nil {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Account ID is required")
	}

	// Verify that at least one project exists in the account
	projects, err := s.projectRepo.GetByAccountID(ctx, *req.AccountID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to verify projects").WithError(err)
	}
	if len(projects) == 0 {
		return nil, domain.NewAppError(
			domain.ErrCodeValidation,
			"Cannot create MCP key: No projects found in this account. Please create at least one project before creating the key.",
		)
	}

	// Generate a secure random key
	key, err := s.generateSecureKey()
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to generate key").WithError(err)
	}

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
		Name:         req.Name,
		KeyEncrypted: encryptedKey,
		KeyHash:      keyHash,
		KeyMasked:    key, // Return full key on creation (only time it's shown)
		Description:  req.Description,
		Scope:        req.Scope,
		AccountID:    req.AccountID,
		AccountIDs:   req.AccountIDs,
		ProjectID:    req.ProjectID,
		ProjectIDs:   req.ProjectIDs,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.mcpKeyRepo.Create(ctx, mcpKey); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create MCP key").WithError(err)
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeKey, fmt.Sprintf("MCP key \"%s\" created", req.Name), &domain.ActivityMetadata{
		KeyID: &mcpKey.ID,
	})

	return mcpKey, nil
}

// generateSecureKey generates a secure random API key
func (s *MCPKeyService) generateSecureKey() (string, error) {
	// Generate 32 random bytes (256 bits)
	randomBytes := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, randomBytes); err != nil {
		return "", err
	}

	// Encode to base64 URL-safe encoding (produces ~44 chars, we need at least 20 after "SK-")
	encoded := base64.URLEncoding.EncodeToString(randomBytes)
	// Take enough characters to ensure total length is at least 20 (after "SK-")
	// Base64 URL encoding produces 44 chars from 32 bytes, so we'll use 24 chars = 18 chars after "SK-"
	// But to be safe, let's use 28 chars = 22 chars after "SK-" (total 25 chars, meets minimum of 20)
	if len(encoded) < 28 {
		// If somehow too short, pad with more random bytes
		moreBytes := make([]byte, 16)
		io.ReadFull(rand.Reader, moreBytes)
		encoded = encoded + base64.URLEncoding.EncodeToString(moreBytes)
	}
	key := encoded[:28] // 28 chars = 22 after "SK-" prefix, total 25 chars
	return "SK-" + key, nil
}

// GetKeyWithAccessCheck gets a key with account access validation
func (s *MCPKeyService) GetKeyWithAccessCheck(ctx context.Context, userID, keyID uuid.UUID, accountID uuid.UUID) (*domain.MCPKey, error) {
	key, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "MCP key not found")
	}

	if key.UserID != userID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Validate key belongs to account
	if key.AccountID != nil && *key.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Key does not belong to account")
	}
	// Check AccountIDs array
	if len(key.AccountIDs) > 0 {
		found := false
		for _, id := range key.AccountIDs {
			if id == accountID {
				found = true
				break
			}
		}
		if !found {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Key does not belong to account")
		}
	}

	// Decrypt key for display
	decryptedKey, err := s.decryptKey(key.KeyEncrypted, userID.String())
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to decrypt key").WithError(err)
	}

	key.KeyMasked = decryptedKey // Return full key
	return key, nil
}

// ListKeysWithAccessCheck lists keys filtered by account
func (s *MCPKeyService) ListKeysWithAccessCheck(ctx context.Context, userID uuid.UUID, accountID uuid.UUID) ([]*domain.MCPKey, error) {
	keys, err := s.mcpKeyRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to list keys").WithError(err)
	}

	// Filter keys by accountID
	filteredKeys := make([]*domain.MCPKey, 0)
	for _, key := range keys {
		// Check if key belongs to account
		belongsToAccount := false
		if key.AccountID != nil && *key.AccountID == accountID {
			belongsToAccount = true
		}
		if !belongsToAccount && len(key.AccountIDs) > 0 {
			for _, id := range key.AccountIDs {
				if id == accountID {
					belongsToAccount = true
					break
				}
			}
		}
		if belongsToAccount {
			// Decrypt key for display
			decryptedKey, err := s.decryptKey(key.KeyEncrypted, userID.String())
			if err != nil {
				continue
			}
			key.KeyMasked = decryptedKey
			filteredKeys = append(filteredKeys, key)
		}
	}

	return filteredKeys, nil
}

// UpdateKeyWithAccessCheck updates a key with account access validation
func (s *MCPKeyService) UpdateKeyWithAccessCheck(ctx context.Context, userID, keyID uuid.UUID, accountID uuid.UUID, name string, description *string, scope *domain.MCPKeyScope, projectIDs []uuid.UUID) (*domain.MCPKey, error) {
	key, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeNotFound, "MCP key not found")
	}

	if key.UserID != userID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Validate key belongs to account
	if key.AccountID != nil && *key.AccountID != accountID {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "Key does not belong to account")
	}
	if len(key.AccountIDs) > 0 {
		found := false
		for _, id := range key.AccountIDs {
			if id == accountID {
				found = true
				break
			}
		}
		if !found {
			return nil, domain.NewAppError(domain.ErrCodeForbidden, "Key does not belong to account")
		}
	}

	// Update fields
	if name != "" {
		key.Name = name
	}
	if description != nil {
		key.Description = description
	}
	if scope != nil {
		key.Scope = *scope
	}
	if projectIDs != nil {
		key.ProjectIDs = projectIDs
		if len(projectIDs) > 0 {
			key.ProjectID = &projectIDs[0] // For compatibility
		} else {
			key.ProjectID = nil
		}
	}

	if err := s.mcpKeyRepo.Update(ctx, key); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update MCP key").WithError(err)
	}

	// Buscar key atualizada para retornar com projectIds corretos
	updatedKey, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return key, nil // Retornar key atualizado mesmo se falhar buscar
	}

	// Log activity
	s.logActivity(ctx, userID, domain.ActivityTypeKey, fmt.Sprintf("MCP key \"%s\" updated", updatedKey.Name), &domain.ActivityMetadata{
		KeyID: &updatedKey.ID,
	})

	return updatedKey, nil
}

// DeleteKeyWithAccessCheck deletes a key with account access validation
func (s *MCPKeyService) DeleteKeyWithAccessCheck(ctx context.Context, userID, keyID uuid.UUID, accountID uuid.UUID) error {
	key, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "MCP key not found")
	}

	if key.UserID != userID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Validate key belongs to account
	if key.AccountID != nil && *key.AccountID != accountID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Key does not belong to account")
	}
	if len(key.AccountIDs) > 0 {
		found := false
		for _, id := range key.AccountIDs {
			if id == accountID {
				found = true
				break
			}
		}
		if !found {
			return domain.NewAppError(domain.ErrCodeForbidden, "Key does not belong to account")
		}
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

// ValidateKeyWithAccessCheck validates a key with account access validation
func (s *MCPKeyService) ValidateKeyWithAccessCheck(ctx context.Context, userID, keyID uuid.UUID, accountID uuid.UUID) (bool, error) {
	key, err := s.mcpKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return false, domain.NewAppError(domain.ErrCodeNotFound, "MCP key not found")
	}

	if key.UserID != userID {
		return false, domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	// Validate key belongs to account
	if key.AccountID != nil && *key.AccountID != accountID {
		return false, domain.NewAppError(domain.ErrCodeForbidden, "Key does not belong to account")
	}
	if len(key.AccountIDs) > 0 {
		found := false
		for _, id := range key.AccountIDs {
			if id == accountID {
				found = true
				break
			}
		}
		if !found {
			return false, domain.NewAppError(domain.ErrCodeForbidden, "Key does not belong to account")
		}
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
