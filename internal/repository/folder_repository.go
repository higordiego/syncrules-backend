package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/domain"
)

// folderRepository implements FolderRepository
type folderRepository struct {
	db *database.PostgresDB
}

// NewFolderRepository creates a new folder repository
func NewFolderRepository(db *database.PostgresDB) FolderRepository {
	return &folderRepository{db: db}
}

// Create creates a new folder
func (r *folderRepository) Create(ctx context.Context, folder *domain.Folder) error {
	query := `
		INSERT INTO folders (
			id, account_id, project_id, parent_folder_id, name, path, sync_status, folder_status,
			inherited_from, source_of_truth, inherit_permissions, display_order, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW(), NOW())
	`

	var accountID, projectID, inheritedFrom, parentFolderID interface{}
	if folder.AccountID != nil {
		accountID = *folder.AccountID
	}
	if folder.ProjectID != nil {
		projectID = *folder.ProjectID
	}
	if folder.InheritedFrom != nil {
		inheritedFrom = *folder.InheritedFrom
	}
	if folder.ParentFolderID != nil {
		parentFolderID = *folder.ParentFolderID
	}

	_, err := r.db.DB().ExecContext(ctx, query,
		folder.ID,
		accountID,
		projectID,
		parentFolderID,
		folder.Name,
		folder.Path,
		string(folder.SyncStatus),
		string(folder.FolderStatus),
		inheritedFrom,
		string(folder.SourceOfTruth),
		folder.InheritPermissions,
		folder.DisplayOrder,
		folder.CreatedBy,
	)

	return err
}

// GetByID gets a folder by ID
func (r *folderRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Folder, error) {
	query := `
		SELECT id, account_id, project_id, parent_folder_id, name, path, sync_status, folder_status,
			inherited_from, source_of_truth, inherit_permissions, display_order, created_by, created_at, updated_at
		FROM folders
		WHERE id = $1
	`

	var folder domain.Folder
	var accountID, projectID, inheritedFrom, parentFolderID sql.NullString

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&folder.ID,
		&accountID,
		&projectID,
		&parentFolderID,
		&folder.Name,
		&folder.Path,
		&folder.SyncStatus,
		&folder.FolderStatus,
		&inheritedFrom,
		&folder.SourceOfTruth,
		&folder.InheritPermissions,
		&folder.DisplayOrder,
		&folder.CreatedBy,
		&folder.CreatedAt,
		&folder.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if accountID.Valid {
		id, _ := uuid.Parse(accountID.String)
		folder.AccountID = &id
	}
	if projectID.Valid {
		id, _ := uuid.Parse(projectID.String)
		folder.ProjectID = &id
	}
	if inheritedFrom.Valid {
		id, _ := uuid.Parse(inheritedFrom.String)
		folder.InheritedFrom = &id
	}
	if parentFolderID.Valid {
		id, _ := uuid.Parse(parentFolderID.String)
		folder.ParentFolderID = &id
	}

	return &folder, nil
}

// GetByAccountID gets all folders for an account
func (r *folderRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Folder, error) {
	query := `
		SELECT id, account_id, project_id, parent_folder_id, name, path, sync_status, folder_status,
			inherited_from, source_of_truth, inherit_permissions, display_order, created_by, created_at, updated_at
		FROM folders
		WHERE account_id = $1 AND project_id IS NULL
		ORDER BY display_order ASC, name ASC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []*domain.Folder
	for rows.Next() {
		var folder domain.Folder
		var accountIDVal, projectID, inheritedFrom, parentFolderID sql.NullString

		err := rows.Scan(
			&folder.ID,
			&accountIDVal,
			&projectID,
			&parentFolderID,
			&folder.Name,
			&folder.Path,
			&folder.SyncStatus,
			&folder.FolderStatus,
			&inheritedFrom,
			&folder.SourceOfTruth,
			&folder.InheritPermissions,
			&folder.DisplayOrder,
			&folder.CreatedBy,
			&folder.CreatedAt,
			&folder.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if accountIDVal.Valid {
			id, _ := uuid.Parse(accountIDVal.String)
			folder.AccountID = &id
		}
		if projectID.Valid {
			id, _ := uuid.Parse(projectID.String)
			folder.ProjectID = &id
		}
		if inheritedFrom.Valid {
			id, _ := uuid.Parse(inheritedFrom.String)
			folder.InheritedFrom = &id
		}
		if parentFolderID.Valid {
			id, _ := uuid.Parse(parentFolderID.String)
			folder.ParentFolderID = &id
		}

		folders = append(folders, &folder)
	}

	return folders, rows.Err()
}

// GetByProjectID gets all folders for a project (including synced from account and shared account-level folders)
func (r *folderRepository) GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Folder, error) {
	query := `
		SELECT DISTINCT f.id, f.account_id, f.project_id, f.parent_folder_id, f.name, f.path, f.sync_status, f.folder_status,
			f.inherited_from, f.source_of_truth, f.inherit_permissions, f.display_order, f.created_by, f.created_at, f.updated_at
		FROM (
			SELECT f.id, f.account_id, f.project_id, f.parent_folder_id, f.name, f.path, f.sync_status, f.folder_status,
				f.inherited_from, f.source_of_truth, f.inherit_permissions, f.display_order, f.created_by, f.created_at, f.updated_at
			FROM folders f
			WHERE f.project_id = $1
			UNION
			SELECT f.id, f.account_id, f.project_id, f.parent_folder_id, f.name, f.path, f.sync_status, f.folder_status,
				f.inherited_from, f.source_of_truth, f.inherit_permissions, f.display_order, f.created_by, f.created_at, f.updated_at
			FROM folders f
			INNER JOIN folder_project_shares fps ON f.id = fps.folder_id
			WHERE fps.project_id = $1 AND f.project_id IS NULL
		) f
		ORDER BY f.display_order ASC, f.sync_status DESC, f.name ASC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []*domain.Folder
	for rows.Next() {
		var folder domain.Folder
		var accountID, projectIDVal, inheritedFrom, parentFolderID sql.NullString

		err := rows.Scan(
			&folder.ID,
			&accountID,
			&projectIDVal,
			&parentFolderID,
			&folder.Name,
			&folder.Path,
			&folder.SyncStatus,
			&folder.FolderStatus,
			&inheritedFrom,
			&folder.SourceOfTruth,
			&folder.InheritPermissions,
			&folder.DisplayOrder,
			&folder.CreatedBy,
			&folder.CreatedAt,
			&folder.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if accountID.Valid {
			id, _ := uuid.Parse(accountID.String)
			folder.AccountID = &id
		}
		if projectIDVal.Valid {
			id, _ := uuid.Parse(projectIDVal.String)
			folder.ProjectID = &id
		}
		if inheritedFrom.Valid {
			id, _ := uuid.Parse(inheritedFrom.String)
			folder.InheritedFrom = &id
		}
		if parentFolderID.Valid {
			id, _ := uuid.Parse(parentFolderID.String)
			folder.ParentFolderID = &id
		}

		folders = append(folders, &folder)
	}

	return folders, rows.Err()
}

// GetSyncedByProjectID gets only synced folders for a project
func (r *folderRepository) GetSyncedByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Folder, error) {
	query := `
		SELECT id, account_id, project_id, parent_folder_id, name, path, sync_status, folder_status,
			inherited_from, source_of_truth, inherit_permissions, display_order, created_by, created_at, updated_at
		FROM folders
		WHERE project_id = $1 AND sync_status = 'synced'
		ORDER BY display_order ASC, name ASC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []*domain.Folder
	for rows.Next() {
		var folder domain.Folder
		var accountID, projectIDVal, inheritedFrom, parentFolderID sql.NullString

		err := rows.Scan(
			&folder.ID,
			&accountID,
			&projectIDVal,
			&parentFolderID,
			&folder.Name,
			&folder.Path,
			&folder.SyncStatus,
			&folder.FolderStatus,
			&inheritedFrom,
			&folder.SourceOfTruth,
			&folder.InheritPermissions,
			&folder.DisplayOrder,
			&folder.CreatedBy,
			&folder.CreatedAt,
			&folder.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if accountID.Valid {
			id, _ := uuid.Parse(accountID.String)
			folder.AccountID = &id
		}
		if projectIDVal.Valid {
			id, _ := uuid.Parse(projectIDVal.String)
			folder.ProjectID = &id
		}
		if inheritedFrom.Valid {
			id, _ := uuid.Parse(inheritedFrom.String)
			folder.InheritedFrom = &id
		}
		if parentFolderID.Valid {
			id, _ := uuid.Parse(parentFolderID.String)
			folder.ParentFolderID = &id
		}

		folders = append(folders, &folder)
	}

	return folders, rows.Err()
}

// Update updates a folder
func (r *folderRepository) Update(ctx context.Context, folder *domain.Folder) error {
	query := `
		UPDATE folders
		SET name = $1, path = $2, sync_status = $3, folder_status = $4,
			inherited_from = $5, source_of_truth = $6, inherit_permissions = $7,
			parent_folder_id = $8, display_order = $9, updated_at = NOW()
		WHERE id = $10
	`

	var inheritedFrom, parentFolderID interface{}
	if folder.InheritedFrom != nil {
		inheritedFrom = *folder.InheritedFrom
	}
	if folder.ParentFolderID != nil {
		parentFolderID = *folder.ParentFolderID
	}

	_, err := r.db.DB().ExecContext(ctx, query,
		folder.Name,
		folder.Path,
		string(folder.SyncStatus),
		string(folder.FolderStatus),
		inheritedFrom,
		string(folder.SourceOfTruth),
		folder.InheritPermissions,
		parentFolderID,
		folder.DisplayOrder,
		folder.ID,
	)

	return err
}

// Delete deletes a folder
func (r *folderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM folders WHERE id = $1`
	_, err := r.db.DB().ExecContext(ctx, query, id)
	return err
}

// SyncFolderFromAccount syncs a folder from account to project
func (r *folderRepository) SyncFolderFromAccount(ctx context.Context, accountFolderID uuid.UUID, projectID uuid.UUID, accountID uuid.UUID, createdBy uuid.UUID) (*domain.Folder, error) {
	// Get account folder
	accountFolder, err := r.GetByID(ctx, accountFolderID)
	if err != nil {
		return nil, err
	}

	if !accountFolder.IsAccountLevel() {
		return nil, domain.NewAppError(domain.ErrCodeValidation, "Folder is not an account-level folder")
	}

	// Check if parent folder is already synced
	var projectParentID *uuid.UUID
	if accountFolder.ParentFolderID != nil {
		// Find project folder that inherits from the account parent folder
		query := `SELECT id FROM folders WHERE project_id = $1 AND inherited_from = $2`
		var id uuid.UUID
		err := r.db.DB().QueryRowContext(ctx, query, projectID, *accountFolder.ParentFolderID).Scan(&id)
		if err == nil {
			projectParentID = &id
		}
	}

	// Create synced folder in project
	syncedFolder := &domain.Folder{
		ID:                 uuid.New(),
		AccountID:          &accountID,
		ProjectID:          &projectID,
		Name:               accountFolder.Name,
		Path:               accountFolder.Path,
		SyncStatus:         domain.SyncStatusSynced,
		FolderStatus:       domain.FolderStatusReadOnly,
		InheritedFrom:      &accountFolderID,
		SourceOfTruth:      domain.SourceOfTruthAccount,
		InheritPermissions: accountFolder.InheritPermissions,
		ParentFolderID:     projectParentID,
		CreatedBy:          createdBy,
	}

	if err := r.Create(ctx, syncedFolder); err != nil {
		return nil, err
	}

	return syncedFolder, nil
}

// DetachFolder detaches a synced folder (makes it local editable copy)
func (r *folderRepository) DetachFolder(ctx context.Context, folderID uuid.UUID) error {
	folder, err := r.GetByID(ctx, folderID)
	if err != nil {
		return err
	}

	if !folder.IsSynced() {
		return domain.NewAppError(domain.ErrCodeValidation, "Folder is not synced")
	}

	folder.SyncStatus = domain.SyncStatusDetached
	folder.FolderStatus = domain.FolderStatusEditable
	folder.SourceOfTruth = domain.SourceOfTruthProject

	return r.Update(ctx, folder)
}

// ReSyncFolder re-syncs a detached folder with account
func (r *folderRepository) ReSyncFolder(ctx context.Context, folderID uuid.UUID) error {
	folder, err := r.GetByID(ctx, folderID)
	if err != nil {
		return err
	}

	if !folder.IsDetached() {
		return domain.NewAppError(domain.ErrCodeValidation, "Folder is not detached")
	}

	if folder.InheritedFrom == nil {
		return domain.NewAppError(domain.ErrCodeValidation, "Folder has no inherited source")
	}

	// Get account folder to sync latest changes
	accountFolder, err := r.GetByID(ctx, *folder.InheritedFrom)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeNotFound, "Account folder not found").WithError(err)
	}

	// Update folder to match account folder
	folder.Name = accountFolder.Name
	folder.Path = accountFolder.Path
	folder.SyncStatus = domain.SyncStatusSynced
	folder.FolderStatus = domain.FolderStatusReadOnly
	folder.SourceOfTruth = domain.SourceOfTruthAccount

	return r.Update(ctx, folder)
}

// MoveFolder moves a folder to a new parent and/or updates its display order
func (r *folderRepository) MoveFolder(ctx context.Context, folderID uuid.UUID, newParentFolderID *uuid.UUID, newDisplayOrder int) error {
	query := `
		UPDATE folders
		SET parent_folder_id = $1, display_order = $2, updated_at = NOW()
		WHERE id = $3
	`

	var parentID interface{}
	if newParentFolderID != nil {
		parentID = *newParentFolderID
	}

	_, err := r.db.DB().ExecContext(ctx, query, parentID, newDisplayOrder, folderID)
	return err
}

// UpdateFoldersOrder updates display order for multiple folders
func (r *folderRepository) UpdateFoldersOrder(ctx context.Context, folderOrders map[uuid.UUID]int) error {
	tx, err := r.db.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `UPDATE folders SET display_order = $1, updated_at = NOW() WHERE id = $2`
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for folderID, order := range folderOrders {
		_, err := stmt.ExecContext(ctx, order, folderID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// CountByUserID counts folders created by a user
func (r *folderRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM folders WHERE created_by = $1`
	var count int
	err := r.db.DB().QueryRowContext(ctx, query, userID).Scan(&count)
	return count, err
}

// ShareWithProjects shares a folder with multiple projects
func (r *folderRepository) ShareWithProjects(ctx context.Context, folderID uuid.UUID, projectIDs []uuid.UUID, sharedBy uuid.UUID) error {
	if len(projectIDs) == 0 {
		return nil
	}

	query := `
		INSERT INTO folder_project_shares (folder_id, project_id, shared_by, shared_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (folder_id, project_id) DO NOTHING
	`

	tx, err := r.db.DB().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		errStr := err.Error()
		// Check if it's a "table does not exist" error
		if strings.Contains(strings.ToLower(errStr), "does not exist") ||
			strings.Contains(strings.ToLower(errStr), "relation") ||
			strings.Contains(strings.ToLower(errStr), "table") {
			return fmt.Errorf("table folder_project_shares does not exist. Please run migration 008_folder_project_shares.sql: %w", err)
		}
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, projectID := range projectIDs {
		_, err := stmt.ExecContext(ctx, folderID, projectID, sharedBy)
		if err != nil {
			return fmt.Errorf("failed to insert share for project %s: %w", projectID.String(), err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// UnshareWithProject removes sharing of a folder with a specific project
func (r *folderRepository) UnshareWithProject(ctx context.Context, folderID uuid.UUID, projectID uuid.UUID) error {
	query := `DELETE FROM folder_project_shares WHERE folder_id = $1 AND project_id = $2`
	result, err := r.db.DB().ExecContext(ctx, query, folderID, projectID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// GetSharedProjects returns all projects that have access to a folder
func (r *folderRepository) GetSharedProjects(ctx context.Context, folderID uuid.UUID) ([]uuid.UUID, error) {
	// Check if table exists first (graceful handling)
	query := `
		SELECT project_id
		FROM folder_project_shares
		WHERE folder_id = $1
		ORDER BY shared_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, folderID)
	if err != nil {
		// Check if it's a "table does not exist" error
		errStr := err.Error()
		if strings.Contains(strings.ToLower(errStr), "does not exist") ||
			strings.Contains(strings.ToLower(errStr), "relation") ||
			strings.Contains(strings.ToLower(errStr), "table") {
			// Table doesn't exist yet - return empty slice (not an error)
			return []uuid.UUID{}, nil
		}
		return nil, fmt.Errorf("failed to query shared projects: %w", err)
	}
	defer rows.Close()

	var projectIDs []uuid.UUID
	for rows.Next() {
		var projectID uuid.UUID
		if err := rows.Scan(&projectID); err != nil {
			return nil, fmt.Errorf("failed to scan project ID: %w", err)
		}
		projectIDs = append(projectIDs, projectID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating shared projects: %w", err)
	}

	// Return empty slice if no projects are shared (not an error)
	if projectIDs == nil {
		return []uuid.UUID{}, nil
	}

	return projectIDs, nil
}

// IsSharedWithAnyProject checks if a folder is shared with any project
func (r *folderRepository) IsSharedWithAnyProject(ctx context.Context, folderID uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM folder_project_shares
			WHERE folder_id = $1
		)
	`

	var exists bool
	err := r.db.DB().QueryRowContext(ctx, query, folderID).Scan(&exists)
	if err != nil {
		// If table doesn't exist, return false (not shared)
		errStr := err.Error()
		if strings.Contains(strings.ToLower(errStr), "does not exist") ||
			strings.Contains(strings.ToLower(errStr), "relation") ||
			strings.Contains(strings.ToLower(errStr), "table") {
			return false, nil
		}
		return false, fmt.Errorf("failed to check if folder is shared: %w", err)
	}

	return exists, nil
}

// GetAvailableFoldersForProject returns account-level folders shared with a specific project
func (r *folderRepository) GetAvailableFoldersForProject(ctx context.Context, accountID uuid.UUID, projectID uuid.UUID) ([]*domain.Folder, error) {
	query := `
		SELECT DISTINCT f.id, f.account_id, f.project_id, f.parent_folder_id, f.name, f.path, 
			f.sync_status, f.folder_status, f.inherited_from, f.source_of_truth, 
			f.inherit_permissions, f.display_order, f.created_by, f.created_at, f.updated_at
		FROM folders f
		INNER JOIN folder_project_shares fps ON f.id = fps.folder_id
		WHERE f.account_id = $1 
			AND f.project_id IS NULL
			AND fps.project_id = $2
		ORDER BY f.name
	`

	rows, err := r.db.DB().QueryContext(ctx, query, accountID, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []*domain.Folder
	for rows.Next() {
		var folder domain.Folder
		var accountIDVal, projectIDVal, inheritedFromVal, parentFolderIDVal sql.NullString

		err := rows.Scan(
			&folder.ID,
			&accountIDVal,
			&projectIDVal,
			&parentFolderIDVal,
			&folder.Name,
			&folder.Path,
			&folder.SyncStatus,
			&folder.FolderStatus,
			&inheritedFromVal,
			&folder.SourceOfTruth,
			&folder.InheritPermissions,
			&folder.DisplayOrder,
			&folder.CreatedBy,
			&folder.CreatedAt,
			&folder.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if accountIDVal.Valid {
			id, _ := uuid.Parse(accountIDVal.String)
			folder.AccountID = &id
		}
		if projectIDVal.Valid {
			id, _ := uuid.Parse(projectIDVal.String)
			folder.ProjectID = &id
		}
		if inheritedFromVal.Valid {
			id, _ := uuid.Parse(inheritedFromVal.String)
			folder.InheritedFrom = &id
		}
		if parentFolderIDVal.Valid {
			id, _ := uuid.Parse(parentFolderIDVal.String)
			folder.ParentFolderID = &id
		}

		folders = append(folders, &folder)
	}

	return folders, rows.Err()
}
