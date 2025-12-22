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

// mcpKeyRepository implements MCPKeyRepository
type mcpKeyRepository struct {
	db *database.PostgresDB
}

// NewMCPKeyRepository creates a new MCP key repository
func NewMCPKeyRepository(db *database.PostgresDB) MCPKeyRepository {
	return &mcpKeyRepository{db: db}
}

func (r *mcpKeyRepository) Create(ctx context.Context, key *domain.MCPKey) error {
	query := `
		INSERT INTO mcp_keys (id, user_id, name, key_encrypted, key_hash, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	now := time.Now()
	key.CreatedAt = now
	key.UpdatedAt = now

	_, err := r.db.DB().ExecContext(ctx, query,
		key.ID,
		key.UserID,
		key.Name,
		key.KeyEncrypted,
		key.KeyHash,
		key.Description,
		key.CreatedAt,
		key.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create MCP key: %w", err)
	}

	return nil
}

func (r *mcpKeyRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.MCPKey, error) {
	query := `
		SELECT id, user_id, name, key_encrypted, key_hash, description, last_used, created_at, updated_at
		FROM mcp_keys
		WHERE id = $1
	`

	key := &domain.MCPKey{}
	var description sql.NullString
	var lastUsed sql.NullTime

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&key.ID,
		&key.UserID,
		&key.Name,
		&key.KeyEncrypted,
		&key.KeyHash,
		&description,
		&lastUsed,
		&key.CreatedAt,
		&key.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("MCP key not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get MCP key: %w", err)
	}

	if description.Valid {
		key.Description = &description.String
	}
	if lastUsed.Valid {
		key.LastUsed = &lastUsed.Time
	}

	return key, nil
}

func (r *mcpKeyRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.MCPKey, error) {
	query := `
		SELECT id, user_id, name, key_encrypted, key_hash, description, last_used, created_at, updated_at
		FROM mcp_keys
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query MCP keys: %w", err)
	}
	defer rows.Close()

	var keys []*domain.MCPKey
	for rows.Next() {
		key := &domain.MCPKey{}
		var description sql.NullString
		var lastUsed sql.NullTime

		err := rows.Scan(
			&key.ID,
			&key.UserID,
			&key.Name,
			&key.KeyEncrypted,
			&key.KeyHash,
			&description,
			&lastUsed,
			&key.CreatedAt,
			&key.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan MCP key: %w", err)
		}

		if description.Valid {
			key.Description = &description.String
		}
		if lastUsed.Valid {
			key.LastUsed = &lastUsed.Time
		}

		keys = append(keys, key)
	}

	return keys, nil
}

func (r *mcpKeyRepository) Update(ctx context.Context, key *domain.MCPKey) error {
	query := `
		UPDATE mcp_keys
		SET name = $2, description = $3, updated_at = $4
		WHERE id = $1
	`

	key.UpdatedAt = time.Now()

	result, err := r.db.DB().ExecContext(ctx, query,
		key.ID,
		key.Name,
		key.Description,
		key.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update MCP key: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("MCP key not found")
	}

	return nil
}

func (r *mcpKeyRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM mcp_keys WHERE id = $1`

	result, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete MCP key: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("MCP key not found")
	}

	return nil
}

func (r *mcpKeyRepository) UpdateLastUsed(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE mcp_keys SET last_used = $2 WHERE id = $1`

	now := time.Now()
	_, err := r.db.DB().ExecContext(ctx, query, id, now)
	if err != nil {
		return fmt.Errorf("failed to update last_used: %w", err)
	}

	return nil
}
