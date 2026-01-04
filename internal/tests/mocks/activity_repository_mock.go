package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// MockActivityRepository is a mock implementation of ActivityRepository
type MockActivityRepository struct {
	Activities map[uuid.UUID]*domain.Activity
	Error      error
}

// NewMockActivityRepository creates a new mock activity repository
func NewMockActivityRepository() *MockActivityRepository {
	return &MockActivityRepository{
		Activities: make(map[uuid.UUID]*domain.Activity),
	}
}

func (m *MockActivityRepository) Create(ctx context.Context, activity *domain.Activity) error {
	if m.Error != nil {
		return m.Error
	}
	m.Activities[activity.ID] = activity
	return nil
}

func (m *MockActivityRepository) GetByUserID(ctx context.Context, userID uuid.UUID, activityType *domain.ActivityType, limit, offset int) ([]*domain.Activity, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var activities []*domain.Activity
	count := 0
	for _, activity := range m.Activities {
		if activity.UserID == userID {
			if activityType == nil || activity.Type == *activityType {
				if count >= offset {
					activities = append(activities, activity)
					if len(activities) >= limit {
						break
					}
				}
				count++
			}
		}
	}
	return activities, nil
}

func (m *MockActivityRepository) CountByUserID(ctx context.Context, userID uuid.UUID, activityType *domain.ActivityType) (int, error) {
	if m.Error != nil {
		return 0, m.Error
	}
	count := 0
	for _, activity := range m.Activities {
		if activity.UserID == userID {
			if activityType == nil || activity.Type == *activityType {
				count++
			}
		}
	}
	return count, nil
}

func (m *MockActivityRepository) GetRequestHistory(ctx context.Context, userID uuid.UUID, days int) ([]*domain.Activity, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	var activities []*domain.Activity
	for _, activity := range m.Activities {
		if activity.UserID == userID {
			activities = append(activities, activity)
		}
	}
	return activities, nil
}
