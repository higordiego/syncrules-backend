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

// inviteRepository implements InviteRepository
type inviteRepository struct {
	db *database.PostgresDB
}

// NewInviteRepository creates a new invite repository
func NewInviteRepository(db *database.PostgresDB) InviteRepository {
	return &inviteRepository{db: db}
}

func (r *inviteRepository) Create(ctx context.Context, invite *domain.Invite) error {
	query := `
		INSERT INTO invites (id, email, account_id, group_id, role, invited_by, status, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	now := time.Now()
	invite.CreatedAt = now
	invite.UpdatedAt = now

	_, err := r.db.DB().ExecContext(ctx, query,
		invite.ID,
		invite.Email,
		invite.AccountID,
		invite.GroupID,
		invite.Role,
		invite.InvitedBy,
		invite.Status,
		invite.ExpiresAt,
		invite.CreatedAt,
		invite.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create invite: %w", err)
	}

	return nil
}

func (r *inviteRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Invite, error) {
	query := `
		SELECT id, email, account_id, group_id, role, invited_by, status, expires_at, accepted_at, created_at, updated_at
		FROM invites
		WHERE id = $1
	`

	invite := &domain.Invite{}
	var accountID sql.NullString
	var groupID sql.NullString
	var acceptedAt sql.NullTime

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&invite.ID,
		&invite.Email,
		&accountID,
		&groupID,
		&invite.Role,
		&invite.InvitedBy,
		&invite.Status,
		&invite.ExpiresAt,
		&acceptedAt,
		&invite.CreatedAt,
		&invite.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invite not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get invite: %w", err)
	}

	if accountID.Valid {
		parsedID, _ := uuid.Parse(accountID.String)
		invite.AccountID = &parsedID
	}
	if groupID.Valid {
		parsedID, _ := uuid.Parse(groupID.String)
		invite.GroupID = &parsedID
	}
	if acceptedAt.Valid {
		invite.AcceptedAt = &acceptedAt.Time
	}

	return invite, nil
}

func (r *inviteRepository) GetByEmail(ctx context.Context, email string) ([]*domain.Invite, error) {
	query := `
		SELECT id, email, account_id, group_id, role, invited_by, status, expires_at, accepted_at, created_at, updated_at
		FROM invites
		WHERE email = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, email)
	if err != nil {
		return nil, fmt.Errorf("failed to query invites: %w", err)
	}
	defer rows.Close()

	var invites []*domain.Invite
	for rows.Next() {
		invite := &domain.Invite{}
		var accountID sql.NullString
		var groupID sql.NullString
		var acceptedAt sql.NullTime

		err := rows.Scan(
			&invite.ID,
			&invite.Email,
			&accountID,
			&groupID,
			&invite.Role,
			&invite.InvitedBy,
			&invite.Status,
			&invite.ExpiresAt,
			&acceptedAt,
			&invite.CreatedAt,
			&invite.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan invite: %w", err)
		}

		if accountID.Valid {
			parsedID, _ := uuid.Parse(accountID.String)
			invite.AccountID = &parsedID
		}
		if groupID.Valid {
			parsedID, _ := uuid.Parse(groupID.String)
			invite.GroupID = &parsedID
		}
		if acceptedAt.Valid {
			invite.AcceptedAt = &acceptedAt.Time
		}

		invites = append(invites, invite)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate invites: %w", err)
	}

	return invites, nil
}

func (r *inviteRepository) GetPendingByEmail(ctx context.Context, email string) ([]*domain.Invite, error) {
	query := `
		SELECT id, email, account_id, group_id, role, invited_by, status, expires_at, accepted_at, created_at, updated_at
		FROM invites
		WHERE email = $1 AND status = 'pending' AND expires_at > NOW()
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, email)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending invites: %w", err)
	}
	defer rows.Close()

	var invites []*domain.Invite
	for rows.Next() {
		invite := &domain.Invite{}
		var accountID sql.NullString
		var groupID sql.NullString
		var acceptedAt sql.NullTime

		err := rows.Scan(
			&invite.ID,
			&invite.Email,
			&accountID,
			&groupID,
			&invite.Role,
			&invite.InvitedBy,
			&invite.Status,
			&invite.ExpiresAt,
			&acceptedAt,
			&invite.CreatedAt,
			&invite.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan invite: %w", err)
		}

		if accountID.Valid {
			parsedID, _ := uuid.Parse(accountID.String)
			invite.AccountID = &parsedID
		}
		if groupID.Valid {
			parsedID, _ := uuid.Parse(groupID.String)
			invite.GroupID = &parsedID
		}
		if acceptedAt.Valid {
			invite.AcceptedAt = &acceptedAt.Time
		}

		invites = append(invites, invite)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate invites: %w", err)
	}

	return invites, nil
}

func (r *inviteRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Invite, error) {
	query := `
		SELECT id, email, account_id, group_id, role, invited_by, status, expires_at, accepted_at, created_at, updated_at
		FROM invites
		WHERE account_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to query invites: %w", err)
	}
	defer rows.Close()

	var invites []*domain.Invite
	for rows.Next() {
		invite := &domain.Invite{}
		var accountIDVal sql.NullString
		var groupID sql.NullString
		var acceptedAt sql.NullTime

		err := rows.Scan(
			&invite.ID,
			&invite.Email,
			&accountIDVal,
			&groupID,
			&invite.Role,
			&invite.InvitedBy,
			&invite.Status,
			&invite.ExpiresAt,
			&acceptedAt,
			&invite.CreatedAt,
			&invite.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan invite: %w", err)
		}

		if accountIDVal.Valid {
			parsedID, _ := uuid.Parse(accountIDVal.String)
			invite.AccountID = &parsedID
		}
		if groupID.Valid {
			parsedID, _ := uuid.Parse(groupID.String)
			invite.GroupID = &parsedID
		}
		if acceptedAt.Valid {
			invite.AcceptedAt = &acceptedAt.Time
		}

		invites = append(invites, invite)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate invites: %w", err)
	}

	return invites, nil
}

func (r *inviteRepository) GetByGroupID(ctx context.Context, groupID uuid.UUID) ([]*domain.Invite, error) {
	query := `
		SELECT id, email, account_id, group_id, role, invited_by, status, expires_at, accepted_at, created_at, updated_at
		FROM invites
		WHERE group_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to query invites: %w", err)
	}
	defer rows.Close()

	var invites []*domain.Invite
	for rows.Next() {
		invite := &domain.Invite{}
		var accountID sql.NullString
		var groupIDVal sql.NullString
		var acceptedAt sql.NullTime

		err := rows.Scan(
			&invite.ID,
			&invite.Email,
			&accountID,
			&groupIDVal,
			&invite.Role,
			&invite.InvitedBy,
			&invite.Status,
			&invite.ExpiresAt,
			&acceptedAt,
			&invite.CreatedAt,
			&invite.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan invite: %w", err)
		}

		if accountID.Valid {
			parsedID, _ := uuid.Parse(accountID.String)
			invite.AccountID = &parsedID
		}
		if groupIDVal.Valid {
			parsedID, _ := uuid.Parse(groupIDVal.String)
			invite.GroupID = &parsedID
		}
		if acceptedAt.Valid {
			invite.AcceptedAt = &acceptedAt.Time
		}

		invites = append(invites, invite)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate invites: %w", err)
	}

	return invites, nil
}

func (r *inviteRepository) Update(ctx context.Context, invite *domain.Invite) error {
	query := `
		UPDATE invites
		SET status = $1, accepted_at = $2, updated_at = $3
		WHERE id = $4
	`

	invite.UpdatedAt = time.Now()

	result, err := r.db.DB().ExecContext(ctx, query,
		invite.Status,
		invite.AcceptedAt,
		invite.UpdatedAt,
		invite.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update invite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("invite not found")
	}

	return nil
}

func (r *inviteRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM invites
		WHERE id = $1
	`

	result, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete invite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("invite not found")
	}

	return nil
}

func (r *inviteRepository) AcceptInvite(ctx context.Context, inviteID uuid.UUID) error {
	query := `
		UPDATE invites
		SET status = 'accepted', accepted_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND status = 'pending' AND expires_at > NOW()
	`

	result, err := r.db.DB().ExecContext(ctx, query, inviteID)
	if err != nil {
		return fmt.Errorf("failed to accept invite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("invite not found or cannot be accepted")
	}

	return nil
}

func (r *inviteRepository) GetPendingByUserEmail(ctx context.Context, email string) ([]*domain.Invite, error) {
	query := `
		SELECT id, email, account_id, group_id, role, invited_by, status, expires_at, accepted_at, created_at, updated_at
		FROM invites
		WHERE email = $1 AND status = 'pending' AND expires_at > NOW()
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, email)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending invites: %w", err)
	}
	defer rows.Close()

	var invites []*domain.Invite
	for rows.Next() {
		invite := &domain.Invite{}
		var accountID sql.NullString
		var groupID sql.NullString
		var acceptedAt sql.NullTime

		err := rows.Scan(
			&invite.ID,
			&invite.Email,
			&accountID,
			&groupID,
			&invite.Role,
			&invite.InvitedBy,
			&invite.Status,
			&invite.ExpiresAt,
			&acceptedAt,
			&invite.CreatedAt,
			&invite.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan invite: %w", err)
		}

		if accountID.Valid {
			parsedID, _ := uuid.Parse(accountID.String)
			invite.AccountID = &parsedID
		}
		if groupID.Valid {
			parsedID, _ := uuid.Parse(groupID.String)
			invite.GroupID = &parsedID
		}
		if acceptedAt.Valid {
			invite.AcceptedAt = &acceptedAt.Time
		}

		invites = append(invites, invite)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate invites: %w", err)
	}

	return invites, nil
}

func (r *inviteRepository) RejectInvite(ctx context.Context, inviteID uuid.UUID) error {
	query := `
		UPDATE invites
		SET status = 'cancelled', updated_at = NOW()
		WHERE id = $1 AND status = 'pending'
	`

	result, err := r.db.DB().ExecContext(ctx, query, inviteID)
	if err != nil {
		return fmt.Errorf("failed to reject invite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("invite not found or cannot be rejected")
	}

	return nil
}
