package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockIDEConnectionRepository is a mock implementation of IDEConnectionRepository
type MockIDEConnectionRepository struct {
	Connections map[uuid.UUID]*domain.IDEConnection
	Error       error
}

// NewMockIDEConnectionRepository creates a new mock IDE connection repository
func NewMockIDEConnectionRepository() *MockIDEConnectionRepository {
	return &MockIDEConnectionRepository{
		Connections: make(map[uuid.UUID]*domain.IDEConnection),
	}
}

func (m *MockIDEConnectionRepository) Create(ctx context.Context, conn *domain.IDEConnection) error {
	if m.Error != nil {
		return m.Error
	}
	m.Connections[conn.ID] = conn
	return nil
}

func (m *MockIDEConnectionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.IDEConnection, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	conn, ok := m.Connections[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return conn, nil
}

func (m *MockIDEConnectionRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.IDEConnection, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var connections []*domain.IDEConnection
	for _, conn := range m.Connections {
		if conn.UserID == userID {
			connections = append(connections, conn)
		}
	}
	return connections, nil
}

func (m *MockIDEConnectionRepository) GetByUserIDAndIDEID(ctx context.Context, userID uuid.UUID, ideID domain.IDEID) (*domain.IDEConnection, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	for _, conn := range m.Connections {
		if conn.UserID == userID && conn.IDEID == ideID {
			return conn, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (m *MockIDEConnectionRepository) Update(ctx context.Context, conn *domain.IDEConnection) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Connections[conn.ID]; !ok {
		return sql.ErrNoRows
	}
	m.Connections[conn.ID] = conn
	return nil
}

func (m *MockIDEConnectionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Connections, id)
	return nil
}
