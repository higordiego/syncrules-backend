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

// ProjectRepository defines the interface for project operations
// ProjectRepository interface is defined in interfaces.go

// projectRepository implements ProjectRepository
type projectRepository struct {
	db *database.PostgresDB
}

// NewProjectRepository creates a new project repository
func NewProjectRepository(db *database.PostgresDB) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(ctx context.Context, project *domain.Project) error {
	query := `
		INSERT INTO projects (id, account_id, name, slug, description, inherit_permissions, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	now := time.Now()
	project.CreatedAt = now
	project.UpdatedAt = now

	_, err := r.db.DB().ExecContext(ctx, query,
		project.ID,
		project.AccountID,
		project.Name,
		project.Slug,
		project.Description,
		project.InheritPermissions,
		project.CreatedBy,
		project.CreatedAt,
		project.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	return nil
}

func (r *projectRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	query := `
		SELECT id, account_id, name, slug, description, inherit_permissions, created_by, created_at, updated_at, deleted_at
		FROM projects
		WHERE id = $1 AND deleted_at IS NULL
	`

	project := &domain.Project{}
	var deletedAt sql.NullTime

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&project.ID,
		&project.AccountID,
		&project.Name,
		&project.Slug,
		&project.Description,
		&project.InheritPermissions,
		&project.CreatedBy,
		&project.CreatedAt,
		&project.UpdatedAt,
		&deletedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	if deletedAt.Valid {
		project.DeletedAt = &deletedAt.Time
	}

	return project, nil
}

func (r *projectRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Project, error) {
	query := `
		SELECT id, account_id, name, slug, description, inherit_permissions, created_by, created_at, updated_at, deleted_at
		FROM projects
		WHERE account_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to query projects: %w", err)
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		project := &domain.Project{}
		var deletedAt sql.NullTime

		err := rows.Scan(
			&project.ID,
			&project.AccountID,
			&project.Name,
			&project.Slug,
			&project.Description,
			&project.InheritPermissions,
			&project.CreatedBy,
			&project.CreatedAt,
			&project.UpdatedAt,
			&deletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}

		if deletedAt.Valid {
			project.DeletedAt = &deletedAt.Time
		}

		projects = append(projects, project)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate projects: %w", err)
	}

	return projects, nil
}

func (r *projectRepository) GetByAccountIDAndSlug(ctx context.Context, accountID uuid.UUID, slug string) (*domain.Project, error) {
	query := `
		SELECT id, account_id, name, slug, description, inherit_permissions, created_by, created_at, updated_at, deleted_at
		FROM projects
		WHERE account_id = $1 AND slug = $2 AND deleted_at IS NULL
	`

	project := &domain.Project{}
	var deletedAt sql.NullTime

	err := r.db.DB().QueryRowContext(ctx, query, accountID, slug).Scan(
		&project.ID,
		&project.AccountID,
		&project.Name,
		&project.Slug,
		&project.Description,
		&project.InheritPermissions,
		&project.CreatedBy,
		&project.CreatedAt,
		&project.UpdatedAt,
		&deletedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	if deletedAt.Valid {
		project.DeletedAt = &deletedAt.Time
	}

	return project, nil
}

func (r *projectRepository) SlugExists(ctx context.Context, accountID uuid.UUID, slug string) (bool, error) {
	query := `SELECT 1 FROM projects WHERE account_id = $1 AND slug = $2`
	var exists int
	err := r.db.DB().QueryRowContext(ctx, query, accountID, slug).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check slug existence: %w", err)
	}
	return true, nil
}

func (r *projectRepository) Update(ctx context.Context, project *domain.Project) error {
	query := `
		UPDATE projects
		SET name = $1, slug = $2, description = $3, inherit_permissions = $4, updated_at = $5
		WHERE id = $6 AND deleted_at IS NULL
	`

	project.UpdatedAt = time.Now()

	result, err := r.db.DB().ExecContext(ctx, query,
		project.Name,
		project.Slug,
		project.Description,
		project.InheritPermissions,
		project.UpdatedAt,
		project.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("project not found")
	}

	return nil
}

func (r *projectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE projects
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("project not found")
	}

	return nil
}
