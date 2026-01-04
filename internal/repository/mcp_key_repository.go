package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/observability"
	"go.uber.org/zap"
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
		INSERT INTO mcp_keys (id, user_id, name, key_encrypted, key_hash, description, scope, account_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	now := time.Now()
	key.CreatedAt = now
	key.UpdatedAt = now

	// Use first account ID if arrays are provided
	var accountID interface{}
	if len(key.AccountIDs) > 0 {
		accountID = key.AccountIDs[0]
	} else if key.AccountID != nil {
		accountID = *key.AccountID
	} else {
		return fmt.Errorf("account_id is required")
	}

	_, err := r.db.DB().ExecContext(ctx, query,
		key.ID,
		key.UserID,
		key.Name,
		key.KeyEncrypted,
		key.KeyHash,
		key.Description,
		string(key.Scope),
		accountID,
		key.CreatedAt,
		key.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create MCP key: %w", err)
	}

	// Salvar múltiplos projetos na tabela de relacionamento se houver
	if len(key.ProjectIDs) > 0 {
		if err := r.saveProjectIDs(ctx, key.ID, key.ProjectIDs); err != nil {
			// Log erro mas não falha a criação (compatibilidade)
			logger := observability.FromContext(ctx)
			logger.Warn("Failed to save project IDs during key creation",
				zap.String("key_id", key.ID.String()),
				zap.Int("project_count", len(key.ProjectIDs)),
				zap.Error(err),
			)
		}
	}

	return nil
}

// saveProjectIDs salva os project IDs na tabela de relacionamento
func (r *mcpKeyRepository) saveProjectIDs(ctx context.Context, keyID uuid.UUID, projectIDs []uuid.UUID) error {
	// Deletar projetos existentes primeiro
	deleteQuery := `DELETE FROM mcp_key_projects WHERE mcp_key_id = $1`
	_, err := r.db.DB().ExecContext(ctx, deleteQuery, keyID)
	if err != nil {
		// Se a tabela não existir, ignorar (compatibilidade)
		return nil
	}

	// Inserir novos projetos
	if len(projectIDs) == 0 {
		return nil
	}

	insertQuery := `
		INSERT INTO mcp_key_projects (mcp_key_id, project_id, created_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (mcp_key_id, project_id) DO NOTHING
	`

	for _, projectID := range projectIDs {
		_, err := r.db.DB().ExecContext(ctx, insertQuery, keyID, projectID)
		if err != nil {
			// Continuar mesmo se algum falhar
			continue
		}
	}

	return nil
}

func (r *mcpKeyRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.MCPKey, error) {
	query := `
		SELECT id, user_id, name, key_encrypted, key_hash, description, scope, account_id, last_used, created_at, updated_at
		FROM mcp_keys
		WHERE id = $1
	`

	key := &domain.MCPKey{}
	var description sql.NullString
	var lastUsed sql.NullTime
	var scope sql.NullString
	var accountID sql.NullString

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&key.ID,
		&key.UserID,
		&key.Name,
		&key.KeyEncrypted,
		&key.KeyHash,
		&description,
		&scope,
		&accountID,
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
	if scope.Valid {
		key.Scope = domain.MCPKeyScope(scope.String)
	}
	if accountID.Valid {
		id, _ := uuid.Parse(accountID.String)
		key.AccountID = &id
		key.AccountIDs = []uuid.UUID{id} // For compatibility
	}

	// Buscar projetos da tabela de relacionamento
	projectIDs, err := r.getProjectIDsByKeyID(ctx, id)
	if err != nil {
		// Não falhar se não conseguir buscar projetos, apenas logar
		logger := observability.FromContext(ctx)
		logger.Warn("Failed to get project IDs for MCP key",
			zap.String("key_id", id.String()),
			zap.Error(err),
		)
		projectIDs = []uuid.UUID{}
	}

	key.ProjectIDs = projectIDs
	if len(projectIDs) > 0 {
		key.ProjectID = &projectIDs[0] // For compatibility
	}

	return key, nil
}

// getProjectIDsByKeyID busca todos os project IDs associados a uma MCP key
func (r *mcpKeyRepository) getProjectIDsByKeyID(ctx context.Context, keyID uuid.UUID) ([]uuid.UUID, error) {
	query := `
		SELECT project_id
		FROM mcp_key_projects
		WHERE mcp_key_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.DB().QueryContext(ctx, query, keyID)
	if err != nil {
		// Se a tabela não existir ainda, retornar array vazio (compatibilidade)
		if err == sql.ErrNoRows {
			return []uuid.UUID{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	var projectIDs []uuid.UUID
	for rows.Next() {
		var projectID uuid.UUID
		if err := rows.Scan(&projectID); err != nil {
			continue
		}
		projectIDs = append(projectIDs, projectID)
	}

	return projectIDs, nil
}

func (r *mcpKeyRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.MCPKey, error) {
	query := `
		SELECT id, user_id, name, key_encrypted, key_hash, description, scope, account_id, last_used, created_at, updated_at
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
		var scope sql.NullString
		var accountID sql.NullString

		err := rows.Scan(
			&key.ID,
			&key.UserID,
			&key.Name,
			&key.KeyEncrypted,
			&key.KeyHash,
			&description,
			&scope,
			&accountID,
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
		if scope.Valid {
			key.Scope = domain.MCPKeyScope(scope.String)
		} else {
			key.Scope = domain.MCPKeyScopeAllProjects // Default
		}
		if accountID.Valid {
			id, _ := uuid.Parse(accountID.String)
			key.AccountID = &id
			key.AccountIDs = []uuid.UUID{id} // For compatibility
		}

		// Buscar projetos da tabela de relacionamento
		projectIDs, err := r.getProjectIDsByKeyID(ctx, key.ID)
		if err == nil && len(projectIDs) > 0 {
			key.ProjectIDs = projectIDs
			key.ProjectID = &projectIDs[0] // For compatibility
		}

		keys = append(keys, key)
	}

	return keys, nil
}

func (r *mcpKeyRepository) Update(ctx context.Context, key *domain.MCPKey) error {
	query := `
		UPDATE mcp_keys
		SET name = $2, description = $3, scope = $4, updated_at = $5
		WHERE id = $1
	`

	key.UpdatedAt = time.Now()

	result, err := r.db.DB().ExecContext(ctx, query,
		key.ID,
		key.Name,
		key.Description,
		string(key.Scope),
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

	// Atualizar projetos na tabela de relacionamento
	if err := r.saveProjectIDs(ctx, key.ID, key.ProjectIDs); err != nil {
		// Log erro mas não falha a atualização (compatibilidade)
		logger := observability.FromContext(ctx)
		logger.Warn("Failed to update project IDs during key update",
			zap.String("key_id", key.ID.String()),
			zap.Int("project_count", len(key.ProjectIDs)),
			zap.Error(err),
		)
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
