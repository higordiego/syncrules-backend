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

// AccountRepository defines the interface for account operations
type AccountRepository interface {
	Create(ctx context.Context, account *domain.Account) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Account, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Account, error)
	Update(ctx context.Context, account *domain.Account) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddMember(ctx context.Context, member *domain.AccountMember) error
	GetMembers(ctx context.Context, accountID uuid.UUID) ([]*domain.AccountMember, error)
	GetMember(ctx context.Context, accountID, userID uuid.UUID) (*domain.AccountMember, error)
	SearchMembersByEmail(ctx context.Context, accountID uuid.UUID, emailQuery string) ([]*domain.AccountMember, error) // Search members by email (partial match)
	RemoveMember(ctx context.Context, accountID, userID uuid.UUID) error
	UpdateMemberRole(ctx context.Context, accountID, userID uuid.UUID, role domain.AccountRole) error
}

// accountRepository implements AccountRepository
type accountRepository struct {
	db *database.PostgresDB
}

// NewAccountRepository creates a new account repository
func NewAccountRepository(db *database.PostgresDB) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) Create(ctx context.Context, account *domain.Account) error {
	query := `
		INSERT INTO accounts (id, name, slug, created_by, plan, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	now := time.Now()
	account.CreatedAt = now
	account.UpdatedAt = now

	_, err := r.db.DB().ExecContext(ctx, query,
		account.ID,
		account.Name,
		account.Slug,
		account.CreatedBy,
		account.Plan,
		account.CreatedAt,
		account.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	// Add creator as owner member
	member := &domain.AccountMember{
		ID:        uuid.New(),
		AccountID: account.ID,
		UserID:    account.CreatedBy,
		Role:      domain.AccountRoleOwner,
		CreatedAt: now,
	}
	if err := r.AddMember(ctx, member); err != nil {
		return fmt.Errorf("failed to add creator as owner: %w", err)
	}

	return nil
}

func (r *accountRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	query := `
		SELECT id, name, slug, created_by, plan, created_at, updated_at, deleted_at
		FROM accounts
		WHERE id = $1 AND deleted_at IS NULL
	`

	account := &domain.Account{}
	var deletedAt sql.NullTime

	err := r.db.DB().QueryRowContext(ctx, query, id).Scan(
		&account.ID,
		&account.Name,
		&account.Slug,
		&account.CreatedBy,
		&account.Plan,
		&account.CreatedAt,
		&account.UpdatedAt,
		&deletedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	if deletedAt.Valid {
		account.DeletedAt = &deletedAt.Time
	}

	return account, nil
}

func (r *accountRepository) GetBySlug(ctx context.Context, slug string) (*domain.Account, error) {
	query := `
		SELECT id, name, slug, created_by, plan, created_at, updated_at, deleted_at
		FROM accounts
		WHERE slug = $1 AND deleted_at IS NULL
	`

	account := &domain.Account{}
	var deletedAt sql.NullTime

	err := r.db.DB().QueryRowContext(ctx, query, slug).Scan(
		&account.ID,
		&account.Name,
		&account.Slug,
		&account.CreatedBy,
		&account.Plan,
		&account.CreatedAt,
		&account.UpdatedAt,
		&deletedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	if deletedAt.Valid {
		account.DeletedAt = &deletedAt.Time
	}

	return account, nil
}

func (r *accountRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Account, error) {
	query := `
		SELECT a.id, a.name, a.slug, a.created_by, a.plan, a.created_at, a.updated_at, a.deleted_at
		FROM accounts a
		INNER JOIN account_members am ON a.id = am.account_id
		WHERE am.user_id = $1 AND a.deleted_at IS NULL
		ORDER BY a.created_at DESC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query accounts: %w", err)
	}
	defer rows.Close()

	var accounts []*domain.Account
	for rows.Next() {
		account := &domain.Account{}
		var deletedAt sql.NullTime

		err := rows.Scan(
			&account.ID,
			&account.Name,
			&account.Slug,
			&account.CreatedBy,
			&account.Plan,
			&account.CreatedAt,
			&account.UpdatedAt,
			&deletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account: %w", err)
		}

		if deletedAt.Valid {
			account.DeletedAt = &deletedAt.Time
		}

		accounts = append(accounts, account)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate accounts: %w", err)
	}

	return accounts, nil
}

func (r *accountRepository) Update(ctx context.Context, account *domain.Account) error {
	query := `
		UPDATE accounts
		SET name = $1, slug = $2, plan = $3, updated_at = $4
		WHERE id = $5 AND deleted_at IS NULL
	`

	account.UpdatedAt = time.Now()

	result, err := r.db.DB().ExecContext(ctx, query,
		account.Name,
		account.Slug,
		account.Plan,
		account.UpdatedAt,
		account.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update account: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("account not found")
	}

	return nil
}

func (r *accountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE accounts
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.DB().ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete account: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("account not found")
	}

	return nil
}

func (r *accountRepository) AddMember(ctx context.Context, member *domain.AccountMember) error {
	query := `
		INSERT INTO account_members (id, account_id, user_id, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (account_id, user_id) DO UPDATE SET role = $4
	`

	member.CreatedAt = time.Now()

	_, err := r.db.DB().ExecContext(ctx, query,
		member.ID,
		member.AccountID,
		member.UserID,
		member.Role,
		member.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}

	return nil
}

func (r *accountRepository) GetMembers(ctx context.Context, accountID uuid.UUID) ([]*domain.AccountMember, error) {
	query := `
		SELECT 
			am.id, 
			am.account_id, 
			am.user_id, 
			am.role, 
			am.created_at,
			u.name,
			u.email,
			u.picture
		FROM account_members am
		INNER JOIN users u ON am.user_id = u.id
		WHERE am.account_id = $1 AND u.deleted_at IS NULL
		ORDER BY am.created_at ASC
	`

	rows, err := r.db.DB().QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to query members: %w", err)
	}
	defer rows.Close()

	var members []*domain.AccountMember
	for rows.Next() {
		member := &domain.AccountMember{}
		var userName sql.NullString
		var userEmail sql.NullString
		var userPicture sql.NullString

		err := rows.Scan(
			&member.ID,
			&member.AccountID,
			&member.UserID,
			&member.Role,
			&member.CreatedAt,
			&userName,
			&userEmail,
			&userPicture,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}

		// Preencher informações do usuário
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
		return nil, fmt.Errorf("failed to iterate members: %w", err)
	}

	return members, nil
}

func (r *accountRepository) GetMember(ctx context.Context, accountID, userID uuid.UUID) (*domain.AccountMember, error) {
	query := `
		SELECT id, account_id, user_id, role, created_at
		FROM account_members
		WHERE account_id = $1 AND user_id = $2
	`

	member := &domain.AccountMember{}
	err := r.db.DB().QueryRowContext(ctx, query, accountID, userID).Scan(
		&member.ID,
		&member.AccountID,
		&member.UserID,
		&member.Role,
		&member.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("member not found: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get member: %w", err)
	}

	return member, nil
}

func (r *accountRepository) SearchMembersByEmail(ctx context.Context, accountID uuid.UUID, emailQuery string) ([]*domain.AccountMember, error) {
	query := `
		SELECT 
			am.id, 
			am.account_id, 
			am.user_id, 
			am.role, 
			am.created_at,
			u.name,
			u.email,
			u.picture
		FROM account_members am
		INNER JOIN users u ON am.user_id = u.id
		WHERE am.account_id = $1 
			AND u.deleted_at IS NULL
			AND (LOWER(u.email) LIKE LOWER($2) OR LOWER(u.name) LIKE LOWER($2))
		ORDER BY u.email ASC
		LIMIT 50
	`

	emailPattern := "%" + emailQuery + "%"
	rows, err := r.db.DB().QueryContext(ctx, query, accountID, emailPattern)
	if err != nil {
		return nil, fmt.Errorf("failed to query members: %w", err)
	}
	defer rows.Close()

	var members []*domain.AccountMember
	for rows.Next() {
		member := &domain.AccountMember{}
		var userName sql.NullString
		var userEmail sql.NullString
		var userPicture sql.NullString

		err := rows.Scan(
			&member.ID,
			&member.AccountID,
			&member.UserID,
			&member.Role,
			&member.CreatedAt,
			&userName,
			&userEmail,
			&userPicture,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}

		// Preencher informações do usuário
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
		return nil, fmt.Errorf("failed to iterate members: %w", err)
	}

	return members, nil
}

func (r *accountRepository) RemoveMember(ctx context.Context, accountID, userID uuid.UUID) error {
	query := `
		DELETE FROM account_members
		WHERE account_id = $1 AND user_id = $2
	`

	result, err := r.db.DB().ExecContext(ctx, query, accountID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("member not found")
	}

	return nil
}

func (r *accountRepository) UpdateMemberRole(ctx context.Context, accountID, userID uuid.UUID, role domain.AccountRole) error {
	query := `
		UPDATE account_members
		SET role = $1
		WHERE account_id = $2 AND user_id = $3
	`

	result, err := r.db.DB().ExecContext(ctx, query, role, accountID, userID)
	if err != nil {
		return fmt.Errorf("failed to update member role: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("member not found")
	}

	return nil
}
