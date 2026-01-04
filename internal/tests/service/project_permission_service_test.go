package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestProjectPermissionService_CreatePermission(t *testing.T) {
	tests := []struct {
		name    string
		req     svc.CreatePermissionRequest
		setup   func(*mocks.MockProjectRepository, *mocks.MockProjectPermissionRepository, *mocks.MockAccountRepository)
		wantErr bool
		errCode domain.ErrorCode
	}{
		{
			name: "create_permission_success",
			req: svc.CreatePermissionRequest{
				ProjectID:      uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			setup: func(projectRepo *mocks.MockProjectRepository, permissionRepo *mocks.MockProjectPermissionRepository, accountRepo *mocks.MockAccountRepository) {
				projectID := uuid.New()
				accountID := uuid.New()
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
			},
			wantErr: false,
		},
		{
			name: "fail_when_project_not_found",
			req: svc.CreatePermissionRequest{
				ProjectID:      uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			setup: func(*mocks.MockProjectRepository, *mocks.MockProjectPermissionRepository, *mocks.MockAccountRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name: "fail_when_permission_already_exists",
			req: svc.CreatePermissionRequest{
				ProjectID:      uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			setup: func(projectRepo *mocks.MockProjectRepository, permissionRepo *mocks.MockProjectPermissionRepository, accountRepo *mocks.MockAccountRepository) {
				projectID := uuid.New()
				accountID := uuid.New()
				targetID := uuid.New()
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
				permissionID := uuid.New()
				permissionRepo.Permissions[permissionID] = &domain.ProjectPermission{
					ID:             permissionID,
					ProjectID:      projectID,
					TargetType:     domain.PermissionTargetUser,
					TargetID:       targetID,
					PermissionType: domain.PermissionTypeRead,
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectRepo := mocks.NewMockProjectRepository()
			permissionRepo := mocks.NewMockProjectPermissionRepository()
			accountRepo := mocks.NewMockAccountRepository()
			tt.setup(projectRepo, permissionRepo, accountRepo)

			// Update ProjectID and TargetID if project/permission was created in setup
			if len(projectRepo.Projects) > 0 {
				for id := range projectRepo.Projects {
					tt.req.ProjectID = id
					break
				}
			}
			// For the "fail_when_permission_already_exists" test, set TargetID to match existing permission
			if tt.name == "fail_when_permission_already_exists" && len(permissionRepo.Permissions) > 0 {
				for _, perm := range permissionRepo.Permissions {
					if perm.ProjectID == tt.req.ProjectID {
						tt.req.TargetID = perm.TargetID
						tt.req.TargetType = perm.TargetType
						break
					}
				}
			}

			service := svc.NewProjectPermissionService(permissionRepo, projectRepo, accountRepo)

			permission, err := service.CreatePermission(context.Background(), tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreatePermission() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("CreatePermission() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("CreatePermission() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("CreatePermission() unexpected error: %v", err)
					return
				}
				if permission == nil {
					t.Errorf("CreatePermission() expected permission, got nil")
					return
				}
				if permission.ProjectID != tt.req.ProjectID {
					t.Errorf("CreatePermission() permission project ID = %v, want %v", permission.ProjectID, tt.req.ProjectID)
				}
			}
		})
	}
}

func TestProjectPermissionService_CreatePermissionWithAccessCheck(t *testing.T) {
	tests := []struct {
		name      string
		req       svc.CreatePermissionRequest
		accountID uuid.UUID
		setup     func(*mocks.MockProjectRepository, *mocks.MockProjectPermissionRepository, *mocks.MockAccountRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name: "create_permission_with_access_check_success",
			req: svc.CreatePermissionRequest{
				ProjectID:      uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			accountID: uuid.New(),
			setup: func(projectRepo *mocks.MockProjectRepository, permissionRepo *mocks.MockProjectPermissionRepository, accountRepo *mocks.MockAccountRepository) {
				projectID := uuid.New()
				accountID := uuid.New()
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
			},
			wantErr: false,
		},
		{
			name: "fail_when_project_not_belongs_to_account",
			req: svc.CreatePermissionRequest{
				ProjectID:      uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			accountID: uuid.New(),
			setup: func(projectRepo *mocks.MockProjectRepository, permissionRepo *mocks.MockProjectPermissionRepository, accountRepo *mocks.MockAccountRepository) {
				projectID := uuid.New()
				accountID := uuid.New()
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectRepo := mocks.NewMockProjectRepository()
			permissionRepo := mocks.NewMockProjectPermissionRepository()
			accountRepo := mocks.NewMockAccountRepository()
			tt.setup(projectRepo, permissionRepo, accountRepo)

			// Update IDs if created in setup
			if len(projectRepo.Projects) > 0 {
				for projectID, project := range projectRepo.Projects {
					tt.req.ProjectID = projectID
					if tt.name == "create_permission_with_access_check_success" {
						tt.accountID = project.AccountID
					}
					break
				}
			}

			service := svc.NewProjectPermissionService(permissionRepo, projectRepo, accountRepo)

			permission, err := service.CreatePermissionWithAccessCheck(context.Background(), tt.req, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreatePermissionWithAccessCheck() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("CreatePermissionWithAccessCheck() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("CreatePermissionWithAccessCheck() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("CreatePermissionWithAccessCheck() unexpected error: %v", err)
					return
				}
				if permission == nil {
					t.Errorf("CreatePermissionWithAccessCheck() expected permission, got nil")
					return
				}
			}
		})
	}
}

func TestProjectPermissionService_ListPermissionsWithAccessCheck(t *testing.T) {
	tests := []struct {
		name      string
		projectID uuid.UUID
		accountID uuid.UUID
		setup     func(*mocks.MockProjectRepository, *mocks.MockProjectPermissionRepository, *mocks.MockAccountRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "list_permissions_success",
			projectID: uuid.New(),
			accountID: uuid.New(),
			setup: func(projectRepo *mocks.MockProjectRepository, permissionRepo *mocks.MockProjectPermissionRepository, accountRepo *mocks.MockAccountRepository) {
				projectID := uuid.New()
				accountID := uuid.New()
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
				permissionID := uuid.New()
				permissionRepo.Permissions[permissionID] = &domain.ProjectPermission{
					ID:        permissionID,
					ProjectID: projectID,
				}
			},
			wantErr: false,
		},
		{
			name:      "fail_when_project_not_belongs_to_account",
			projectID: uuid.New(),
			accountID: uuid.New(),
			setup: func(projectRepo *mocks.MockProjectRepository, permissionRepo *mocks.MockProjectPermissionRepository, accountRepo *mocks.MockAccountRepository) {
				projectID := uuid.New()
				accountID := uuid.New()
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectRepo := mocks.NewMockProjectRepository()
			permissionRepo := mocks.NewMockProjectPermissionRepository()
			accountRepo := mocks.NewMockAccountRepository()
			tt.setup(projectRepo, permissionRepo, accountRepo)

			// Update IDs if created in setup
			if len(projectRepo.Projects) > 0 {
				for projectID, project := range projectRepo.Projects {
					tt.projectID = projectID
					if tt.name == "list_permissions_success" {
						tt.accountID = project.AccountID
					}
					break
				}
			}

			service := svc.NewProjectPermissionService(permissionRepo, projectRepo, accountRepo)

			permissions, err := service.ListPermissionsWithAccessCheck(context.Background(), tt.projectID, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ListPermissionsWithAccessCheck() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("ListPermissionsWithAccessCheck() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("ListPermissionsWithAccessCheck() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("ListPermissionsWithAccessCheck() unexpected error: %v", err)
					return
				}
				if permissions == nil {
					t.Errorf("ListPermissionsWithAccessCheck() expected permissions, got nil")
					return
				}
			}
		})
	}
}

func TestProjectPermissionService_UpdatePermissionWithAccessCheck(t *testing.T) {
	tests := []struct {
		name           string
		permissionID   uuid.UUID
		permissionType domain.PermissionType
		accountID      uuid.UUID
		setup          func(*mocks.MockProjectRepository, *mocks.MockProjectPermissionRepository, *mocks.MockAccountRepository)
		wantErr        bool
		errCode        domain.ErrorCode
	}{
		{
			name:           "update_permission_success",
			permissionID:   uuid.New(),
			permissionType: domain.PermissionTypeWrite,
			accountID:      uuid.New(),
			setup: func(projectRepo *mocks.MockProjectRepository, permissionRepo *mocks.MockProjectPermissionRepository, accountRepo *mocks.MockAccountRepository) {
				projectID := uuid.New()
				accountID := uuid.New()
				permissionID := uuid.New()
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
				permissionRepo.Permissions[permissionID] = &domain.ProjectPermission{
					ID:             permissionID,
					ProjectID:      projectID,
					PermissionType: domain.PermissionTypeRead,
				}
			},
			wantErr: false,
		},
		{
			name:           "fail_when_permission_not_found",
			permissionID:   uuid.New(),
			permissionType: domain.PermissionTypeWrite,
			accountID:      uuid.New(),
			setup: func(*mocks.MockProjectRepository, *mocks.MockProjectPermissionRepository, *mocks.MockAccountRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectRepo := mocks.NewMockProjectRepository()
			permissionRepo := mocks.NewMockProjectPermissionRepository()
			accountRepo := mocks.NewMockAccountRepository()
			tt.setup(projectRepo, permissionRepo, accountRepo)

			// Update IDs if created in setup
			if len(permissionRepo.Permissions) > 0 {
				for permissionID, permission := range permissionRepo.Permissions {
					tt.permissionID = permissionID
					if project, ok := projectRepo.Projects[permission.ProjectID]; ok {
						tt.accountID = project.AccountID
					}
					break
				}
			}

			service := svc.NewProjectPermissionService(permissionRepo, projectRepo, accountRepo)

			permission, err := service.UpdatePermissionWithAccessCheck(context.Background(), tt.permissionID, tt.permissionType, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdatePermissionWithAccessCheck() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("UpdatePermissionWithAccessCheck() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("UpdatePermissionWithAccessCheck() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("UpdatePermissionWithAccessCheck() unexpected error: %v", err)
					return
				}
				if permission == nil {
					t.Errorf("UpdatePermissionWithAccessCheck() expected permission, got nil")
					return
				}
				if permission.PermissionType != tt.permissionType {
					t.Errorf("UpdatePermissionWithAccessCheck() permission type = %v, want %v", permission.PermissionType, tt.permissionType)
				}
			}
		})
	}
}

func TestProjectPermissionService_DeletePermissionWithAccessCheck(t *testing.T) {
	tests := []struct {
		name         string
		permissionID uuid.UUID
		accountID    uuid.UUID
		setup        func(*mocks.MockProjectRepository, *mocks.MockProjectPermissionRepository, *mocks.MockAccountRepository)
		wantErr      bool
		errCode      domain.ErrorCode
	}{
		{
			name:         "delete_permission_success",
			permissionID: uuid.New(),
			accountID:    uuid.New(),
			setup: func(projectRepo *mocks.MockProjectRepository, permissionRepo *mocks.MockProjectPermissionRepository, accountRepo *mocks.MockAccountRepository) {
				projectID := uuid.New()
				accountID := uuid.New()
				permissionID := uuid.New()
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
				permissionRepo.Permissions[permissionID] = &domain.ProjectPermission{
					ID:        permissionID,
					ProjectID: projectID,
				}
			},
			wantErr: false,
		},
		{
			name:         "fail_when_permission_not_found",
			permissionID: uuid.New(),
			accountID:    uuid.New(),
			setup: func(*mocks.MockProjectRepository, *mocks.MockProjectPermissionRepository, *mocks.MockAccountRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectRepo := mocks.NewMockProjectRepository()
			permissionRepo := mocks.NewMockProjectPermissionRepository()
			accountRepo := mocks.NewMockAccountRepository()
			tt.setup(projectRepo, permissionRepo, accountRepo)

			// Update IDs if created in setup
			if len(permissionRepo.Permissions) > 0 {
				for permissionID, permission := range permissionRepo.Permissions {
					tt.permissionID = permissionID
					if project, ok := projectRepo.Projects[permission.ProjectID]; ok {
						tt.accountID = project.AccountID
					}
					break
				}
			}

			service := svc.NewProjectPermissionService(permissionRepo, projectRepo, accountRepo)

			err := service.DeletePermissionWithAccessCheck(context.Background(), tt.permissionID, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeletePermissionWithAccessCheck() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("DeletePermissionWithAccessCheck() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("DeletePermissionWithAccessCheck() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("DeletePermissionWithAccessCheck() unexpected error: %v", err)
					return
				}
				// Verify permission was deleted
				_, err := permissionRepo.GetByID(context.Background(), tt.permissionID)
				if err == nil {
					t.Errorf("DeletePermissionWithAccessCheck() permission should be deleted")
				}
			}
		})
	}
}
