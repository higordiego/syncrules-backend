package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestActivityService_ListActivities(t *testing.T) {
	userID := uuid.New()
	activity1 := &domain.Activity{
		ID:          uuid.New(),
		UserID:      userID,
		Type:        domain.ActivityTypeUpload,
		Description: "File uploaded",
		Timestamp:   time.Now(),
	}
	activity2 := &domain.Activity{
		ID:          uuid.New(),
		UserID:      userID,
		Type:        domain.ActivityTypeEdit,
		Description: "File edited",
		Timestamp:   time.Now(),
	}

	ar := mocks.NewMockActivityRepository()
	ar.Activities[activity1.ID] = activity1
	ar.Activities[activity2.ID] = activity2

	ur := mocks.NewMockUsageStatsRepository()
	service := svc.NewActivityService(ar, ur)
	ctx := context.Background()

	activities, total, err := service.ListActivities(ctx, userID, nil, 1, 10)
	if err != nil {
		t.Errorf("ListActivities() error = %v", err)
		return
	}
	if len(activities) != 2 {
		t.Errorf("ListActivities() = %v activities, want 2", len(activities))
	}
	if total != 2 {
		t.Errorf("ListActivities() total = %v, want 2", total)
	}
}

func TestActivityService_GetStats(t *testing.T) {
	userID := uuid.New()
	stats := &domain.UsageStats{
		UserID:       userID,
		FilesUsed:    10,
		FilesLimit:   100,
		StorageUsed:  1024,
		StorageLimit: 10000,
	}

	ar := mocks.NewMockActivityRepository()
	ur := mocks.NewMockUsageStatsRepository()
	ur.Stats[userID] = stats

	service := svc.NewActivityService(ar, ur)
	ctx := context.Background()

	got, err := service.GetStats(ctx, userID)
	if err != nil {
		t.Errorf("GetStats() error = %v", err)
		return
	}
	if got.UserID != userID {
		t.Errorf("GetStats() userID = %v, want %v", got.UserID, userID)
	}
}

func TestActivityService_GetRequestHistory(t *testing.T) {
	userID := uuid.New()
	activity := &domain.Activity{
		ID:          uuid.New(),
		UserID:      userID,
		Type:        domain.ActivityTypeRequest,
		Description: "API request",
		Timestamp:   time.Now(),
	}

	ar := mocks.NewMockActivityRepository()
	ar.Activities[activity.ID] = activity

	ur := mocks.NewMockUsageStatsRepository()
	service := svc.NewActivityService(ar, ur)
	ctx := context.Background()

	history, err := service.GetRequestHistory(ctx, userID, 7)
	if err != nil {
		t.Errorf("GetRequestHistory() error = %v", err)
		return
	}
	if len(history) != 1 {
		t.Errorf("GetRequestHistory() = %v activities, want 1", len(history))
	}
}
