package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockAccountRepository is a mock implementation of AccountRepository
type MockAccountRepository struct {
	Accounts map[uuid.UUID]*domain.Account
	Members  map[uuid.UUID]map[uuid.UUID]*domain.AccountMember
	Error    error
}

// NewMockAccountRepository creates a new mock account repository
func NewMockAccountRepository() *MockAccountRepository {
	return &MockAccountRepository{
		Accounts: make(map[uuid.UUID]*domain.Account),
		Members:  make(map[uuid.UUID]map[uuid.UUID]*domain.AccountMember),
	}
}

func (m *MockAccountRepository) Create(ctx context.Context, account *domain.Account) error {
	if m.Error != nil {
		return m.Error
	}
	m.Accounts[account.ID] = account
	return nil
}

func (m *MockAccountRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	account, ok := m.Accounts[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return account, nil
}

func (m *MockAccountRepository) GetBySlug(ctx context.Context, slug string) (*domain.Account, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	for _, account := range m.Accounts {
		if account.Slug == slug {
			return account, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (m *MockAccountRepository) SlugExists(ctx context.Context, slug string) (bool, error) {
	if m.Error != nil {
		return false, m.Error
	}
	for _, account := range m.Accounts {
		if account.Slug == slug {
			return true, nil
		}
	}
	return false, nil
}

func (m *MockAccountRepository) Update(ctx context.Context, account *domain.Account) error {
	if m.Error != nil {
		return m.Error
	}
	m.Accounts[account.ID] = account
	return nil
}

func (m *MockAccountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Accounts, id)
	return nil
}

func (m *MockAccountRepository) GetMember(ctx context.Context, accountID uuid.UUID, userID uuid.UUID) (*domain.AccountMember, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	members, ok := m.Members[accountID]
	if !ok {
		return nil, sql.ErrNoRows
	}
	member, ok := members[userID]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return member, nil
}

func (m *MockAccountRepository) AddMember(ctx context.Context, member *domain.AccountMember) error {
	if m.Error != nil {
		return m.Error
	}
	if m.Members[member.AccountID] == nil {
		m.Members[member.AccountID] = make(map[uuid.UUID]*domain.AccountMember)
	}
	m.Members[member.AccountID][member.UserID] = member
	return nil
}

func (m *MockAccountRepository) RemoveMember(ctx context.Context, accountID uuid.UUID, userID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	if members, ok := m.Members[accountID]; ok {
		delete(members, userID)
	}
	return nil
}

func (m *MockAccountRepository) GetMembers(ctx context.Context, accountID uuid.UUID) ([]*domain.AccountMember, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	members, ok := m.Members[accountID]
	if !ok {
		return []*domain.AccountMember{}, nil
	}
	var result []*domain.AccountMember
	for _, member := range members {
		result = append(result, member)
	}
	return result, nil
}

func (m *MockAccountRepository) UpdateMemberRole(ctx context.Context, accountID uuid.UUID, userID uuid.UUID, role domain.AccountRole) error {
	if m.Error != nil {
		return m.Error
	}
	if members, ok := m.Members[accountID]; ok {
		if member, ok := members[userID]; ok {
			member.Role = role
		}
	}
	return nil
}

func (m *MockAccountRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Account, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var accounts []*domain.Account
	for accountID, members := range m.Members {
		if _, ok := members[userID]; ok {
			if account, ok := m.Accounts[accountID]; ok {
				accounts = append(accounts, account)
			}
		}
	}
	return accounts, nil
}

func (m *MockAccountRepository) SearchMembersByEmail(ctx context.Context, accountID uuid.UUID, email string) ([]*domain.AccountMember, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	// Simple mock - in real implementation would search by email
	var results []*domain.AccountMember
	members, ok := m.Members[accountID]
	if ok {
		for _, member := range members {
			// In real implementation, would check user email
			results = append(results, member)
		}
	}
	return results, nil
}
