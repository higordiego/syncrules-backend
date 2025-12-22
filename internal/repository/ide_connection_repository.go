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

// ideConnectionRepository implements IDEConnectionRepository
type ideConnectionRepository struct {
	db *database.PostgresDB
}

// NewIDEConnectionRepository creates a new IDE connection repository
func NewIDEConnectionRepository(db *database.PostgresDB) IDEConnectionRepository {
	return &ideConnectionRepository{db: db}
}

func (r *ideConnectionRepository) Create(ctx context.Context, conn *domain.IDEConnection) error {
	query := `
		INSERT INTO ide_connections (id, user_id, ide_id, name, icon, connected, last_sync, api_key, webhook_url, auto_sync, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	now := time.Now()
	conn.CreatedAt = now
	conn.UpdatedAt = now

	_, err := r.db.DB().ExecContext(ctx, query,
		conn.ID,
		conn.UserID,
		conn.IDEID,
		conn.Name,
		conn.Icon,
		conn.Connected,
		conn.LastSync,
		conn.APIKey,
		conn.WebhookURL,
		conn.AutoSync,
		conn.CreatedAt,
		conn.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create IDE connection: %w", err)
	}

	return nil
}

func (r *ideConnectionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.IDEConnection, error) {
	query := `
		SELECT id, user_id, ide_id, name, icon, connected, last_sync, api_key, webhook_url, auto_sync, created_at, updated_at
		FROM ide_connections
		WHERE id = $1
	`

	conn := &domain.IDEConnection{}
	var lastSync, apiKey, webhookURL sql.NullString

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&conn.ID,
		&conn.UserID,
		&conn.IDEID,
		&conn.Name,
		&conn.Icon,
		&conn.Connected,
		&lastSync,
		&apiKey,
		&webhookURL,
		&conn.AutoSync,
		&conn.CreatedAt,
		&conn.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("IDE connection not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get IDE connection: %w", err)
	}

	if lastSync.Valid {
		t, _ := time.Parse(time.RFC3339, lastSync.String)
		conn.LastSync = &t
	}
	if apiKey.Valid {
		conn.APIKey = &apiKey.String
	}
	if webhookURL.Valid {
		conn.WebhookURL = &webhookURL.String
	}

	return conn, nil
}

func (r *ideConnectionRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.IDEConnection, error) {
	query := `
		SELECT id, user_id, ide_id, name, icon, connected, last_sync, api_key, webhook_url, auto_sync, created_at, updated_at
		FROM ide_connections
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query IDE connections: %w", err)
	}
	defer rows.Close()

	var connections []*domain.IDEConnection
	for rows.Next() {
		conn := &domain.IDEConnection{}
		var lastSync, apiKey, webhookURL sql.NullString

		err := rows.Scan(
			&conn.ID,
			&conn.UserID,
			&conn.IDEID,
			&conn.Name,
			&conn.Icon,
			&conn.Connected,
			&lastSync,
			&apiKey,
			&webhookURL,
			&conn.AutoSync,
			&conn.CreatedAt,
			&conn.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan IDE connection: %w", err)
		}

		if lastSync.Valid {
			t, _ := time.Parse(time.RFC3339, lastSync.String)
			conn.LastSync = &t
		}
		if apiKey.Valid {
			conn.APIKey = &apiKey.String
		}
		if webhookURL.Valid {
			conn.WebhookURL = &webhookURL.String
		}

		connections = append(connections, conn)
	}

	return connections, nil
}

func (r *ideConnectionRepository) GetByUserIDAndIDEID(ctx context.Context, userID uuid.UUID, ideID domain.IDEID) (*domain.IDEConnection, error) {
	query := `
		SELECT id, user_id, ide_id, name, icon, connected, last_sync, api_key, webhook_url, auto_sync, created_at, updated_at
		FROM ide_connections
		WHERE user_id = $1 AND ide_id = $2
	`

	conn := &domain.IDEConnection{}
	var lastSync, apiKey, webhookURL sql.NullString

	err := r.db.DB().QueryRowContext(ctx, query, userID, ideID).Scan(
		&conn.ID,
		&conn.UserID,
		&conn.IDEID,
		&conn.Name,
		&conn.Icon,
		&conn.Connected,
		&lastSync,
		&apiKey,
		&webhookURL,
		&conn.AutoSync,
		&conn.CreatedAt,
		&conn.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("IDE connection not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get IDE connection: %w", err)
	}

	if lastSync.Valid {
		t, _ := time.Parse(time.RFC3339, lastSync.String)
		conn.LastSync = &t
	}
	if apiKey.Valid {
		conn.APIKey = &apiKey.String
	}
	if webhookURL.Valid {
		conn.WebhookURL = &webhookURL.String
	}

	return conn, nil
}

func (r *ideConnectionRepository) Update(ctx context.Context, conn *domain.IDEConnection) error {
	query := `
		UPDATE ide_connections
		SET connected = $2, last_sync = $3, webhook_url = $4, auto_sync = $5, updated_at = $6
		WHERE id = $1
	`

	conn.UpdatedAt = time.Now()

	result, err := r.db.DB().ExecContext(ctx, query,
		conn.ID,
		conn.Connected,
		conn.LastSync,
		conn.WebhookURL,
		conn.AutoSync,
		conn.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update IDE connection: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("IDE connection not found")
	}

	return nil
}

func (r *ideConnectionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM ide_connections WHERE id = $1`

	result, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete IDE connection: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("IDE connection not found")
	}

	return nil
}
