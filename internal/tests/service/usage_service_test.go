package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestUsageService_GetStats(t *testing.T) {
	userID := uuid.New()
	user := &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Plan:  domain.PlanFreemium,
	}

	ur := mocks.NewMockUserRepository()
	ur.Users[userID] = user

	us := mocks.NewMockUsageStatsRepository()
	us.Stats[userID] = &domain.UsageStats{UserID: userID}

	dr := mocks.NewMockDocumentRepository()
	rr := mocks.NewMockRuleRepository()
	fr := mocks.NewMockFolderRepository()
	ar := mocks.NewMockActivityRepository()

	service := svc.NewUsageService(us, ur, dr, rr, fr, ar)
	ctx := context.Background()

	stats, err := service.GetStats(ctx, userID)
	if err != nil {
		t.Errorf("GetStats() error = %v", err)
		return
	}
	if stats.UserID != userID {
		t.Errorf("GetStats() userID = %v, want %v", stats.UserID, userID)
	}
}

func TestUsageService_GetLimits(t *testing.T) {
	userID := uuid.New()
	user := &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Plan:  domain.PlanFreemium,
	}

	ur := mocks.NewMockUserRepository()
	ur.Users[userID] = user

	us := mocks.NewMockUsageStatsRepository()
	dr := mocks.NewMockDocumentRepository()
	rr := mocks.NewMockRuleRepository()
	fr := mocks.NewMockFolderRepository()
	ar := mocks.NewMockActivityRepository()

	service := svc.NewUsageService(us, ur, dr, rr, fr, ar)
	ctx := context.Background()

	limits, err := service.GetLimits(ctx, userID)
	if err != nil {
		t.Errorf("GetLimits() error = %v", err)
		return
	}
	if limits == nil {
		t.Errorf("GetLimits() returned nil")
		return
	}
	planLimits := domain.GetPlanLimits(domain.PlanFreemium)
	if limits.FilesLimit != planLimits.FilesLimit {
		t.Errorf("GetLimits() FilesLimit = %v, want %v", limits.FilesLimit, planLimits.FilesLimit)
	}
}

func TestUsageService_IncrementRequests(t *testing.T) {
	userID := uuid.New()

	ur := mocks.NewMockUserRepository()
	us := mocks.NewMockUsageStatsRepository()
	us.Stats[userID] = &domain.UsageStats{UserID: userID}
	dr := mocks.NewMockDocumentRepository()
	rr := mocks.NewMockRuleRepository()
	fr := mocks.NewMockFolderRepository()
	ar := mocks.NewMockActivityRepository()

	service := svc.NewUsageService(us, ur, dr, rr, fr, ar)
	ctx := context.Background()

	err := service.IncrementRequests(ctx, userID, 5)
	if err != nil {
		t.Errorf("IncrementRequests() error = %v", err)
		return
	}

	stats := us.Stats[userID]
	if stats.RequestsUsed != 5 {
		t.Errorf("IncrementRequests() RequestsUsed = %v, want 5", stats.RequestsUsed)
	}
}
