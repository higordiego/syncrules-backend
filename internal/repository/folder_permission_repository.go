package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/domain"
)

// folderPermissionRepository implements FolderPermissionRepository
type folderPermissionRepository struct {
	db *database.PostgresDB
}

// NewFolderPermissionRepository creates a new folder permission repository
func NewFolderPermissionRepository(db *database.PostgresDB) FolderPermissionRepository {
	return &folderPermissionRepository{db: db}
}

// Create creates a new folder permission
func (r *folderPermissionRepository) Create(ctx context.Context, permission *domain.FolderPermission) error {
	query := `
		INSERT INTO folder_permissions (
			id, folder_id, target_type, target_id, permission_type, granted_by, granted_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	// Assuming folder_permissions table exists or will be created.
	// The plan didn't specify DB migration, but I should mention if migration is needed.
	// For now I assume schema matches or user updates schema.

	_, err := r.db.DB().ExecContext(ctx, query,
		permission.ID,
		permission.FolderID,
		permission.TargetType,
		permission.TargetID,
		permission.PermissionType,
		permission.GrantedBy,
		permission.GrantedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create folder permission: %w", err)
	}

	return nil
}

// GetByID gets a folder permission by ID
func (r *folderPermissionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.FolderPermission, error) {
	query := `
		SELECT id, folder_id, target_type, target_id, permission_type, granted_by, granted_at
		FROM folder_permissions
		WHERE id = $1
	`

	var permission domain.FolderPermission

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&permission.ID,
		&permission.FolderID,
		&permission.TargetType,
		&permission.TargetID,
		&permission.PermissionType,
		&permission.GrantedBy,
		&permission.GrantedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("folder permission not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get folder permission: %w", err)
	}

	return &permission, nil
}

// GetByFolderID gets all permissions for a folder
func (r *folderPermissionRepository) GetByFolderID(ctx context.Context, folderID uuid.UUID) ([]*domain.FolderPermission, error) {
	query := `
		SELECT 
			fp.id, fp.folder_id, fp.target_type, fp.target_id, fp.permission_type, fp.granted_by, fp.granted_at,
			CASE 
				WHEN fp.target_type = 'user' THEN u.name
				WHEN fp.target_type = 'group' THEN g.name
			END as target_name
		FROM folder_permissions fp
		LEFT JOIN users u ON fp.target_type = 'user' AND fp.target_id = u.id
		LEFT JOIN groups g ON fp.target_type = 'group' AND fp.target_id = g.id
		WHERE fp.folder_id = $1
		ORDER BY fp.granted_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, folderID)
	if err != nil {
		return nil, fmt.Errorf("failed to query folder permissions: %w", err)
	}
	defer rows.Close()

	var permissions []*domain.FolderPermission
	for rows.Next() {
		var p domain.FolderPermission
		var targetName sql.NullString

		err := rows.Scan(
			&p.ID,
			&p.FolderID,
			&p.TargetType,
			&p.TargetID,
			&p.PermissionType,
			&p.GrantedBy,
			&p.GrantedAt,
			&targetName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan folder permission: %w", err)
		}

		if targetName.Valid {
			p.TargetName = targetName.String
		}

		permissions = append(permissions, &p)
	}

	return permissions, nil
}

// GetByFolderIDAndTarget gets a permission by folder ID and target
func (r *folderPermissionRepository) GetByFolderIDAndTarget(ctx context.Context, folderID uuid.UUID, targetType domain.PermissionTargetType, targetID uuid.UUID) (*domain.FolderPermission, error) {
	query := `
		SELECT id, folder_id, target_type, target_id, permission_type, granted_by, granted_at
		FROM folder_permissions
		WHERE folder_id = $1 AND target_type = $2 AND target_id = $3
	`

	var permission domain.FolderPermission

	err := r.db.DB().QueryRowContext(ctx, query, folderID, targetType, targetID).Scan(
		&permission.ID,
		&permission.FolderID,
		&permission.TargetType,
		&permission.TargetID,
		&permission.PermissionType,
		&permission.GrantedBy,
		&permission.GrantedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil // Return nil if not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get folder permission: %w", err)
	}

	return &permission, nil
}

// Update updates a folder permission
func (r *folderPermissionRepository) Update(ctx context.Context, permission *domain.FolderPermission) error {
	query := `
		UPDATE folder_permissions
		SET permission_type = $2
		WHERE id = $1
	`

	_, err := r.db.DB().ExecContext(ctx, query, permission.ID, permission.PermissionType)
	if err != nil {
		return fmt.Errorf("failed to update folder permission: %w", err)
	}

	return nil
}

// Delete deletes a folder permission
func (r *folderPermissionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM folder_permissions WHERE id = $1`

	_, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete folder permission: %w", err)
	}

	return nil
}
