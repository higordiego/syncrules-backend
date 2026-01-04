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

func TestFolderService_CreateFolder(t *testing.T) {
	tests := []struct {
		name    string
		req     svc.CreateFolderRequest
		setup   func(*mocks.MockFolderRepository, *mocks.MockProjectRepository, *mocks.MockAccountRepository)
		wantErr bool
		errCode domain.ErrorCode
	}{
		{
			name: "create account-level folder",
			req: svc.CreateFolderRequest{
				AccountID:          func() *uuid.UUID { id := uuid.New(); return &id }(),
				Name:               "Test Folder",
				Path:               "/test",
				InheritPermissions: false,
				CreatedBy:          uuid.New(),
			},
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				// No setup needed
			},
			wantErr: false,
		},
		{
			name: "create project-level folder",
			req: svc.CreateFolderRequest{
				ProjectID:          nil, // Will be set in test
				Name:               "Test Folder",
				Path:               "/test",
				InheritPermissions: false,
				CreatedBy:          uuid.New(),
			},
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				// This will be set in the test itself
			},
			wantErr: false,
		},
		{
			name: "fail when neither account nor project provided",
			req: svc.CreateFolderRequest{
				Name:               "Test Folder",
				Path:               "/test",
				InheritPermissions: false,
				CreatedBy:          uuid.New(),
			},
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				// No setup needed
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail when project not found",
			req: svc.CreateFolderRequest{
				ProjectID:          func() *uuid.UUID { id := uuid.New(); return &id }(),
				Name:               "Test Folder",
				Path:               "/test",
				InheritPermissions: false,
				CreatedBy:          uuid.New(),
			},
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				// Project not in mock
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name: "fail when parent folder not found",
			req: svc.CreateFolderRequest{
				AccountID:          func() *uuid.UUID { id := uuid.New(); return &id }(),
				ParentFolderID:     func() *uuid.UUID { id := uuid.New(); return &id }(),
				Name:               "Test Folder",
				Path:               "/test",
				InheritPermissions: false,
				CreatedBy:          uuid.New(),
			},
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				// Parent folder not in mock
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

			// Setup project if ProjectID is provided or if this is the project-level test
			req := tt.req
			if tt.name == "create project-level folder" {
				projectID := uuid.New()
				accountID := uuid.New()
				req.ProjectID = &projectID
				pr.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			} else if req.ProjectID != nil && tt.name != "fail when project not found" {
				// Only create project if test doesn't expect it to be missing
				accountID := uuid.New()
				pr.Projects[*req.ProjectID] = &domain.Project{
					ID:        *req.ProjectID,
					AccountID: accountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			}

			tt.setup(fr, pr, ar)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewFolderService(fr, pr, ar, rr, auditService)
			ctx := context.Background()

			folder, err := service.CreateFolder(ctx, req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateFolder() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("CreateFolder() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("CreateFolder() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("CreateFolder() unexpected error: %v", err)
					return
				}
				if folder == nil {
					t.Errorf("CreateFolder() expected folder, got nil")
					return
				}
				if folder.Name != req.Name {
					t.Errorf("CreateFolder() folder.Name = %v, want %v", folder.Name, req.Name)
				}
				if folder.Path != req.Path {
					t.Errorf("CreateFolder() folder.Path = %v, want %v", folder.Path, req.Path)
				}
			}
		})
	}
}

func TestFolderService_GetFolderByID(t *testing.T) {
	folderID := uuid.New()
	tests := []struct {
		name     string
		folderID uuid.UUID
		setup    func(*mocks.MockFolderRepository)
		wantErr  bool
	}{
		{
			name:     "get existing folder",
			folderID: folderID,
			setup: func(fr *mocks.MockFolderRepository) {
				accountID := uuid.New()
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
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

			folder, err := service.GetFolderByID(ctx, tt.folderID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetFolderByID() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetFolderByID() unexpected error: %v", err)
					return
				}
				if folder == nil {
					t.Errorf("GetFolderByID() expected folder, got nil")
				}
			}
		})
	}
}

func TestFolderService_GetFolderByIDWithAccessCheck(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()
	folderID := uuid.New()
	userID := uuid.New()

	tests := []struct {
		name      string
		folderID  uuid.UUID
		accountID uuid.UUID
		setup     func(*mocks.MockFolderRepository, *mocks.MockProjectRepository, *mocks.MockAccountRepository)
		wantErr   bool
	}{
		{
			name:      "get account-level folder with correct account",
			folderID:  folderID,
			accountID: accountID,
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
			},
			wantErr: false,
		},
		{
			name:      "fail when folder belongs to different account",
			folderID:  folderID,
			accountID: uuid.New(),
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				otherAccountID := uuid.New()
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &otherAccountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: userID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: true,
		},
		{
			name:      "get project-level folder with correct account",
			folderID:  folderID,
			accountID: accountID,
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
			},
			wantErr: false,
		},
		{
			name:      "fail when project belongs to different account",
			folderID:  folderID,
			accountID: uuid.New(),
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository, ar *mocks.MockAccountRepository) {
				otherAccountID := uuid.New()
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
					AccountID: otherAccountID,
					Name:      "Test Project",
					Slug:      "test-project",
					CreatedBy: userID,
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

			tt.setup(fr, pr, ar)

			auditRepo := mocks.NewMockAuditLogRepository()
			auditService := svc.NewAuditService(auditRepo)
			service := svc.NewFolderService(fr, pr, ar, rr, auditService)
			ctx := context.Background()

			folder, err := service.GetFolderByIDWithAccessCheck(ctx, tt.folderID, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetFolderByIDWithAccessCheck() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetFolderByIDWithAccessCheck() unexpected error: %v", err)
					return
				}
				if folder == nil {
					t.Errorf("GetFolderByIDWithAccessCheck() expected folder, got nil")
				}
			}
		})
	}
}

func TestFolderService_GetFoldersByProjectIDWithAccessCheck(t *testing.T) {
	accountID := uuid.New()
	projectID := uuid.New()

	tests := []struct {
		name      string
		projectID uuid.UUID
		accountID uuid.UUID
		setup     func(*mocks.MockFolderRepository, *mocks.MockProjectRepository)
		wantErr   bool
	}{
		{
			name:      "get folders for project with correct account",
			projectID: projectID,
			accountID: accountID,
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
				folderID := uuid.New()
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					ProjectID: &projectID,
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
			name:      "fail when project not found",
			projectID: uuid.New(),
			accountID: accountID,
			setup: func(fr *mocks.MockFolderRepository, pr *mocks.MockProjectRepository) {
				// Project not in mock
			},
			wantErr: true,
		},
		{
			name:      "fail when project belongs to different account",
			projectID: projectID,
			accountID: uuid.New(),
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

			folders, err := service.GetFoldersByProjectIDWithAccessCheck(ctx, tt.projectID, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetFoldersByProjectIDWithAccessCheck() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetFoldersByProjectIDWithAccessCheck() unexpected error: %v", err)
					return
				}
				if folders == nil {
					t.Errorf("GetFoldersByProjectIDWithAccessCheck() expected folders, got nil")
				}
			}
		})
	}
}

func TestFolderService_GetFoldersByAccountID(t *testing.T) {
	accountID := uuid.New()
	folderID := uuid.New()

	tests := []struct {
		name      string
		accountID uuid.UUID
		setup     func(*mocks.MockFolderRepository)
		wantErr   bool
	}{
		{
			name:      "get folders for account",
			accountID: accountID,
			setup: func(fr *mocks.MockFolderRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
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

			folders, err := service.GetFoldersByAccountID(ctx, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetFoldersByAccountID() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetFoldersByAccountID() unexpected error: %v", err)
					return
				}
				if folders == nil {
					t.Errorf("GetFoldersByAccountID() expected folders, got nil")
				}
			}
		})
	}
}

func TestFolderService_GetFoldersByProjectID(t *testing.T) {
	projectID := uuid.New()
	folderID := uuid.New()

	tests := []struct {
		name      string
		projectID uuid.UUID
		setup     func(*mocks.MockFolderRepository)
		wantErr   bool
	}{
		{
			name:      "get folders for project",
			projectID: projectID,
			setup: func(fr *mocks.MockFolderRepository) {
				fr.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					ProjectID: &projectID,
					Name:      "Test Folder",
					Path:      "/test",
					CreatedBy: uuid.New(),
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			},
			wantErr: false,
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

			folders, err := service.GetFoldersByProjectID(ctx, tt.projectID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetFoldersByProjectID() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetFoldersByProjectID() unexpected error: %v", err)
					return
				}
				if folders == nil {
					t.Errorf("GetFoldersByProjectID() expected folders, got nil")
				}
			}
		})
	}
}
