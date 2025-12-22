package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/domain"
)

// mcpSettingsRepository implements MCPSettingsRepository
type mcpSettingsRepository struct {
	db *database.PostgresDB
}

// NewMCPSettingsRepository creates a new MCP settings repository
func NewMCPSettingsRepository(db *database.PostgresDB) MCPSettingsRepository {
	return &mcpSettingsRepository{db: db}
}

func (r *mcpSettingsRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.MCPSettings, error) {
	query := `
		SELECT user_id, configured, last_sync, server_url, updated_at
		FROM mcp_settings
		WHERE user_id = $1
	`

	settings := &domain.MCPSettings{}
	var lastSync sql.NullTime

	err := r.db.DB().QueryRowContext(ctx, query, userID).Scan(
		&settings.UserID,
		&settings.Configured,
		&lastSync,
		&settings.ServerURL,
		&settings.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Return default settings if not found
		return &domain.MCPSettings{
			UserID:     userID,
			Configured: false,
			ServerURL:  domain.GetDefaultServerURL(),
			UpdatedAt:  time.Now(),
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get MCP settings: %w", err)
	}

	if lastSync.Valid {
		settings.LastSync = &lastSync.Time
	}

	return settings, nil
}

func (r *mcpSettingsRepository) CreateOrUpdate(ctx context.Context, settings *domain.MCPSettings) error {
	query := `
		INSERT INTO mcp_settings (user_id, configured, last_sync, server_url, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			configured = EXCLUDED.configured,
			last_sync = EXCLUDED.last_sync,
			server_url = EXCLUDED.server_url,
			updated_at = EXCLUDED.updated_at
	`

	settings.UpdatedAt = time.Now()

	_, err := r.db.DB().ExecContext(ctx, query,
		settings.UserID,
		settings.Configured,
		settings.LastSync,
		settings.ServerURL,
		settings.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create or update MCP settings: %w", err)
	}

	return nil
}
