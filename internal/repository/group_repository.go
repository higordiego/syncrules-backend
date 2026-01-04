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

// groupRepository implements GroupRepository
type groupRepository struct {
	db *database.PostgresDB
}

// NewGroupRepository creates a new group repository
func NewGroupRepository(db *database.PostgresDB) GroupRepository {
	return &groupRepository{db: db}
}

func (r *groupRepository) Create(ctx context.Context, group *domain.Group, accountIDs []uuid.UUID) error {
	// Start transaction
	tx, err := r.db.DB().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now()
	group.CreatedAt = now
	group.UpdatedAt = now

	// Use first account_id as the primary account reference
	var primaryAccountID uuid.UUID
	if len(accountIDs) > 0 {
		primaryAccountID = accountIDs[0]
	} else {
		return fmt.Errorf("at least one account ID is required")
	}

	query := `
		INSERT INTO groups (id, account_id, name, description, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err = tx.ExecContext(ctx, query,
		group.ID,
		primaryAccountID,
		group.Name,
		group.Description,
		group.CreatedBy,
		group.CreatedAt,
		group.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create group: %w", err)
	}

	// Insert group-account relationships
	if len(accountIDs) > 0 {
		insertRelQuery := `
			INSERT INTO group_accounts (group_id, account_id, created_at)
			VALUES ($1, $2, $3)
			ON CONFLICT (group_id, account_id) DO NOTHING
		`

		for _, accountID := range accountIDs {
			_, err = tx.ExecContext(ctx, insertRelQuery, group.ID, accountID, now)
			if err != nil {
				return fmt.Errorf("failed to link group to account: %w", err)
			}
		}
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *groupRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Group, error) {
	query := `
		SELECT id, account_id, name, description, created_by, created_at, updated_at
		FROM groups
		WHERE id = $1
	`

	group := &domain.Group{}
	var description sql.NullString
	var accountID uuid.UUID

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&group.ID,
		&accountID,
		&group.Name,
		&description,
		&group.CreatedBy,
		&group.CreatedAt,
		&group.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("group not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get group: %w", err)
	}

	if description.Valid {
		group.Description = &description.String
	}

	// Set primary account ID as first in the list
	group.AccountIDs = []uuid.UUID{accountID}

	// Load all account IDs from group_accounts table
	allAccountIDs, err := r.GetGroupAccountIDs(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get group account IDs: %w", err)
	}
	if len(allAccountIDs) > 0 {
		// Ensure primary account ID is in the list
		found := false
		for _, id := range allAccountIDs {
			if id == accountID {
				found = true
				break
			}
		}
		if found {
			group.AccountIDs = allAccountIDs
		} else {
			group.AccountIDs = append([]uuid.UUID{accountID}, allAccountIDs...)
		}
	}

	return group, nil
}

func (r *groupRepository) ListByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Group, error) {
	// Get groups that belong to this account (either directly via account_id or through group_accounts)
	query := `
		SELECT DISTINCT g.id, g.account_id, g.name, g.description, g.created_by, g.created_at, g.updated_at
		FROM groups g
		WHERE g.account_id = $1
		UNION
		SELECT DISTINCT g.id, g.account_id, g.name, g.description, g.created_by, g.created_at, g.updated_at
		FROM groups g
		INNER JOIN group_accounts ga ON g.id = ga.group_id
		WHERE ga.account_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to query groups: %w", err)
	}
	defer rows.Close()

	var groups []*domain.Group
	for rows.Next() {
		group := &domain.Group{}
		var description sql.NullString
		var primaryAccountID uuid.UUID

		err := rows.Scan(
			&group.ID,
			&primaryAccountID,
			&group.Name,
			&description,
			&group.CreatedBy,
			&group.CreatedAt,
			&group.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}

		if description.Valid {
			group.Description = &description.String
		}

		// Set primary account ID as first in the list
		group.AccountIDs = []uuid.UUID{primaryAccountID}

		// Load all account IDs from group_accounts table
		allAccountIDs, err := r.GetGroupAccountIDs(ctx, group.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get group account IDs: %w", err)
		}
		if len(allAccountIDs) > 0 {
			// Ensure primary account ID is in the list
			found := false
			for _, id := range allAccountIDs {
				if id == primaryAccountID {
					found = true
					break
				}
			}
			if found {
				group.AccountIDs = allAccountIDs
			} else {
				group.AccountIDs = append([]uuid.UUID{primaryAccountID}, allAccountIDs...)
			}
		}

		groups = append(groups, group)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate groups: %w", err)
	}

	return groups, nil
}

func (r *groupRepository) ListAll(ctx context.Context) ([]*domain.Group, error) {
	query := `
		SELECT id, account_id, name, description, created_by, created_at, updated_at
		FROM groups
		ORDER BY created_at ASC
	`

	rows, err := r.db.DB().QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query groups: %w", err)
	}
	defer rows.Close()

	var groups []*domain.Group
	for rows.Next() {
		group := &domain.Group{}
		var description sql.NullString
		var accountID uuid.UUID

		err := rows.Scan(
			&group.ID,
			&accountID,
			&group.Name,
			&description,
			&group.CreatedBy,
			&group.CreatedAt,
			&group.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}

		if description.Valid {
			group.Description = &description.String
		}

		// Set primary account ID as first in the list
		group.AccountIDs = []uuid.UUID{accountID}

		// Load all account IDs from group_accounts table
		allAccountIDs, err := r.GetGroupAccountIDs(ctx, group.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get group account IDs: %w", err)
		}
		if len(allAccountIDs) > 0 {
			// Ensure primary account ID is in the list
			found := false
			for _, id := range allAccountIDs {
				if id == accountID {
					found = true
					break
				}
			}
			if found {
				group.AccountIDs = allAccountIDs
			} else {
				group.AccountIDs = append([]uuid.UUID{accountID}, allAccountIDs...)
			}
		}

		groups = append(groups, group)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate groups: %w", err)
	}

	return groups, nil
}

func (r *groupRepository) Update(ctx context.Context, group *domain.Group) error {
	query := `
		UPDATE groups
		SET name = $1, description = $2, updated_at = $3
		WHERE id = $4
	`

	group.UpdatedAt = time.Now()

	result, err := r.db.DB().ExecContext(ctx, query,
		group.Name,
		group.Description,
		group.UpdatedAt,
		group.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update group: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("group not found")
	}

	return nil
}

func (r *groupRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM groups
		WHERE id = $1
	`

	result, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("group not found")
	}

	return nil
}

func (r *groupRepository) AddMember(ctx context.Context, member *domain.GroupMember) error {
	query := `
		INSERT INTO group_members (id, group_id, user_id, added_by, added_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	member.AddedAt = time.Now()

	_, err := r.db.DB().ExecContext(ctx, query,
		member.ID,
		member.GroupID,
		member.UserID,
		member.AddedBy,
		member.AddedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to add group member: %w", err)
	}

	return nil
}

func (r *groupRepository) RemoveMember(ctx context.Context, groupID, userID uuid.UUID) error {
	query := `
		DELETE FROM group_members
		WHERE group_id = $1 AND user_id = $2
	`

	result, err := r.db.DB().ExecContext(ctx, query, groupID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove group member: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("group member not found")
	}

	return nil
}

func (r *groupRepository) ListMembersByGroupID(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMember, error) {
	query := `
		SELECT 
			gm.id, 
			gm.group_id, 
			gm.user_id, 
			gm.added_by, 
			gm.added_at,
			u.name,
			u.email,
			u.picture
		FROM group_members gm
		INNER JOIN users u ON gm.user_id = u.id
		WHERE gm.group_id = $1 AND u.deleted_at IS NULL
		ORDER BY gm.added_at ASC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to query group members: %w", err)
	}
	defer rows.Close()

	var members []*domain.GroupMember
	for rows.Next() {
		member := &domain.GroupMember{}
		var userName sql.NullString
		var userEmail sql.NullString
		var userPicture sql.NullString

		err := rows.Scan(
			&member.ID,
			&member.GroupID,
			&member.UserID,
			&member.AddedBy,
			&member.AddedAt,
			&userName,
			&userEmail,
			&userPicture,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group member: %w", err)
		}

		if userName.Valid {
			member.UserName = userName.String
		}
		if userEmail.Valid {
			member.UserEmail = userEmail.String
		}
		if userPicture.Valid {
			member.UserPicture = userPicture.String
		}

		members = append(members, member)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate group members: %w", err)
	}

	return members, nil
}

func (r *groupRepository) AddGroupToAccount(ctx context.Context, groupID, accountID uuid.UUID) error {
	query := `
		INSERT INTO group_accounts (group_id, account_id, created_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (group_id, account_id) DO NOTHING
	`

	_, err := r.db.DB().ExecContext(ctx, query, groupID, accountID)
	if err != nil {
		return fmt.Errorf("failed to add group to account: %w", err)
	}

	return nil
}

func (r *groupRepository) RemoveGroupFromAccount(ctx context.Context, groupID, accountID uuid.UUID) error {
	query := `
		DELETE FROM group_accounts
		WHERE group_id = $1 AND account_id = $2
	`

	result, err := r.db.DB().ExecContext(ctx, query, groupID, accountID)
	if err != nil {
		return fmt.Errorf("failed to remove group from account: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("group-account relationship not found")
	}

	return nil
}

func (r *groupRepository) GetGroupAccountIDs(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error) {
	query := `
		SELECT account_id
		FROM group_accounts
		WHERE group_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to query group account IDs: %w", err)
	}
	defer rows.Close()

	var accountIDs []uuid.UUID
	for rows.Next() {
		var accountID uuid.UUID
		err := rows.Scan(&accountID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account ID: %w", err)
		}
		accountIDs = append(accountIDs, accountID)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate account IDs: %w", err)
	}

	return accountIDs, nil
}

func (r *groupRepository) SetGroupAccounts(ctx context.Context, groupID uuid.UUID, accountIDs []uuid.UUID) error {
	// Start transaction
	tx, err := r.db.DB().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Update primary account_id in groups table (use first account ID)
	if len(accountIDs) == 0 {
		return fmt.Errorf("at least one account ID is required")
	}
	primaryAccountID := accountIDs[0]

	updatePrimaryQuery := `UPDATE groups SET account_id = $1 WHERE id = $2`
	_, err = tx.ExecContext(ctx, updatePrimaryQuery, primaryAccountID, groupID)
	if err != nil {
		return fmt.Errorf("failed to update primary account_id: %w", err)
	}

	// Delete existing relationships
	deleteQuery := `DELETE FROM group_accounts WHERE group_id = $1`
	_, err = tx.ExecContext(ctx, deleteQuery, groupID)
	if err != nil {
		return fmt.Errorf("failed to delete existing group-account relationships: %w", err)
	}

	// Insert new relationships
	insertQuery := `
		INSERT INTO group_accounts (group_id, account_id, created_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (group_id, account_id) DO NOTHING
	`

	for _, accountID := range accountIDs {
		_, err = tx.ExecContext(ctx, insertQuery, groupID, accountID)
		if err != nil {
			return fmt.Errorf("failed to link group to account: %w", err)
		}
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
