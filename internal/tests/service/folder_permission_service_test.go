package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestFolderPermissionService_CreatePermission(t *testing.T) {
	tests := []struct {
		name    string
		req     svc.CreateFolderPermissionRequest
		setup   func(*mocks.MockFolderRepository, *mocks.MockFolderPermissionRepository, *mocks.MockUserRepository, *mocks.MockGroupRepository)
		wantErr bool
		errCode domain.ErrorCode
	}{
		{
			name: "create_permission_for_user_success",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, userRepo *mocks.MockUserRepository, groupRepo *mocks.MockGroupRepository) {
				folderID := uuid.New()
				userID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:   folderID,
					Name: "Test Folder",
				}
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
			},
			wantErr: false,
		},
		{
			name: "create_permission_for_group_success",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetGroup,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, userRepo *mocks.MockUserRepository, groupRepo *mocks.MockGroupRepository) {
				folderID := uuid.New()
				groupID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:   folderID,
					Name: "Test Folder",
				}
				groupRepo.Groups[groupID] = &domain.Group{
					ID:   groupID,
					Name: "Test Group",
				}
			},
			wantErr: false,
		},
		{
			name: "fail_when_folder_not_found",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			setup: func(*mocks.MockFolderRepository, *mocks.MockFolderPermissionRepository, *mocks.MockUserRepository, *mocks.MockGroupRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name: "fail_when_user_not_found",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, userRepo *mocks.MockUserRepository, groupRepo *mocks.MockGroupRepository) {
				folderID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:   folderID,
					Name: "Test Folder",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name: "fail_when_invalid_permission_type",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionType("invalid"),
				GrantedBy:      uuid.New(),
			},
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, userRepo *mocks.MockUserRepository, groupRepo *mocks.MockGroupRepository) {
				folderID := uuid.New()
				userID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:   folderID,
					Name: "Test Folder",
				}
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail_when_permission_already_exists",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, userRepo *mocks.MockUserRepository, groupRepo *mocks.MockGroupRepository) {
				folderID := uuid.New()
				userID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:   folderID,
					Name: "Test Folder",
				}
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
				permissionID := uuid.New()
				permissionRepo.Permissions[permissionID] = &domain.FolderPermission{
					ID:         permissionID,
					FolderID:   folderID,
					TargetType: domain.PermissionTargetUser,
					TargetID:   userID,
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folderRepo := mocks.NewMockFolderRepository()
			permissionRepo := mocks.NewMockFolderPermissionRepository()
			userRepo := mocks.NewMockUserRepository()
			groupRepo := mocks.NewMockGroupRepository()
			projectRepo := mocks.NewMockProjectRepository()
			tt.setup(folderRepo, permissionRepo, userRepo, groupRepo)

			// Update IDs if created in setup
			if len(folderRepo.Folders) > 0 {
				for id := range folderRepo.Folders {
					tt.req.FolderID = id
					break
				}
			}
			if len(userRepo.Users) > 0 && tt.req.TargetType == domain.PermissionTargetUser {
				for id := range userRepo.Users {
					tt.req.TargetID = id
					break
				}
			}
			if len(groupRepo.Groups) > 0 && tt.req.TargetType == domain.PermissionTargetGroup {
				for id := range groupRepo.Groups {
					tt.req.TargetID = id
					break
				}
			}
			// For "fail_when_permission_already_exists", set TargetID to match existing permission
			if tt.name == "fail_when_permission_already_exists" && len(permissionRepo.Permissions) > 0 {
				for _, perm := range permissionRepo.Permissions {
					if perm.FolderID == tt.req.FolderID {
						tt.req.TargetID = perm.TargetID
						tt.req.TargetType = perm.TargetType
						break
					}
				}
			}

			service := svc.NewFolderPermissionService(permissionRepo, folderRepo, projectRepo, userRepo, groupRepo)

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
				if permission.FolderID != tt.req.FolderID {
					t.Errorf("CreatePermission() permission folder ID = %v, want %v", permission.FolderID, tt.req.FolderID)
				}
			}
		})
	}
}

func TestFolderPermissionService_CreatePermissionWithAccessCheck(t *testing.T) {
	tests := []struct {
		name      string
		req       svc.CreateFolderPermissionRequest
		accountID uuid.UUID
		setup     func(*mocks.MockFolderRepository, *mocks.MockFolderPermissionRepository, *mocks.MockProjectRepository, *mocks.MockUserRepository, *mocks.MockGroupRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name: "create_permission_with_access_check_success_account_folder",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			accountID: uuid.New(),
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, projectRepo *mocks.MockProjectRepository, userRepo *mocks.MockUserRepository, groupRepo *mocks.MockGroupRepository) {
				folderID := uuid.New()
				accountID := uuid.New()
				userID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
				}
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
			},
			wantErr: false,
		},
		{
			name: "create_permission_with_access_check_success_project_folder",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			accountID: uuid.New(),
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, projectRepo *mocks.MockProjectRepository, userRepo *mocks.MockUserRepository, groupRepo *mocks.MockGroupRepository) {
				folderID := uuid.New()
				projectID := uuid.New()
				accountID := uuid.New()
				userID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					ProjectID: &projectID,
					Name:      "Test Folder",
				}
				projectRepo.Projects[projectID] = &domain.Project{
					ID:        projectID,
					AccountID: accountID,
					Name:      "Test Project",
				}
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
			},
			wantErr: false,
		},
		{
			name: "fail_when_folder_not_belongs_to_account",
			req: svc.CreateFolderPermissionRequest{
				FolderID:       uuid.New(),
				TargetType:     domain.PermissionTargetUser,
				TargetID:       uuid.New(),
				PermissionType: domain.PermissionTypeRead,
				GrantedBy:      uuid.New(),
			},
			accountID: uuid.New(),
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, projectRepo *mocks.MockProjectRepository, userRepo *mocks.MockUserRepository, groupRepo *mocks.MockGroupRepository) {
				folderID := uuid.New()
				accountID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folderRepo := mocks.NewMockFolderRepository()
			permissionRepo := mocks.NewMockFolderPermissionRepository()
			userRepo := mocks.NewMockUserRepository()
			groupRepo := mocks.NewMockGroupRepository()
			projectRepo := mocks.NewMockProjectRepository()
			tt.setup(folderRepo, permissionRepo, projectRepo, userRepo, groupRepo)

			// Update IDs if created in setup
			if len(folderRepo.Folders) > 0 {
				for folderID, folder := range folderRepo.Folders {
					tt.req.FolderID = folderID
					if folder.AccountID != nil && tt.name == "create_permission_with_access_check_success_account_folder" {
						tt.accountID = *folder.AccountID
					}
					if folder.ProjectID != nil && tt.name == "create_permission_with_access_check_success_project_folder" {
						if project, ok := projectRepo.Projects[*folder.ProjectID]; ok {
							tt.accountID = project.AccountID
						}
					}
					break
				}
			}
			if len(userRepo.Users) > 0 {
				for id := range userRepo.Users {
					tt.req.TargetID = id
					break
				}
			}

			service := svc.NewFolderPermissionService(permissionRepo, folderRepo, projectRepo, userRepo, groupRepo)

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

func TestFolderPermissionService_GetPermissionsWithAccessCheck(t *testing.T) {
	tests := []struct {
		name      string
		folderID  uuid.UUID
		accountID uuid.UUID
		setup     func(*mocks.MockFolderRepository, *mocks.MockFolderPermissionRepository, *mocks.MockProjectRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "get_permissions_success",
			folderID:  uuid.New(),
			accountID: uuid.New(),
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, projectRepo *mocks.MockProjectRepository) {
				folderID := uuid.New()
				accountID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
				}
				permissionID := uuid.New()
				permissionRepo.Permissions[permissionID] = &domain.FolderPermission{
					ID:       permissionID,
					FolderID: folderID,
				}
			},
			wantErr: false,
		},
		{
			name:      "fail_when_folder_not_belongs_to_account",
			folderID:  uuid.New(),
			accountID: uuid.New(),
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, projectRepo *mocks.MockProjectRepository) {
				folderID := uuid.New()
				accountID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folderRepo := mocks.NewMockFolderRepository()
			permissionRepo := mocks.NewMockFolderPermissionRepository()
			userRepo := mocks.NewMockUserRepository()
			groupRepo := mocks.NewMockGroupRepository()
			projectRepo := mocks.NewMockProjectRepository()
			tt.setup(folderRepo, permissionRepo, projectRepo)

			// Update IDs if created in setup
			if len(folderRepo.Folders) > 0 {
				for folderID, folder := range folderRepo.Folders {
					tt.folderID = folderID
					if folder.AccountID != nil && tt.name == "get_permissions_success" {
						tt.accountID = *folder.AccountID
					}
					break
				}
			}

			service := svc.NewFolderPermissionService(permissionRepo, folderRepo, projectRepo, userRepo, groupRepo)

			permissions, err := service.GetPermissionsWithAccessCheck(context.Background(), tt.folderID, tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetPermissionsWithAccessCheck() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("GetPermissionsWithAccessCheck() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("GetPermissionsWithAccessCheck() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("GetPermissionsWithAccessCheck() unexpected error: %v", err)
					return
				}
				if permissions == nil {
					t.Errorf("GetPermissionsWithAccessCheck() expected permissions, got nil")
					return
				}
			}
		})
	}
}

func TestFolderPermissionService_UpdatePermissionWithAccessCheck(t *testing.T) {
	tests := []struct {
		name           string
		permissionID   uuid.UUID
		permissionType domain.PermissionType
		accountID      uuid.UUID
		setup          func(*mocks.MockFolderRepository, *mocks.MockFolderPermissionRepository, *mocks.MockProjectRepository)
		wantErr        bool
		errCode        domain.ErrorCode
	}{
		{
			name:           "update_permission_success",
			permissionID:   uuid.New(),
			permissionType: domain.PermissionTypeWrite,
			accountID:      uuid.New(),
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, projectRepo *mocks.MockProjectRepository) {
				folderID := uuid.New()
				accountID := uuid.New()
				permissionID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
				}
				permissionRepo.Permissions[permissionID] = &domain.FolderPermission{
					ID:             permissionID,
					FolderID:       folderID,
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
			setup: func(*mocks.MockFolderRepository, *mocks.MockFolderPermissionRepository, *mocks.MockProjectRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:           "fail_when_invalid_permission_type",
			permissionID:   uuid.New(),
			permissionType: domain.PermissionType("invalid"),
			accountID:      uuid.New(),
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, projectRepo *mocks.MockProjectRepository) {
				folderID := uuid.New()
				accountID := uuid.New()
				permissionID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
				}
				permissionRepo.Permissions[permissionID] = &domain.FolderPermission{
					ID:       permissionID,
					FolderID: folderID,
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folderRepo := mocks.NewMockFolderRepository()
			permissionRepo := mocks.NewMockFolderPermissionRepository()
			userRepo := mocks.NewMockUserRepository()
			groupRepo := mocks.NewMockGroupRepository()
			projectRepo := mocks.NewMockProjectRepository()
			tt.setup(folderRepo, permissionRepo, projectRepo)

			// Update IDs if created in setup
			if len(permissionRepo.Permissions) > 0 {
				for permissionID, permission := range permissionRepo.Permissions {
					tt.permissionID = permissionID
					if folder, ok := folderRepo.Folders[permission.FolderID]; ok && folder.AccountID != nil {
						tt.accountID = *folder.AccountID
					}
					break
				}
			}

			service := svc.NewFolderPermissionService(permissionRepo, folderRepo, projectRepo, userRepo, groupRepo)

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

func TestFolderPermissionService_DeletePermissionWithAccessCheck(t *testing.T) {
	tests := []struct {
		name         string
		permissionID uuid.UUID
		accountID    uuid.UUID
		setup        func(*mocks.MockFolderRepository, *mocks.MockFolderPermissionRepository, *mocks.MockProjectRepository)
		wantErr      bool
		errCode      domain.ErrorCode
	}{
		{
			name:         "delete_permission_success",
			permissionID: uuid.New(),
			accountID:    uuid.New(),
			setup: func(folderRepo *mocks.MockFolderRepository, permissionRepo *mocks.MockFolderPermissionRepository, projectRepo *mocks.MockProjectRepository) {
				folderID := uuid.New()
				accountID := uuid.New()
				permissionID := uuid.New()
				folderRepo.Folders[folderID] = &domain.Folder{
					ID:        folderID,
					AccountID: &accountID,
					Name:      "Test Folder",
				}
				permissionRepo.Permissions[permissionID] = &domain.FolderPermission{
					ID:       permissionID,
					FolderID: folderID,
				}
			},
			wantErr: false,
		},
		{
			name:         "fail_when_permission_not_found",
			permissionID: uuid.New(),
			accountID:    uuid.New(),
			setup: func(*mocks.MockFolderRepository, *mocks.MockFolderPermissionRepository, *mocks.MockProjectRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folderRepo := mocks.NewMockFolderRepository()
			permissionRepo := mocks.NewMockFolderPermissionRepository()
			userRepo := mocks.NewMockUserRepository()
			groupRepo := mocks.NewMockGroupRepository()
			projectRepo := mocks.NewMockProjectRepository()
			tt.setup(folderRepo, permissionRepo, projectRepo)

			// Update IDs if created in setup
			if len(permissionRepo.Permissions) > 0 {
				for permissionID, permission := range permissionRepo.Permissions {
					tt.permissionID = permissionID
					if folder, ok := folderRepo.Folders[permission.FolderID]; ok && folder.AccountID != nil {
						tt.accountID = *folder.AccountID
					}
					break
				}
			}

			service := svc.NewFolderPermissionService(permissionRepo, folderRepo, projectRepo, userRepo, groupRepo)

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
