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

// ruleRepository implements RuleRepository
type ruleRepository struct {
	db *database.PostgresDB
}

// NewRuleRepository creates a new rule repository
func NewRuleRepository(db *database.PostgresDB) RuleRepository {
	return &ruleRepository{db: db}
}

// Create creates a new rule
func (r *ruleRepository) Create(ctx context.Context, rule *domain.Rule) error {
	query := `
		INSERT INTO rules (
			id, account_id, project_id, folder_id, name, path, content, size, display_order, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), NOW())
	`

	var projectID interface{}
	if rule.ProjectID != nil {
		projectID = *rule.ProjectID
	}

	// Calculate size (metrics only)
	size := len(rule.Content)
	displayOrder := 0 // Default

	now := time.Now()
	rule.CreatedAt = now
	rule.UpdatedAt = now

	_, err := r.db.DB().ExecContext(ctx, query,
		rule.ID,
		rule.AccountID,
		projectID,
		rule.FolderID,
		rule.Name,
		rule.Path,
		rule.Content,
		size,
		displayOrder,
		rule.CreatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to create rule: %w", err)
	}

	return nil
}

// GetByID gets a rule by ID
func (r *ruleRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
	query := `
		SELECT id, account_id, project_id, folder_id, name, path, content, size, display_order, created_by, created_at, updated_at, deleted_at
		FROM rules
		WHERE id = $1 AND deleted_at IS NULL
	`

	var rule domain.Rule
	var folderID sql.NullString
	var projectID sql.NullString
	var deletedAt sql.NullTime
	var size int
	var displayOrder int

	// Scan all 13 columns
	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&rule.ID,        // 1: id
		&rule.AccountID, // 2: account_id
		&projectID,      // 3: project_id
		&folderID,       // 4: folder_id
		&rule.Name,      // 5: name
		&rule.Path,      // 6: path
		&rule.Content,   // 7: content
		&size,           // 8: size
		&displayOrder,   // 9: display_order
		&rule.CreatedBy, // 10: created_by
		&rule.CreatedAt, // 11: created_at
		&rule.UpdatedAt, // 12: updated_at
		&deletedAt,      // 13: deleted_at
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("rule not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get rule: %w", err)
	}

	if projectID.Valid {
		parsedID, err := uuid.Parse(projectID.String)
		if err == nil {
			rule.ProjectID = &parsedID
		}
	}

	if folderID.Valid {
		parsedID, err := uuid.Parse(folderID.String)
		if err == nil {
			rule.FolderID = &parsedID
		}
	}

	if deletedAt.Valid {
		rule.DeletedAt = &deletedAt.Time
	}

	return &rule, nil
}

// GetByAccountID gets all rules for an account
func (r *ruleRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Rule, error) {
	query := `
		SELECT id, account_id, project_id, folder_id, name, path, content, size, display_order, created_by, created_at, updated_at, deleted_at
		FROM rules
		WHERE account_id = $1 AND deleted_at IS NULL
		ORDER BY display_order ASC, created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to query rules: %w", err)
	}
	defer rows.Close()

	var rules []*domain.Rule
	for rows.Next() {
		var rule domain.Rule
		var projectID sql.NullString
		var folderID sql.NullString
		var deletedAt sql.NullTime
		var size int
		var displayOrder int

		err := rows.Scan(
			&rule.ID,        // 1: id
			&rule.AccountID, // 2: account_id
			&projectID,      // 3: project_id
			&folderID,       // 4: folder_id
			&rule.Name,      // 5: name
			&rule.Path,      // 6: path
			&rule.Content,   // 7: content
			&size,           // 8: size
			&displayOrder,   // 9: display_order
			&rule.CreatedBy, // 10: created_by
			&rule.CreatedAt, // 11: created_at
			&rule.UpdatedAt, // 12: updated_at
			&deletedAt,      // 13: deleted_at
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rule: %w", err)
		}

		if projectID.Valid {
			id, _ := uuid.Parse(projectID.String)
			rule.ProjectID = &id
		}
		if folderID.Valid {
			id, _ := uuid.Parse(folderID.String)
			rule.FolderID = &id
		}
		if deletedAt.Valid {
			rule.DeletedAt = &deletedAt.Time
		}

		rules = append(rules, &rule)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rules: %w", err)
	}

	return rules, nil
}

// GetByProjectID gets all rules for a project (including rules from shared account-level folders)
func (r *ruleRepository) GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Rule, error) {
	query := `
		SELECT DISTINCT r.id, r.account_id, r.project_id, r.folder_id, r.name, r.path, r.content, r.size, r.display_order, r.created_by, r.created_at, r.updated_at, r.deleted_at
		FROM (
			SELECT r.id, r.account_id, r.project_id, r.folder_id, r.name, r.path, r.content, r.size, r.display_order, r.created_by, r.created_at, r.updated_at, r.deleted_at
			FROM rules r
			WHERE r.project_id = $1 AND r.deleted_at IS NULL
			UNION
			SELECT r.id, r.account_id, r.project_id, r.folder_id, r.name, r.path, r.content, r.size, r.display_order, r.created_by, r.created_at, r.updated_at, r.deleted_at
			FROM rules r
			INNER JOIN folders f ON r.folder_id = f.id
			INNER JOIN folder_project_shares fps ON f.id = fps.folder_id
			WHERE fps.project_id = $1 AND f.project_id IS NULL AND r.deleted_at IS NULL
		) r
		ORDER BY r.display_order ASC, r.created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to query rules: %w", err)
	}
	defer rows.Close()

	var rules []*domain.Rule
	for rows.Next() {
		var rule domain.Rule
		// account_id is scanned directly into rule.AccountID
		var projectIDVal sql.NullString
		var folderID sql.NullString
		var deletedAt sql.NullTime
		var size int
		var displayOrder int

		// Scan all 13 columns
		err := rows.Scan(
			&rule.ID,        // 1: id
			&rule.AccountID, // 2: account_id
			&projectIDVal,   // 3: project_id
			&folderID,       // 4: folder_id
			&rule.Name,      // 5: name
			&rule.Path,      // 6: path
			&rule.Content,   // 7: content
			&size,           // 8: size
			&displayOrder,   // 9: display_order
			&rule.CreatedBy, // 10: created_by
			&rule.CreatedAt, // 11: created_at
			&rule.UpdatedAt, // 12: updated_at
			&deletedAt,      // 13: deleted_at
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rule: %w", err)
		}

		if projectIDVal.Valid {
			id, _ := uuid.Parse(projectIDVal.String)
			rule.ProjectID = &id
		}
		if folderID.Valid {
			id, _ := uuid.Parse(folderID.String)
			rule.FolderID = &id
		}
		if deletedAt.Valid {
			rule.DeletedAt = &deletedAt.Time
		}

		rules = append(rules, &rule)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rules: %w", err)
	}

	return rules, nil
}

// GetByFolderID gets all rules for a folder
func (r *ruleRepository) GetByFolderID(ctx context.Context, folderID uuid.UUID) ([]*domain.Rule, error) {
	query := `
		SELECT id, account_id, project_id, folder_id, name, path, content, size, display_order, created_by, created_at, updated_at, deleted_at
		FROM rules
		WHERE folder_id = $1 AND deleted_at IS NULL
		ORDER BY display_order ASC, created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, folderID)
	if err != nil {
		return nil, fmt.Errorf("failed to query rules: %w", err)
	}
	defer rows.Close()

	var rules []*domain.Rule
	for rows.Next() {
		var rule domain.Rule
		var projectID sql.NullString
		var folderIDVal sql.NullString
		var deletedAt sql.NullTime
		var size int
		var displayOrder int

		// Scan all 13 columns
		err := rows.Scan(
			&rule.ID,        // 1: id
			&rule.AccountID, // 2: account_id
			&projectID,      // 3: project_id
			&folderIDVal,    // 4: folder_id
			&rule.Name,      // 5: name
			&rule.Path,      // 6: path
			&rule.Content,   // 7: content
			&size,           // 8: size
			&displayOrder,   // 9: display_order
			&rule.CreatedBy, // 10: created_by
			&rule.CreatedAt, // 11: created_at
			&rule.UpdatedAt, // 12: updated_at
			&deletedAt,      // 13: deleted_at
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rule: %w", err)
		}

		if projectID.Valid {
			id, _ := uuid.Parse(projectID.String)
			rule.ProjectID = &id
		}
		if folderIDVal.Valid {
			id, _ := uuid.Parse(folderIDVal.String)
			rule.FolderID = &id
		}
		if deletedAt.Valid {
			rule.DeletedAt = &deletedAt.Time
		}

		rules = append(rules, &rule)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rules: %w", err)
	}

	return rules, nil
}

// Update updates a rule
func (r *ruleRepository) Update(ctx context.Context, rule *domain.Rule) error {
	query := `
		UPDATE rules
		SET name = $2, path = $3, content = $4, size = $5, display_order = $6, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	// Calculate size (metrics only)
	size := len(rule.Content)
	displayOrder := 0 // default

	rule.UpdatedAt = time.Now()

	_, err := r.db.DB().ExecContext(ctx, query,
		rule.ID,
		rule.Name,
		rule.Path,
		rule.Content,
		size,
		displayOrder,
	)

	if err != nil {
		return fmt.Errorf("failed to update rule: %w", err)
	}

	return nil
}

// Delete soft deletes a rule
func (r *ruleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE rules
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete rule: %w", err)
	}

	return nil
}

// MoveRule moves a rule to a new folder and/or updates its display order
func (r *ruleRepository) MoveRule(ctx context.Context, ruleID uuid.UUID, newFolderID *uuid.UUID, newDisplayOrder int) error {
	query := `
		UPDATE rules
		SET folder_id = $1, display_order = $2, updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
	`

	_, err := r.db.DB().ExecContext(ctx, query, newFolderID, newDisplayOrder, ruleID)
	if err != nil {
		return fmt.Errorf("failed to move rule: %w", err)
	}
	return nil
}

// UpdateRulesOrder updates display order for multiple rules
func (r *ruleRepository) UpdateRulesOrder(ctx context.Context, ruleOrders map[uuid.UUID]int) error {
	tx, err := r.db.DB().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	query := `UPDATE rules SET display_order = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for ruleID, order := range ruleOrders {
		_, err := stmt.ExecContext(ctx, order, ruleID)
		if err != nil {
			return fmt.Errorf("failed to update rule order: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// CountByUserID counts rules created by a user
func (r *ruleRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM rules WHERE created_by = $1 AND deleted_at IS NULL`
	var count int
	err := r.db.DB().QueryRowContext(ctx, query, userID).Scan(&count)
	return count, err
}
