package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestSyncService_GetSettings(t *testing.T) {
	userID := uuid.New()
	settings := &domain.MCPSettings{
		UserID:     userID,
		ServerURL:  "https://example.com",
		Configured: true,
		UpdatedAt:  time.Now(),
	}

	icr := mocks.NewMockIDEConnectionRepository()
	msr := mocks.NewMockMCPSettingsRepository()
	msr.Settings[userID] = settings

	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	got, err := service.GetSettings(ctx, userID)
	if err != nil {
		t.Errorf("GetSettings() error = %v", err)
		return
	}
	if got.UserID != userID {
		t.Errorf("GetSettings() userID = %v, want %v", got.UserID, userID)
	}
}

func TestSyncService_UpdateSettings(t *testing.T) {
	userID := uuid.New()
	settings := &domain.MCPSettings{
		UserID:    userID,
		ServerURL: "https://old.com",
		UpdatedAt: time.Now(),
	}

	icr := mocks.NewMockIDEConnectionRepository()
	msr := mocks.NewMockMCPSettingsRepository()
	msr.Settings[userID] = settings

	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	newURL := "https://new.com"
	updated, err := service.UpdateSettings(ctx, userID, newURL)
	if err != nil {
		t.Errorf("UpdateSettings() error = %v", err)
		return
	}
	if updated.ServerURL != newURL {
		t.Errorf("UpdateSettings() ServerURL = %v, want %v", updated.ServerURL, newURL)
	}
	if !updated.Configured {
		t.Errorf("UpdateSettings() Configured = false, want true")
	}
}

func TestSyncService_ListIDEConnections(t *testing.T) {
	userID := uuid.New()
	conn1 := &domain.IDEConnection{
		ID:        uuid.New(),
		UserID:    userID,
		IDEID:     domain.IDEIDVSCode,
		Connected: true,
	}
	conn2 := &domain.IDEConnection{
		ID:        uuid.New(),
		UserID:    userID,
		IDEID:     domain.IDEIDJetBrains,
		Connected: false,
	}

	icr := mocks.NewMockIDEConnectionRepository()
	icr.Connections[conn1.ID] = conn1
	icr.Connections[conn2.ID] = conn2

	msr := mocks.NewMockMCPSettingsRepository()
	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	connections, err := service.ListIDEConnections(ctx, userID)
	if err != nil {
		t.Errorf("ListIDEConnections() error = %v", err)
		return
	}
	if len(connections) != 2 {
		t.Errorf("ListIDEConnections() = %v connections, want 2", len(connections))
	}
}

func TestSyncService_CreateIDEConnection(t *testing.T) {
	userID := uuid.New()
	conn := &domain.IDEConnection{
		IDEID:     domain.IDEIDVSCode,
		Connected: true,
	}

	icr := mocks.NewMockIDEConnectionRepository()
	msr := mocks.NewMockMCPSettingsRepository()
	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	err := service.CreateIDEConnection(ctx, userID, conn)
	if err != nil {
		t.Errorf("CreateIDEConnection() error = %v", err)
		return
	}
	if conn.UserID != userID {
		t.Errorf("CreateIDEConnection() UserID = %v, want %v", conn.UserID, userID)
	}
	if conn.ID == uuid.Nil {
		t.Errorf("CreateIDEConnection() ID is nil")
	}
}

func TestSyncService_UpdateIDEConnection(t *testing.T) {
	userID := uuid.New()
	connID := uuid.New()
	conn := &domain.IDEConnection{
		ID:        connID,
		UserID:    userID,
		IDEID:     domain.IDEIDVSCode,
		Connected: false,
	}

	icr := mocks.NewMockIDEConnectionRepository()
	icr.Connections[connID] = conn

	msr := mocks.NewMockMCPSettingsRepository()
	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	updates := &domain.IDEConnection{
		Connected: true,
		AutoSync:  true,
	}

	err := service.UpdateIDEConnection(ctx, userID, connID, updates)
	if err != nil {
		t.Errorf("UpdateIDEConnection() error = %v", err)
		return
	}
	if !conn.Connected {
		t.Errorf("UpdateIDEConnection() Connected = false, want true")
	}
	if !conn.AutoSync {
		t.Errorf("UpdateIDEConnection() AutoSync = false, want true")
	}
}

func TestSyncService_DeleteIDEConnection(t *testing.T) {
	userID := uuid.New()
	connID := uuid.New()
	conn := &domain.IDEConnection{
		ID:     connID,
		UserID: userID,
	}

	icr := mocks.NewMockIDEConnectionRepository()
	icr.Connections[connID] = conn

	msr := mocks.NewMockMCPSettingsRepository()
	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	err := service.DeleteIDEConnection(ctx, userID, connID)
	if err != nil {
		t.Errorf("DeleteIDEConnection() error = %v", err)
		return
	}
	if _, exists := icr.Connections[connID]; exists {
		t.Errorf("DeleteIDEConnection() connection still exists")
	}
}

func TestSyncService_TriggerSync(t *testing.T) {
	userID := uuid.New()
	connID := uuid.New()
	conn := &domain.IDEConnection{
		ID:        connID,
		UserID:    userID,
		IDEID:     domain.IDEIDVSCode,
		Connected: true,
	}

	icr := mocks.NewMockIDEConnectionRepository()
	icr.Connections[connID] = conn

	msr := mocks.NewMockMCPSettingsRepository()
	msr.Settings[userID] = &domain.MCPSettings{UserID: userID}

	dr := mocks.NewMockDocumentRepository()
	doc := &domain.Document{
		ID:     uuid.New(),
		UserID: userID,
		Type:   domain.DocumentTypeFile,
	}
	dr.Documents[doc.ID] = doc

	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	ideID := domain.IDEIDVSCode
	count, err := service.TriggerSync(ctx, userID, &ideID)
	if err != nil {
		t.Errorf("TriggerSync() error = %v", err)
		return
	}
	if count != 1 {
		t.Errorf("TriggerSync() count = %v, want 1", count)
	}
}

func TestSyncService_TriggerSync_AllConnections(t *testing.T) {
	userID := uuid.New()
	conn := &domain.IDEConnection{
		ID:        uuid.New(),
		UserID:    userID,
		IDEID:     domain.IDEIDVSCode,
		Connected: true,
	}

	icr := mocks.NewMockIDEConnectionRepository()
	icr.Connections[conn.ID] = conn

	msr := mocks.NewMockMCPSettingsRepository()
	msr.Settings[userID] = &domain.MCPSettings{UserID: userID}

	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	count, err := service.TriggerSync(ctx, userID, nil)
	if err != nil {
		t.Errorf("TriggerSync() error = %v", err)
		return
	}
	if count < 0 {
		t.Errorf("TriggerSync() count = %v, want >= 0", count)
	}
}

func TestSyncService_UpdateIDEConnection_Unauthorized(t *testing.T) {
	userID := uuid.New()
	otherUserID := uuid.New()
	connID := uuid.New()
	conn := &domain.IDEConnection{
		ID:     connID,
		UserID: otherUserID,
	}

	icr := mocks.NewMockIDEConnectionRepository()
	icr.Connections[connID] = conn

	msr := mocks.NewMockMCPSettingsRepository()
	dr := mocks.NewMockDocumentRepository()
	ar := mocks.NewMockActivityRepository()
	cfg := &config.Config{}

	service := svc.NewSyncService(icr, msr, dr, ar, cfg)
	ctx := context.Background()

	updates := &domain.IDEConnection{Connected: true}
	err := service.UpdateIDEConnection(ctx, userID, connID, updates)
	if err == nil {
		t.Errorf("UpdateIDEConnection() expected error for unauthorized access")
		return
	}
	if appErr, ok := err.(*domain.AppError); ok {
		if appErr.Code != domain.ErrCodeForbidden {
			t.Errorf("UpdateIDEConnection() error code = %v, want %v", appErr.Code, domain.ErrCodeForbidden)
		}
	}
}
