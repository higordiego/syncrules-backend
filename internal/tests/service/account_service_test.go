package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestAccountService_CreateAccount(t *testing.T) {
	tests := []struct {
		name    string
		req     svc.CreateAccountRequest
		setup   func(*mocks.MockAccountRepository, *mocks.MockUserRepository)
		wantErr bool
		errCode domain.ErrorCode
	}{
		{
			name: "create_account_success",
			req: svc.CreateAccountRequest{
				Name:      "Test Account",
				CreatedBy: uuid.New(),
			},
			setup: func(accountRepo *mocks.MockAccountRepository, userRepo *mocks.MockUserRepository) {
				userID := uuid.New()
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
			},
			wantErr: false,
		},
		{
			name: "fail_when_name_empty",
			req: svc.CreateAccountRequest{
				Name:      "",
				CreatedBy: uuid.New(),
			},
			setup:   func(*mocks.MockAccountRepository, *mocks.MockUserRepository) {},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail_when_user_not_found",
			req: svc.CreateAccountRequest{
				Name:      "Test Account",
				CreatedBy: uuid.New(),
			},
			setup:   func(*mocks.MockAccountRepository, *mocks.MockUserRepository) {},
			wantErr: true,
			errCode: domain.ErrCodeAuthRequired,
		},
		{
			name: "create_account_with_unique_slug",
			req: svc.CreateAccountRequest{
				Name:      "Test Account",
				CreatedBy: uuid.New(),
			},
			setup: func(accountRepo *mocks.MockAccountRepository, userRepo *mocks.MockUserRepository) {
				userID := uuid.New()
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
				// Add existing account with same slug
				existingAccount := &domain.Account{
					ID:   uuid.New(),
					Name: "Test Account",
					Slug: "test-account",
				}
				accountRepo.Accounts[existingAccount.ID] = existingAccount
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := mocks.NewMockAccountRepository()
			userRepo := mocks.NewMockUserRepository()
			tt.setup(accountRepo, userRepo)

			service := svc.NewAccountService(accountRepo, userRepo)

			// Update CreatedBy in req if needed
			if len(userRepo.Users) > 0 {
				for userID := range userRepo.Users {
					tt.req.CreatedBy = userID
					break
				}
			}

			account, err := service.CreateAccount(context.Background(), tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateAccount() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("CreateAccount() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("CreateAccount() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("CreateAccount() unexpected error: %v", err)
					return
				}
				if account == nil {
					t.Errorf("CreateAccount() expected account, got nil")
					return
				}
				if account.Name != tt.req.Name {
					t.Errorf("CreateAccount() account name = %v, want %v", account.Name, tt.req.Name)
				}
				// Verify creator was added as owner
				member, err := accountRepo.GetMember(context.Background(), account.ID, tt.req.CreatedBy)
				if err != nil {
					t.Errorf("CreateAccount() creator should be added as member: %v", err)
				}
				if member.Role != domain.AccountRoleOwner {
					t.Errorf("CreateAccount() creator role = %v, want %v", member.Role, domain.AccountRoleOwner)
				}
			}
		})
	}
}

func TestAccountService_GetAccountByID(t *testing.T) {
	tests := []struct {
		name      string
		accountID uuid.UUID
		setup     func(*mocks.MockAccountRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "get_account_success",
			accountID: uuid.New(),
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
			},
			wantErr: false,
		},
		{
			name:      "fail_when_account_not_found",
			accountID: uuid.New(),
			setup:     func(*mocks.MockAccountRepository) {},
			wantErr:   true,
			errCode:   domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := mocks.NewMockAccountRepository()
			userRepo := mocks.NewMockUserRepository()
			tt.setup(accountRepo)

			service := svc.NewAccountService(accountRepo, userRepo)

			// Update accountID if account was created in setup
			if len(accountRepo.Accounts) > 0 {
				for id := range accountRepo.Accounts {
					tt.accountID = id
					break
				}
			}

			account, err := service.GetAccountByID(context.Background(), tt.accountID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetAccountByID() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("GetAccountByID() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("GetAccountByID() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("GetAccountByID() unexpected error: %v", err)
					return
				}
				if account == nil {
					t.Errorf("GetAccountByID() expected account, got nil")
					return
				}
				if account.ID != tt.accountID {
					t.Errorf("GetAccountByID() account ID = %v, want %v", account.ID, tt.accountID)
				}
			}
		})
	}
}

func TestAccountService_GetAccountsByUserID(t *testing.T) {
	tests := []struct {
		name    string
		userID  uuid.UUID
		setup   func(*mocks.MockAccountRepository)
		wantErr bool
	}{
		{
			name:   "get_accounts_success",
			userID: uuid.New(),
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				accountRepo.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				accountRepo.Members[accountID][userID] = &domain.AccountMember{
					ID:        uuid.New(),
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleOwner,
				}
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := mocks.NewMockAccountRepository()
			userRepo := mocks.NewMockUserRepository()
			tt.setup(accountRepo)

			// Update userID if member was created in setup
			if len(accountRepo.Members) > 0 {
				for accountID, members := range accountRepo.Members {
					for userID := range members {
						tt.userID = userID
						_ = accountID
						break
					}
					break
				}
			}

			service := svc.NewAccountService(accountRepo, userRepo)

			accounts, err := service.GetAccountsByUserID(context.Background(), tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetAccountsByUserID() expected error, got nil")
					return
				}
			} else {
				if err != nil {
					t.Errorf("GetAccountsByUserID() unexpected error: %v", err)
					return
				}
				if accounts == nil {
					t.Errorf("GetAccountsByUserID() expected accounts, got nil")
					return
				}
			}
		})
	}
}

func TestAccountService_UpdateAccount(t *testing.T) {
	tests := []struct {
		name       string
		accountID  uuid.UUID
		nameUpdate string
		plan       domain.Plan
		setup      func(*mocks.MockAccountRepository)
		wantErr    bool
		errCode    domain.ErrorCode
	}{
		{
			name:       "update_account_success",
			accountID:  uuid.New(),
			nameUpdate: "Updated Name",
			plan:       domain.PlanFreemium,
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Original Name",
					Plan: domain.PlanFreemium,
				}
			},
			wantErr: false,
		},
		{
			name:       "fail_when_account_not_found",
			accountID:  uuid.New(),
			nameUpdate: "Updated Name",
			plan:       domain.PlanFreemium,
			setup:      func(*mocks.MockAccountRepository) {},
			wantErr:    true,
			errCode:    domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := mocks.NewMockAccountRepository()
			userRepo := mocks.NewMockUserRepository()
			tt.setup(accountRepo)

			// Update accountID if account was created in setup
			if len(accountRepo.Accounts) > 0 {
				for id := range accountRepo.Accounts {
					tt.accountID = id
					break
				}
			}

			service := svc.NewAccountService(accountRepo, userRepo)

			account, err := service.UpdateAccount(context.Background(), tt.accountID, tt.nameUpdate, tt.plan)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateAccount() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("UpdateAccount() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("UpdateAccount() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("UpdateAccount() unexpected error: %v", err)
					return
				}
				if account == nil {
					t.Errorf("UpdateAccount() expected account, got nil")
					return
				}
				if account.Name != tt.nameUpdate {
					t.Errorf("UpdateAccount() account name = %v, want %v", account.Name, tt.nameUpdate)
				}
			}
		})
	}
}

func TestAccountService_DeleteAccount(t *testing.T) {
	tests := []struct {
		name      string
		accountID uuid.UUID
		userID    uuid.UUID
		setup     func(*mocks.MockAccountRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "delete_account_success",
			accountID: uuid.New(),
			userID:    uuid.New(),
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				accountRepo.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				accountRepo.Members[accountID][userID] = &domain.AccountMember{
					ID:        uuid.New(),
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleOwner,
				}
				// Add another account so user has more than one
				accountID2 := uuid.New()
				accountRepo.Accounts[accountID2] = &domain.Account{
					ID:   accountID2,
					Name: "Test Account 2",
				}
				accountRepo.Members[accountID2] = make(map[uuid.UUID]*domain.AccountMember)
				accountRepo.Members[accountID2][userID] = &domain.AccountMember{
					ID:        uuid.New(),
					AccountID: accountID2,
					UserID:    userID,
					Role:      domain.AccountRoleOwner,
				}
			},
			wantErr: false,
		},
		{
			name:      "fail_when_account_not_found",
			accountID: uuid.New(),
			userID:    uuid.New(),
			setup:     func(*mocks.MockAccountRepository) {},
			wantErr:   true,
			errCode:   domain.ErrCodeNotFound,
		},
		{
			name:      "fail_when_user_not_member",
			accountID: uuid.New(),
			userID:    uuid.New(),
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
		{
			name:      "fail_when_not_owner",
			accountID: uuid.New(),
			userID:    uuid.New(),
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				accountRepo.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				accountRepo.Members[accountID][userID] = &domain.AccountMember{
					ID:        uuid.New(),
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
		{
			name:      "fail_when_last_account",
			accountID: uuid.New(),
			userID:    uuid.New(),
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				accountRepo.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				accountRepo.Members[accountID][userID] = &domain.AccountMember{
					ID:        uuid.New(),
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleOwner,
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := mocks.NewMockAccountRepository()
			userRepo := mocks.NewMockUserRepository()
			tt.setup(accountRepo)

			// Update IDs if created in setup
			if len(accountRepo.Accounts) > 0 {
				for accountID := range accountRepo.Accounts {
					tt.accountID = accountID
					if members, ok := accountRepo.Members[accountID]; ok {
						for userID := range members {
							tt.userID = userID
							break
						}
					}
					break
				}
			}

			service := svc.NewAccountService(accountRepo, userRepo)

			err := service.DeleteAccount(context.Background(), tt.accountID, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeleteAccount() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("DeleteAccount() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("DeleteAccount() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("DeleteAccount() unexpected error: %v", err)
					return
				}
				// Verify account was deleted
				_, err := accountRepo.GetByID(context.Background(), tt.accountID)
				if err == nil {
					t.Errorf("DeleteAccount() account should be deleted")
				}
			}
		})
	}
}

func TestAccountService_AddAccountMember(t *testing.T) {
	tests := []struct {
		name      string
		accountID uuid.UUID
		userID    uuid.UUID
		role      domain.AccountRole
		setup     func(*mocks.MockAccountRepository, *mocks.MockUserRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "add_member_success",
			accountID: uuid.New(),
			userID:    uuid.New(),
			role:      domain.AccountRoleMember,
			setup: func(accountRepo *mocks.MockAccountRepository, userRepo *mocks.MockUserRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
			},
			wantErr: false,
		},
		{
			name:      "fail_when_account_not_found",
			accountID: uuid.New(),
			userID:    uuid.New(),
			role:      domain.AccountRoleMember,
			setup:     func(*mocks.MockAccountRepository, *mocks.MockUserRepository) {},
			wantErr:   true,
			errCode:   domain.ErrCodeNotFound,
		},
		{
			name:      "fail_when_user_not_found",
			accountID: uuid.New(),
			userID:    uuid.New(),
			role:      domain.AccountRoleMember,
			setup: func(accountRepo *mocks.MockAccountRepository, userRepo *mocks.MockUserRepository) {
				accountID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:      "fail_when_invalid_role",
			accountID: uuid.New(),
			userID:    uuid.New(),
			role:      domain.AccountRole("invalid"),
			setup: func(accountRepo *mocks.MockAccountRepository, userRepo *mocks.MockUserRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				userRepo.Users[userID] = &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := mocks.NewMockAccountRepository()
			userRepo := mocks.NewMockUserRepository()
			tt.setup(accountRepo, userRepo)

			// Update IDs if created in setup
			if len(accountRepo.Accounts) > 0 {
				for accountID := range accountRepo.Accounts {
					tt.accountID = accountID
					break
				}
			}
			if len(userRepo.Users) > 0 {
				for userID := range userRepo.Users {
					tt.userID = userID
					break
				}
			}

			service := svc.NewAccountService(accountRepo, userRepo)

			err := service.AddAccountMember(context.Background(), tt.accountID, tt.userID, tt.role)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AddAccountMember() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("AddAccountMember() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("AddAccountMember() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("AddAccountMember() unexpected error: %v", err)
					return
				}
				// Verify member was added
				member, err := accountRepo.GetMember(context.Background(), tt.accountID, tt.userID)
				if err != nil {
					t.Errorf("AddAccountMember() member should be added: %v", err)
				}
				if member.Role != tt.role {
					t.Errorf("AddAccountMember() member role = %v, want %v", member.Role, tt.role)
				}
			}
		})
	}
}

func TestAccountService_RemoveAccountMember(t *testing.T) {
	tests := []struct {
		name      string
		accountID uuid.UUID
		userID    uuid.UUID
		setup     func(*mocks.MockAccountRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "remove_member_success",
			accountID: uuid.New(),
			userID:    uuid.New(),
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				accountRepo.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				accountRepo.Members[accountID][userID] = &domain.AccountMember{
					ID:        uuid.New(),
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
				}
			},
			wantErr: false,
		},
		{
			name:      "fail_when_member_not_found",
			accountID: uuid.New(),
			userID:    uuid.New(),
			setup:     func(*mocks.MockAccountRepository) {},
			wantErr:   true,
			errCode:   domain.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := mocks.NewMockAccountRepository()
			userRepo := mocks.NewMockUserRepository()
			tt.setup(accountRepo)

			// Update IDs if created in setup
			if len(accountRepo.Members) > 0 {
				for accountID, members := range accountRepo.Members {
					tt.accountID = accountID
					for userID := range members {
						tt.userID = userID
						break
					}
					break
				}
			}

			service := svc.NewAccountService(accountRepo, userRepo)

			err := service.RemoveAccountMember(context.Background(), tt.accountID, tt.userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("RemoveAccountMember() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("RemoveAccountMember() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("RemoveAccountMember() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("RemoveAccountMember() unexpected error: %v", err)
					return
				}
				// Verify member was removed
				_, err := accountRepo.GetMember(context.Background(), tt.accountID, tt.userID)
				if err == nil {
					t.Errorf("RemoveAccountMember() member should be removed")
				}
			}
		})
	}
}

func TestAccountService_UpdateAccountMemberRole(t *testing.T) {
	tests := []struct {
		name      string
		accountID uuid.UUID
		userID    uuid.UUID
		role      domain.AccountRole
		setup     func(*mocks.MockAccountRepository)
		wantErr   bool
		errCode   domain.ErrorCode
	}{
		{
			name:      "update_role_success",
			accountID: uuid.New(),
			userID:    uuid.New(),
			role:      domain.AccountRoleAdmin,
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				accountRepo.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				accountRepo.Members[accountID][userID] = &domain.AccountMember{
					ID:        uuid.New(),
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
				}
			},
			wantErr: false,
		},
		{
			name:      "fail_when_member_not_found",
			accountID: uuid.New(),
			userID:    uuid.New(),
			role:      domain.AccountRoleAdmin,
			setup:     func(*mocks.MockAccountRepository) {},
			wantErr:   true,
			errCode:   domain.ErrCodeNotFound,
		},
		{
			name:      "fail_when_invalid_role",
			accountID: uuid.New(),
			userID:    uuid.New(),
			role:      domain.AccountRole("invalid"),
			setup: func(accountRepo *mocks.MockAccountRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				accountRepo.Accounts[accountID] = &domain.Account{
					ID:   accountID,
					Name: "Test Account",
				}
				accountRepo.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
				accountRepo.Members[accountID][userID] = &domain.AccountMember{
					ID:        uuid.New(),
					AccountID: accountID,
					UserID:    userID,
					Role:      domain.AccountRoleMember,
				}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := mocks.NewMockAccountRepository()
			userRepo := mocks.NewMockUserRepository()
			tt.setup(accountRepo)

			// Update IDs if created in setup
			if len(accountRepo.Members) > 0 {
				for accountID, members := range accountRepo.Members {
					tt.accountID = accountID
					for userID := range members {
						tt.userID = userID
						break
					}
					break
				}
			}

			service := svc.NewAccountService(accountRepo, userRepo)

			err := service.UpdateAccountMemberRole(context.Background(), tt.accountID, tt.userID, tt.role)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateAccountMemberRole() expected error, got nil")
					return
				}
				appErr, ok := err.(*domain.AppError)
				if !ok {
					t.Errorf("UpdateAccountMemberRole() expected AppError, got %T", err)
					return
				}
				if appErr.Code != tt.errCode {
					t.Errorf("UpdateAccountMemberRole() error code = %v, want %v", appErr.Code, tt.errCode)
				}
			} else {
				if err != nil {
					t.Errorf("UpdateAccountMemberRole() unexpected error: %v", err)
					return
				}
				// Verify role was updated
				member, err := accountRepo.GetMember(context.Background(), tt.accountID, tt.userID)
				if err != nil {
					t.Errorf("UpdateAccountMemberRole() member should exist: %v", err)
				}
				if member.Role != tt.role {
					t.Errorf("UpdateAccountMemberRole() member role = %v, want %v", member.Role, tt.role)
				}
			}
		})
	}
}
