package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/repository"
)

// SyncService handles sync operations
type SyncService struct {
	ideConnectionRepo repository.IDEConnectionRepository
	mcpSettingsRepo   repository.MCPSettingsRepository
	documentRepo      repository.DocumentRepository
	activityRepo      repository.ActivityRepository
	config            *config.Config
}

// NewSyncService creates a new sync service
func NewSyncService(
	ideConnectionRepo repository.IDEConnectionRepository,
	mcpSettingsRepo repository.MCPSettingsRepository,
	documentRepo repository.DocumentRepository,
	activityRepo repository.ActivityRepository,
	cfg *config.Config,
) *SyncService {
	return &SyncService{
		ideConnectionRepo: ideConnectionRepo,
		mcpSettingsRepo:   mcpSettingsRepo,
		documentRepo:      documentRepo,
		activityRepo:      activityRepo,
		config:            cfg,
	}
}

// GetSettings gets MCP settings for a user
func (s *SyncService) GetSettings(ctx context.Context, userID uuid.UUID) (*domain.MCPSettings, error) {
	return s.mcpSettingsRepo.GetByUserID(ctx, userID)
}

// UpdateSettings updates MCP settings
func (s *SyncService) UpdateSettings(ctx context.Context, userID uuid.UUID, serverURL string) (*domain.MCPSettings, error) {
	settings, err := s.mcpSettingsRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	settings.ServerURL = serverURL
	settings.Configured = true
	settings.UpdatedAt = time.Now()

	if err := s.mcpSettingsRepo.CreateOrUpdate(ctx, settings); err != nil {
		return nil, err
	}

	return settings, nil
}

// ListIDEConnections lists IDE connections for a user
func (s *SyncService) ListIDEConnections(ctx context.Context, userID uuid.UUID) ([]*domain.IDEConnection, error) {
	return s.ideConnectionRepo.GetByUserID(ctx, userID)
}

// CreateIDEConnection creates a new IDE connection
func (s *SyncService) CreateIDEConnection(ctx context.Context, userID uuid.UUID, conn *domain.IDEConnection) error {
	conn.UserID = userID
	conn.ID = uuid.New()
	return s.ideConnectionRepo.Create(ctx, conn)
}

// UpdateIDEConnection updates an IDE connection
func (s *SyncService) UpdateIDEConnection(ctx context.Context, userID, connID uuid.UUID, updates *domain.IDEConnection) error {
	conn, err := s.ideConnectionRepo.GetByID(ctx, connID)
	if err != nil {
		return err
	}

	if conn.UserID != userID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	if updates.Connected {
		conn.Connected = true
		now := time.Now()
		conn.LastSync = &now
	} else {
		conn.Connected = false
	}
	if updates.AutoSync {
		conn.AutoSync = true
	}

	return s.ideConnectionRepo.Update(ctx, conn)
}

// DeleteIDEConnection deletes an IDE connection
func (s *SyncService) DeleteIDEConnection(ctx context.Context, userID, connID uuid.UUID) error {
	conn, err := s.ideConnectionRepo.GetByID(ctx, connID)
	if err != nil {
		return err
	}

	if conn.UserID != userID {
		return domain.NewAppError(domain.ErrCodeForbidden, "Not authorized")
	}

	return s.ideConnectionRepo.Delete(ctx, connID)
}

// TriggerSync triggers a manual sync
func (s *SyncService) TriggerSync(ctx context.Context, userID uuid.UUID, ideID *domain.IDEID) (int, error) {
	// TODO: Implement actual sync logic with MCP server
	now := time.Now()

	if ideID != nil {
		conn, err := s.ideConnectionRepo.GetByUserIDAndIDEID(ctx, userID, *ideID)
		if err != nil {
			return 0, err
		}
		conn.LastSync = &now
		_ = s.ideConnectionRepo.Update(ctx, conn)
	} else {
		// Sync all connections
		connections, _ := s.ideConnectionRepo.GetByUserID(ctx, userID)
		for _, conn := range connections {
			if conn.Connected {
				conn.LastSync = &now
				_ = s.ideConnectionRepo.Update(ctx, conn)
			}
		}
	}

	// Update MCP settings
	settings, _ := s.mcpSettingsRepo.GetByUserID(ctx, userID)
	if settings != nil {
		settings.LastSync = &now
		settings.Configured = true
		_ = s.mcpSettingsRepo.CreateOrUpdate(ctx, settings)
	}

	// Get document count
	docs, _ := s.documentRepo.GetByUserID(ctx, userID, nil, nil)
	return len(docs), nil
}
