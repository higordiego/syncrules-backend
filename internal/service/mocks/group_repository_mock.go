package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockGroupRepository is a mock implementation of GroupRepository
type MockGroupRepository struct {
	Groups          map[uuid.UUID]*domain.Group
	GroupAccountIDs map[uuid.UUID][]uuid.UUID
	GroupMembers    map[uuid.UUID]map[uuid.UUID]*domain.GroupMember
	Error           error
}

// NewMockGroupRepository creates a new mock group repository
func NewMockGroupRepository() *MockGroupRepository {
	return &MockGroupRepository{
		Groups:          make(map[uuid.UUID]*domain.Group),
		GroupAccountIDs: make(map[uuid.UUID][]uuid.UUID),
		GroupMembers:    make(map[uuid.UUID]map[uuid.UUID]*domain.GroupMember),
	}
}

func (m *MockGroupRepository) Create(ctx context.Context, group *domain.Group, accountIDs []uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	m.Groups[group.ID] = group
	m.GroupAccountIDs[group.ID] = accountIDs
	return nil
}

func (m *MockGroupRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Group, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	group, ok := m.Groups[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return group, nil
}

func (m *MockGroupRepository) ListByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Group, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var result []*domain.Group
	for groupID, accountIDs := range m.GroupAccountIDs {
		for _, aid := range accountIDs {
			if aid == accountID {
				if group, ok := m.Groups[groupID]; ok {
					result = append(result, group)
				}
				break
			}
		}
	}
	return result, nil
}

func (m *MockGroupRepository) ListAll(ctx context.Context) ([]*domain.Group, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var result []*domain.Group
	for _, group := range m.Groups {
		result = append(result, group)
	}
	return result, nil
}

func (m *MockGroupRepository) Update(ctx context.Context, group *domain.Group) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Groups[group.ID]; !ok {
		return sql.ErrNoRows
	}
	m.Groups[group.ID] = group
	return nil
}

func (m *MockGroupRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Groups[id]; !ok {
		return sql.ErrNoRows
	}
	delete(m.Groups, id)
	delete(m.GroupAccountIDs, id)
	delete(m.GroupMembers, id)
	return nil
}

func (m *MockGroupRepository) AddMember(ctx context.Context, member *domain.GroupMember) error {
	if m.Error != nil {
		return m.Error
	}
	if m.GroupMembers[member.GroupID] == nil {
		m.GroupMembers[member.GroupID] = make(map[uuid.UUID]*domain.GroupMember)
	}
	m.GroupMembers[member.GroupID][member.UserID] = member
	return nil
}

func (m *MockGroupRepository) RemoveMember(ctx context.Context, groupID, userID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	if members, ok := m.GroupMembers[groupID]; ok {
		delete(members, userID)
	}
	return nil
}

func (m *MockGroupRepository) ListMembersByGroupID(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMember, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	members, ok := m.GroupMembers[groupID]
	if !ok {
		return []*domain.GroupMember{}, nil
	}
	var result []*domain.GroupMember
	for _, member := range members {
		result = append(result, member)
	}
	return result, nil
}

func (m *MockGroupRepository) AddGroupToAccount(ctx context.Context, groupID, accountID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	accountIDs := m.GroupAccountIDs[groupID]
	for _, aid := range accountIDs {
		if aid == accountID {
			return nil // Already added
		}
	}
	m.GroupAccountIDs[groupID] = append(accountIDs, accountID)
	return nil
}

func (m *MockGroupRepository) RemoveGroupFromAccount(ctx context.Context, groupID, accountID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	accountIDs := m.GroupAccountIDs[groupID]
	var newAccountIDs []uuid.UUID
	for _, aid := range accountIDs {
		if aid != accountID {
			newAccountIDs = append(newAccountIDs, aid)
		}
	}
	m.GroupAccountIDs[groupID] = newAccountIDs
	return nil
}

func (m *MockGroupRepository) GetGroupAccountIDs(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	accountIDs, ok := m.GroupAccountIDs[groupID]
	if !ok {
		return []uuid.UUID{}, nil
	}
	return accountIDs, nil
}

func (m *MockGroupRepository) SetGroupAccounts(ctx context.Context, groupID uuid.UUID, accountIDs []uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	m.GroupAccountIDs[groupID] = accountIDs
	return nil
}
