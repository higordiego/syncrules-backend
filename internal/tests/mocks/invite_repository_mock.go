package mocks

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockInviteRepository is a mock implementation of InviteRepository
type MockInviteRepository struct {
	Invites        map[uuid.UUID]*domain.Invite
	InvitesByEmail map[string][]*domain.Invite
	Error          error
}

// NewMockInviteRepository creates a new mock invite repository
func NewMockInviteRepository() *MockInviteRepository {
	return &MockInviteRepository{
		Invites:        make(map[uuid.UUID]*domain.Invite),
		InvitesByEmail: make(map[string][]*domain.Invite),
	}
}

func (m *MockInviteRepository) Create(ctx context.Context, invite *domain.Invite) error {
	if m.Error != nil {
		return m.Error
	}
	m.Invites[invite.ID] = invite
	if m.InvitesByEmail[invite.Email] == nil {
		m.InvitesByEmail[invite.Email] = []*domain.Invite{}
	}
	m.InvitesByEmail[invite.Email] = append(m.InvitesByEmail[invite.Email], invite)
	return nil
}

func (m *MockInviteRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Invite, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	invite, ok := m.Invites[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return invite, nil
}

func (m *MockInviteRepository) GetByEmail(ctx context.Context, email string) ([]*domain.Invite, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	return m.InvitesByEmail[email], nil
}

func (m *MockInviteRepository) GetPendingByEmail(ctx context.Context, email string) ([]*domain.Invite, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var pending []*domain.Invite
	for _, invite := range m.InvitesByEmail[email] {
		if invite.Status == domain.InviteStatusPending && !invite.IsExpired() {
			pending = append(pending, invite)
		}
	}
	return pending, nil
}

func (m *MockInviteRepository) GetPendingByUserEmail(ctx context.Context, email string) ([]*domain.Invite, error) {
	return m.GetPendingByEmail(ctx, email)
}

func (m *MockInviteRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Invite, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var invites []*domain.Invite
	for _, invite := range m.Invites {
		if invite.AccountID != nil && *invite.AccountID == accountID {
			invites = append(invites, invite)
		}
	}
	return invites, nil
}

func (m *MockInviteRepository) GetByGroupID(ctx context.Context, groupID uuid.UUID) ([]*domain.Invite, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var invites []*domain.Invite
	for _, invite := range m.Invites {
		if invite.GroupID != nil && *invite.GroupID == groupID {
			invites = append(invites, invite)
		}
	}
	return invites, nil
}

func (m *MockInviteRepository) Update(ctx context.Context, invite *domain.Invite) error {
	if m.Error != nil {
		return m.Error
	}
	if _, ok := m.Invites[invite.ID]; !ok {
		return sql.ErrNoRows
	}
	m.Invites[invite.ID] = invite
	return nil
}

func (m *MockInviteRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Invites, id)
	return nil
}

func (m *MockInviteRepository) AcceptInvite(ctx context.Context, inviteID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	invite, ok := m.Invites[inviteID]
	if !ok {
		return sql.ErrNoRows
	}
	invite.Status = domain.InviteStatusAccepted
	invite.AcceptedAt = &time.Time{}
	*invite.AcceptedAt = time.Now()
	return nil
}

func (m *MockInviteRepository) RejectInvite(ctx context.Context, inviteID uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	invite, ok := m.Invites[inviteID]
	if !ok {
		return sql.ErrNoRows
	}
	invite.Status = domain.InviteStatusCancelled
	return nil
}
