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

func TestFolderService_DeleteFolder(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	folderID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name     string
		folderID uuid.UUID
		userID   uuid.UUID
		setup    func(*mocks.MockFolderRepository, *mocks.MockProjectRepository, *mocks.MockAccountRepository)
		wantErr  bool
		errCode  domain.ErrorCode
	}{
		{
			name:     "delete account-level folder successfully",
			folderID: folderID,
			userID:   userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				memberID := uuid.New()
				if ar.Members[accountID] == nil {
					ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				}
				ar.Members[accountID][userID] = &domain.AccountMember{
					ID:        memberID,
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
					CreatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:     "delete project-level folder successfully",
			folderID: folderID,
			userID:   userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					ProjectID: &projectID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				memberID := uuid.New()
				if ar.Members[accountID] == nil {
					ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				}
				ar.Members[accountID][userID] = &domain.AccountMember{
					ID:        memberID,
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
					CreatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:     "fail when folder not found",
			folderID: uuid.New(),
			userID:   userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				// Folder not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:     "fail when user is not member",
			folderID: folderID,
			userID:   uuid.New(),
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				// No member
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			rr := mocks.NewMockRuleRepository()

			tt.setup(fr, pr, ar)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewFolderService(fr, pr, ar, rr, auditService)
			ctx := context.Background()

			err := service.DeleteFolder(ctx, tt.folderID, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeleteFolder() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("DeleteFolder() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("DeleteFolder() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("DeleteFolder() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestFolderService_ShareFolderWithProjects(t *testing.T) {
	accountID := uuid.New()
	projectID1 := uuid.New()
	projectID2 := uuid.New()
	folderID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name       string
		folderID   uuid.UUID
		projectIDs []uuid.UUID
		userID     uuid.UUID
		setup      func(*mocks.MockFolderRepository, *mocks.MockProjectRepository)
		wantErr    bool
		errCode    domain.ErrorCode
	}{
		{
			name:       "share folder with projects successfully",
			folderID:   folderID,
			projectIDs: []uuid.UUID{projectID1, projectID2},
			userID:     userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				pr.Projects[projectID1] = &domain.Project{
					ID:        projectID1,
					AccountID: accountID,
					Name:      "Test Project 1",
					Slug:      "test-project-1",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				pr.Projects[projectID2] = &domain.Project{
					ID:        projectID2,
					AccountID: accountID,
					Name:      "Test Project 2",
					Slug:      "test-project-2",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:       "fail when folder not found",
			folderID:   uuid.New(),
			projectIDs: []uuid.UUID{projectID1},
			userID:     userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// Folder not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:       "fail when folder is not account-level",
			folderID:   folderID,
			projectIDs: []uuid.UUID{projectID1},
			userID:     userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					ProjectID: &projectID1,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name:       "fail when project not found",
			folderID:   folderID,
			projectIDs: []uuid.UUID{uuid.New()},
			userID:     userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				// Project not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:       "fail when project belongs to different account",
			folderID:   folderID,
			projectIDs: []uuid.UUID{projectID1},
			userID:     userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				otherAccountID := uuid.New()
				pr.Projects[projectID1] = &domain.Project{
					ID:        projectID1,
					AccountID: otherAccountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			rr := mocks.NewMockRuleRepository()

			tt.setup(fr, pr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewFolderService(fr, pr, ar, rr, auditService)
			ctx := context.Background()

			err := service.ShareFolderWithProjects(ctx, tt.folderID, tt.projectIDs, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ShareFolderWithProjects() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("ShareFolderWithProjects() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("ShareFolderWithProjects() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("ShareFolderWithProjects() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestFolderService_UnshareFolderFromProject(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	folderID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name      string
		folderID  uuid.UUID
		projectID uuid.UUID
		userID    uuid.UUID
		setup     func(*mocks.MockFolderRepository, *mocks.MockProjectRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "unshare folder from project successfully",
			folderID:  folderID,
			projectID: projectID,
			userID:    userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:      "fail when folder not found",
			folderID:  uuid.New(),
			projectID: projectID,
			userID:    userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// Folder not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:      "fail when folder is not account-level",
			folderID:  folderID,
			projectID: projectID,
			userID:    userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					ProjectID: &projectID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name:      "fail when project not found",
			folderID:  folderID,
			projectID: uuid.New(),
			userID:    userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				// Project not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			rr := mocks.NewMockRuleRepository()

			tt.setup(fr, pr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewFolderService(fr, pr, ar, rr, auditService)
			ctx := context.Background()

			err := service.UnshareFolderFromProject(ctx, tt.folderID, tt.projectID, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UnshareFolderFromProject() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("UnshareFolderFromProject() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("UnshareFolderFromProject() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("UnshareFolderFromProject() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestFolderService_GetAvailableFoldersForProject(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()

	tests := []struct {
		name      string
		accountID uuid.UUID
		projectID uuid.UUID
		setup     func(*mocks.MockFolderRepository, *mocks.MockProjectRepository)
		wantErr   bool
	}{
		{
			name:      "get available folders successfully",
			accountID: accountID,
			projectID: projectID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:      "fail when project not found",
			accountID: accountID,
			projectID: uuid.New(),
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// Project not in mock
			},
			wantErr: true,
		},
		{
			name:      "fail when project belongs to different account",
			accountID: accountID,
			projectID: projectID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				otherAccountID := uuid.New()
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: otherAccountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			rr := mocks.NewMockRuleRepository()

			tt.setup(fr, pr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewFolderService(fr, pr, ar, rr, auditService)
			ctx := context.Background()

			folders, err := service.GetAvailableFoldersForProject(ctx, tt.accountID, tt.projectID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetAvailableFoldersForProject() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetAvailableFoldersForProject() unexpected error: %v", err)
					return
				}
				if folders == nil {
					t.Errorf("GetAvailableFoldersForProject() expected folders, got nil")
				}
			}
		})
	}
}

func TestFolderService_GetSharedProjects(t *testing.T) {
	folderID := uuid.New()

	tests := []struct {
		name     string
		folderID uuid.UUID
		setup    func(*mocks.MockFolderRepository)
		wantErr  bool
	}{
		{
			name:     "get shared projects successfully",
			folderID: folderID,
			setup: func(fr *mocks.MockFolderRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: func() *uuid.UUID { id := uuid.New(); return &id }(),
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:     "fail when folder not found",
			folderID: uuid.New(),
			setup: func(fr *mocks.MockFolderRepository) {
				// Folder not in mock
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			rr := mocks.NewMockRuleRepository()

			tt.setup(fr)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewFolderService(fr, pr, ar, rr, auditService)
			ctx := context.Background()

			projects, err := service.GetSharedProjects(ctx, tt.folderID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetSharedProjects() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetSharedProjects() unexpected error: %v", err)
					return
				}
				if projects == nil {
					t.Errorf("GetSharedProjects() expected projects, got nil")
				}
			}
		})
	}
}

func TestFolderService_MoveFolder(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	folderID := uuid.New()
	parentFolderID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name        string
		folderID    uuid.UUID
		newParentID *uuid.UUID
		newOrder    int
		userID      uuid.UUID
		setup       func(*mocks.MockFolderRepository, *mocks.MockProjectRepository, *mocks.MockAccountRepository)
		wantErr     bool
		errCode     domain.ErrorCode
	}{
		{
			name:        "move folder to new parent successfully",
			folderID:    folderID,
			newParentID: &parentFolderID,
			newOrder:    0,
			userID:      userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:           folderID,
					ProjectID:    &projectID,
					Name:         "Test Folder",
					Path:         "/test",
					FolderStatus: domain.FolderStatusEditable,
					CreatedBy:    userID,
					CreatedAt:    time.Now(),
					UpdatedAt:    time.Now(),
				}
				fr.Folders[parentFolderID] = &domain.Folder{
					ID:        parentFolderID,
					ProjectID: &projectID,
					Name:      "Parent Folder",
					Path:      "/parent",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				memberID := uuid.New()
				if ar.Members[accountID] == nil {
					ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				}
				ar.Members[accountID][userID] = &domain.AccountMember{
					ID:        memberID,
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
					CreatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:        "move folder to root successfully",
			folderID:    folderID,
			newParentID: nil,
			newOrder:    0,
			userID:      userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:           folderID,
					ProjectID:    &projectID,
					Name:         "Test Folder",
					Path:         "/test",
					FolderStatus: domain.FolderStatusEditable,
					CreatedBy:    userID,
					CreatedAt:    time.Now(),
					UpdatedAt:    time.Now(),
				}
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				memberID := uuid.New()
				if ar.Members[accountID] == nil {
					ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				}
				ar.Members[accountID][userID] = &domain.AccountMember{
					ID:        memberID,
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
					CreatedAt: time.Now(),
				}
			},
			wantErr: false,
		},
		{
			name:        "fail when folder not found",
			folderID:    uuid.New(),
			newParentID: nil,
			newOrder:    0,
			userID:      userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				// Folder not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:        "fail when folder is read-only",
			folderID:    folderID,
			newParentID: nil,
			newOrder:    0,
			userID:      userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:           folderID,
					ProjectID:    &projectID,
					Name:         "Test Folder",
					Path:         "/test",
					FolderStatus: domain.FolderStatusReadOnly,
					CreatedBy:    userID,
					CreatedAt:    time.Now(),
					UpdatedAt:    time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
		{
			name:        "fail when trying to move into itself",
			folderID:    folderID,
			newParentID: &folderID,
			newOrder:    0,
			userID:      userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:           folderID,
					ProjectID:    &projectID,
					Name:         "Test Folder",
					Path:         "/test",
					FolderStatus: domain.FolderStatusEditable,
					CreatedBy:    userID,
					CreatedAt:    time.Now(),
					UpdatedAt:    time.Now(),
				}
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				memberID := uuid.New()
				if ar.Members[accountID] == nil {
					ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				}
				ar.Members[accountID][userID] = &domain.AccountMember{
					ID:        memberID,
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
					CreatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name:        "fail when target parent not found",
			folderID:    folderID,
			newParentID: func() *uuid.UUID { id := uuid.New(); return &id }(),
			newOrder:    0,
			userID:      userID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:           folderID,
					ProjectID:    &projectID,
					Name:         "Test Folder",
					Path:         "/test",
					FolderStatus: domain.FolderStatusEditable,
					CreatedBy:    userID,
					CreatedAt:    time.Now(),
					UpdatedAt:    time.Now(),
				}
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				memberID := uuid.New()
				if ar.Members[accountID] == nil {
					ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				}
				ar.Members[accountID][userID] = &domain.AccountMember{
					ID:        memberID,
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
					CreatedAt: time.Now(),
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr := mocks.NewMockFolderRepository()
			pr := mocks.NewMockProjectRepository()
			ar := mocks.NewMockAccountRepository()
			rr := mocks.NewMockRuleRepository()

			tt.setup(fr, pr, ar)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewFolderService(fr, pr, ar, rr, auditService)
			ctx := context.Background()

			err := service.MoveFolder(ctx, tt.folderID, tt.newParentID, tt.newOrder, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("MoveFolder() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("MoveFolder() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("MoveFolder() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("MoveFolder() unexpected error: %v", err)
				}
			}
		})
	}
}
