package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockMCPKeyRepository is a mock implementation of MCPKeyRepository
type MockMCPKeyRepository struct {
	Keys  map[uuid.UUID]*domain.MCPKey
	Error error
}

// NewMockMCPKeyRepository creates a new mock MCP key repository
func NewMockMCPKeyRepository() *MockMCPKeyRepository {
	return &MockMCPKeyRepository{
		Keys: make(map[uuid.UUID]*domain.MCPKey),
	}
}

func (m *MockMCPKeyRepository) Create(ctx context.Context, key *domain.MCPKey) error {
	if m.Error != nil {
		return m.Error
	}
	m.Keys[key.ID] = key
	return nil
}

func (m *MockMCPKeyRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.MCPKey, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	key, ok := m.Keys[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return key, nil
}

func (m *MockMCPKeyRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.MCPKey, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var keys []*domain.MCPKey
	for _, key := range m.Keys {
		if key.UserID == userID {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

func (m *MockMCPKeyRepository) Update(ctx context.Context, key *domain.MCPKey) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Keys[key.ID]; !ok {
		return sql.ErrNoRows
	}
	m.Keys[key.ID] = key
	return nil
}

func (m *MockMCPKeyRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Keys, id)
	return nil
}

func (m *MockMCPKeyRepository) UpdateLastUsed(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	key, ok := m.Keys[id]
	if !ok {
		return sql.ErrNoRows
	}
	// Update last used timestamp
	now := key.UpdatedAt
	key.LastUsed = &now
	return nil
}
