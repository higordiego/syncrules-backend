package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	Users           map[uuid.UUID]*domain.User
	UsersByEmail    map[string]*domain.User
	UsersByGoogleID map[string]*domain.User
	Error           error
}

// NewMockUserRepository creates a new mock user repository
func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		Users:           make(map[uuid.UUID]*domain.User),
		UsersByEmail:    make(map[string]*domain.User),
		UsersByGoogleID: make(map[string]*domain.User),
	}
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	if m.Error != nil {
		return m.Error
	}
	m.Users[user.ID] = user
	m.UsersByEmail[user.Email] = user
	if user.GoogleID != "" {
		m.UsersByGoogleID[user.GoogleID] = user
	}
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	user, ok := m.Users[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return user, nil
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	user, ok := m.UsersByEmail[email]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return user, nil
}

func (m *MockUserRepository) GetByGoogleID(ctx context.Context, googleID string) (*domain.User, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	user, ok := m.UsersByGoogleID[googleID]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return user, nil
}

func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Users[user.ID]; !ok {
		return sql.ErrNoRows
	}
	m.Users[user.ID] = user
	if oldUser, ok := m.UsersByEmail[user.Email]; ok && oldUser.ID != user.ID {
		delete(m.UsersByEmail, oldUser.Email)
	}
	m.UsersByEmail[user.Email] = user
	if user.GoogleID != "" {
		if oldUser, ok := m.UsersByGoogleID[user.GoogleID]; ok && oldUser.ID != user.ID {
			delete(m.UsersByGoogleID, oldUser.GoogleID)
		}
		m.UsersByGoogleID[user.GoogleID] = user
	}
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	user, ok := m.Users[id]
	if !ok {
		return sql.ErrNoRows
	}
	delete(m.Users, id)
	delete(m.UsersByEmail, user.Email)
	if user.GoogleID != "" {
		delete(m.UsersByGoogleID, user.GoogleID)
	}
	return nil
}
