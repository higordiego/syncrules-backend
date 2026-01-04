package mocks

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockRuleRepository is a mock implementation of RuleRepository
type MockRuleRepository struct {
	Rules map[uuid.UUID]*domain.Rule
	Error error
}

// NewMockRuleRepository creates a new mock rule repository
func NewMockRuleRepository() *MockRuleRepository {
	return &MockRuleRepository{
		Rules: make(map[uuid.UUID]*domain.Rule),
	}
}

func (m *MockRuleRepository) Create(ctx context.Context, rule *domain.Rule) error {
	if m.Error != nil {
		return m.Error
	}
	m.Rules[rule.ID] = rule
	return nil
}

func (m *MockRuleRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	rule, ok := m.Rules[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return rule, nil
}

func (m *MockRuleRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Rule, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var rules []*domain.Rule
	for _, rule := range m.Rules {
		if rule.AccountID == accountID {
			rules = append(rules, rule)
		}
	}
	return rules, nil
}

func (m *MockRuleRepository) GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Rule, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var rules []*domain.Rule
	for _, rule := range m.Rules {
		if rule.ProjectID != nil && *rule.ProjectID == projectID {
			rules = append(rules, rule)
		}
	}
	return rules, nil
}

func (m *MockRuleRepository) GetByFolderID(ctx context.Context, folderID uuid.UUID) ([]*domain.Rule, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var rules []*domain.Rule
	for _, rule := range m.Rules {
		if rule.FolderID != nil && *rule.FolderID == folderID {
			rules = append(rules, rule)
		}
	}
	return rules, nil
}

func (m *MockRuleRepository) Update(ctx context.Context, rule *domain.Rule) error {
	if m.Error != nil {
		return m.Error
	}
	m.Rules[rule.ID] = rule
	return nil
}

func (m *MockRuleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Rules, id)
	return nil
}

func (m *MockRuleRepository) MoveRule(ctx context.Context, ruleID uuid.UUID, newFolderID *uuid.UUID, newDisplayOrder int) error {
	if m.Error != nil {
		return m.Error
	}
	rule, ok := m.Rules[ruleID]
	if !ok {
		return sql.ErrNoRows
	}
	rule.FolderID = newFolderID
	return nil
}

func (m *MockRuleRepository) UpdateRulesOrder(ctx context.Context, ruleOrders map[uuid.UUID]int) error {
	if m.Error != nil {
		return m.Error
	}
	// Rule doesn't have DisplayOrder field, so this is a no-op
	return nil
}

func (m *MockRuleRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	if m.Error != nil {
		return 0, m.Error
	}
	count := 0
	for _, rule := range m.Rules {
		if rule.CreatedBy == userID {
			count++
		}
	}
	return count, nil
}
