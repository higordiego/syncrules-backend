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

// projectPermissionRepository implements ProjectPermissionRepository
type projectPermissionRepository struct {
	db *database.PostgresDB
}

// NewProjectPermissionRepository creates a new project permission repository
func NewProjectPermissionRepository(db *database.PostgresDB) ProjectPermissionRepository {
	return &projectPermissionRepository{db: db}
}

// Create creates a new project permission
func (r *projectPermissionRepository) Create(ctx context.Context, permission *domain.ProjectPermission) error {
	query := `
		INSERT INTO project_permissions (
			id, project_id, target_type, target_id, permission_type, granted_by, granted_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	now := time.Now()
	permission.GrantedAt = now

	_, err := r.db.DB().ExecContext(ctx, query,
		permission.ID,
		permission.ProjectID,
		string(permission.TargetType),
		permission.TargetID,
		string(permission.PermissionType),
		permission.GrantedBy,
		permission.GrantedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create project permission: %w", err)
	}

	return nil
}

// GetByID gets a project permission by ID
func (r *projectPermissionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.ProjectPermission, error) {
	query := `
		SELECT id, project_id, target_type, target_id, permission_type, granted_by, granted_at
		FROM project_permissions
		WHERE id = $1
	`

	var permission domain.ProjectPermission
	var targetType, permissionType string

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&permission.ID,
		&permission.ProjectID,
		&targetType,
		&permission.TargetID,
		&permissionType,
		&permission.GrantedBy,
		&permission.GrantedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project permission not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project permission: %w", err)
	}

	permission.TargetType = domain.PermissionTargetType(targetType)
	permission.PermissionType = domain.PermissionType(permissionType)

	return &permission, nil
}

// GetByProjectID gets all permissions for a project
func (r *projectPermissionRepository) GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectPermission, error) {
	query := `
		SELECT id, project_id, target_type, target_id, permission_type, granted_by, granted_at
		FROM project_permissions
		WHERE project_id = $1
		ORDER BY granted_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to query project permissions: %w", err)
	}
	defer rows.Close()

	var permissions []*domain.ProjectPermission
	for rows.Next() {
		var permission domain.ProjectPermission
		var targetType, permissionType string

		err := rows.Scan(
			&permission.ID,
			&permission.ProjectID,
			&targetType,
			&permission.TargetID,
			&permissionType,
			&permission.GrantedBy,
			&permission.GrantedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project permission: %w", err)
		}

		permission.TargetType = domain.PermissionTargetType(targetType)
		permission.PermissionType = domain.PermissionType(permissionType)

		permissions = append(permissions, &permission)
	}

	return permissions, nil
}

// GetByProjectIDAndTarget gets a permission by project ID and target
func (r *projectPermissionRepository) GetByProjectIDAndTarget(ctx context.Context, projectID uuid.UUID, targetType domain.PermissionTargetType, targetID uuid.UUID) (*domain.ProjectPermission, error) {
	query := `
		SELECT id, project_id, target_type, target_id, permission_type, granted_by, granted_at
		FROM project_permissions
		WHERE project_id = $1 AND target_type = $2 AND target_id = $3
	`

	var permission domain.ProjectPermission
	var targetTypeStr, permissionType string

	err := r.db.DB().QueryRowContext(ctx, query, projectID, string(targetType), targetID).Scan(
		&permission.ID,
		&permission.ProjectID,
		&targetTypeStr,
		&permission.TargetID,
		&permissionType,
		&permission.GrantedBy,
		&permission.GrantedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project permission not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project permission: %w", err)
	}

	permission.TargetType = domain.PermissionTargetType(targetTypeStr)
	permission.PermissionType = domain.PermissionType(permissionType)

	return &permission, nil
}

// Update updates a project permission
func (r *projectPermissionRepository) Update(ctx context.Context, permission *domain.ProjectPermission) error {
	query := `
		UPDATE project_permissions
		SET permission_type = $2
		WHERE id = $1
	`

	_, err := r.db.DB().ExecContext(ctx, query,
		permission.ID,
		string(permission.PermissionType),
	)

	if err != nil {
		return fmt.Errorf("failed to update project permission: %w", err)
	}

	return nil
}

// Delete deletes a project permission
func (r *projectPermissionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM project_permissions
		WHERE id = $1
	`

	_, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete project permission: %w", err)
	}

	return nil
}
