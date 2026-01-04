package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestInviteService_CreateInvite(t *testing.T) {
	tests := []struct {
		name    string
		req     svc.CreateInviteRequest
		setup   func(*mocks.MockInviteRepository, *mocks.MockAccountRepository, *mocks.MockGroupRepository, *mocks.MockUserRepository)
		wantErr bool
		errCode domain.ErrorCode
	}{
		{
			name: "create_invite_for_account_success",
			req: svc.CreateInviteRequest{
				Email:     "test@example.com",
				AccountID: uuidPtr(uuid.New()),
				Role:      domain.AccountRoleMember,
				InvitedBy: uuid.New(),
			},
			setup: func(ir *mocks.MockInviteRepository, ar *mocks.MockAccountRepository, gr *mocks.MockGroupRepository, ur *mocks.MockUserRepository) {
				ur.Error = sql.ErrNoRows // User doesn't exist
			},
			wantErr: false,
		},
		{
			name: "create_invite_for_group_success",
			req: svc.CreateInviteRequest{
				Email:     "test@example.com",
				GroupID:   uuidPtr(uuid.New()),
				Role:      domain.AccountRoleMember,
				InvitedBy: uuid.New(),
			},
			setup: func(ir *mocks.MockInviteRepository, ar *mocks.MockAccountRepository, gr *mocks.MockGroupRepository, ur *mocks.MockUserRepository) {
				ur.Error = sql.ErrNoRows // User doesn't exist
			},
			wantErr: false,
		},
		{
			name: "fail_when_email_empty",
			req: svc.CreateInviteRequest{
				Email:     "",
				AccountID: uuidPtr(uuid.New()),
				Role:      domain.AccountRoleMember,
				InvitedBy: uuid.New(),
			},
			setup: func(*mocks.MockInviteRepository, *mocks.MockAccountRepository, *mocks.MockGroupRepository, *mocks.MockUserRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail_when_both_account_and_group",
			req: svc.CreateInviteRequest{
				Email:     "test@example.com",
				AccountID: uuidPtr(uuid.New()),
				GroupID:   uuidPtr(uuid.New()),
				Role:      domain.AccountRoleMember,
				InvitedBy: uuid.New(),
			},
			setup: func(*mocks.MockInviteRepository, *mocks.MockAccountRepository, *mocks.MockGroupRepository, *mocks.MockUserRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail_when_neither_account_nor_group",
			req: svc.CreateInviteRequest{
				Email:     "test@example.com",
				AccountID: nil,
				GroupID:   nil,
				Role:      domain.AccountRoleMember,
				InvitedBy: uuid.New(),
			},
			setup: func(*mocks.MockInviteRepository, *mocks.MockAccountRepository, *mocks.MockGroupRepository, *mocks.MockUserRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail_when_user_already_exists",
			req: svc.CreateInviteRequest{
				Email:     "existing@example.com",
				AccountID: uuidPtr(uuid.New()),
				Role:      domain.AccountRoleMember,
				InvitedBy: uuid.New(),
			},
			setup: func(ir *mocks.MockInviteRepository, ar *mocks.MockAccountRepository, gr *mocks.MockGroupRepository, ur *mocks.MockUserRepository) {
				ur.UsersByEmail["existing@example.com"] = &domain.User{Email: "existing@example.com"}
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		// Note: Testing pending invite check requires matching AccountID/GroupID
		// Skipping for now as it requires more complex setup
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ir := mocks.NewMockInviteRepository()
			ar := mocks.NewMockAccountRepository()
			gr := mocks.NewMockGroupRepository()
			ur := mocks.NewMockUserRepository()
			tt.setup(ir, ar, gr, ur)

			accountSvc := svc.NewAccountService(ar, ur)
			groupSvc := svc.NewGroupService(gr, ar, ur)
			service := svc.NewInviteService(ir, ar, gr, ur, accountSvc, groupSvc)
			ctx := context.Background()

			invite, err := service.CreateInvite(ctx, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateInvite() expected error, got nil")
					return
				}
				if appErr, ok := err.(*domain.AppError); ok {
					if appErr.Code != tt.errCode {
						t.Errorf("CreateInvite() error code = %v, want %v", appErr.Code, tt.errCode)
					}
				}
			} else {
				if err != nil {
					t.Errorf("CreateInvite() error = %v", err)
					return
				}
				if invite == nil {
					t.Errorf("CreateInvite() returned nil invite")
					return
				}
				if invite.Email != tt.req.Email {
					t.Errorf("CreateInvite() invite.Email = %v, want %v", invite.Email, tt.req.Email)
				}
			}
		})
	}
}

func TestInviteService_AcceptInvite(t *testing.T) {
	tests := []struct {
		name     string
		inviteID uuid.UUID
		userID   uuid.UUID
		setup    func(*mocks.MockInviteRepository, *mocks.MockAccountRepository, *mocks.MockGroupRepository, *mocks.MockUserRepository)
		wantErr  bool
		errCode  domain.ErrorCode
	}{
		{
			name:     "accept_account_invite_success",
			inviteID: uuid.Nil, // Will be set from setup
			userID:   uuid.Nil, // Will be set from setup
			setup: func(ir *mocks.MockInviteRepository, ar *mocks.MockAccountRepository, gr *mocks.MockGroupRepository, ur *mocks.MockUserRepository) {
				accountID := uuid.New()
				inviteID := uuid.New()
				userID := uuid.New()
				invite := &domain.Invite{
					ID:        inviteID,
					Email:     "test@example.com",
					AccountID: &accountID,
					Role:      domain.AccountRoleMember,
					Status:    domain.InviteStatusPending,
					ExpiresAt: time.Now().Add(24 * time.Hour),
				}
				ir.Invites[inviteID] = invite

				user := &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
				ur.Users[userID] = user
				ur.UsersByEmail["test@example.com"] = user

				ar.Accounts[accountID] = &domain.Account{ID: accountID}
				ar.Members[accountID] = make(map[uuid.UUID]*domain.AccountMember)
			},
			wantErr: false,
		},
		{
			name:     "fail_when_invite_not_found",
			inviteID: uuid.New(),
			userID:   uuid.New(),
			setup: func(*mocks.MockInviteRepository, *mocks.MockAccountRepository, *mocks.MockGroupRepository, *mocks.MockUserRepository) {
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name:     "fail_when_invite_expired",
			inviteID: uuid.Nil,
			userID:   uuid.Nil,
			setup: func(ir *mocks.MockInviteRepository, ar *mocks.MockAccountRepository, gr *mocks.MockGroupRepository, ur *mocks.MockUserRepository) {
				inviteID := uuid.New()
				userID := uuid.New()
				invite := &domain.Invite{
					ID:        inviteID,
					Email:     "test@example.com",
					Status:    domain.InviteStatusPending,
					ExpiresAt: time.Now().Add(-24 * time.Hour), // Expired
				}
				ir.Invites[inviteID] = invite

				user := &domain.User{
					ID:    userID,
					Email: "test@example.com",
				}
				ur.Users[userID] = user
				ur.UsersByEmail["test@example.com"] = user
			},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name:     "fail_when_email_mismatch",
			inviteID: uuid.Nil,
			userID:   uuid.Nil,
			setup: func(ir *mocks.MockInviteRepository, ar *mocks.MockAccountRepository, gr *mocks.MockGroupRepository, ur *mocks.MockUserRepository) {
				inviteID := uuid.New()
				userID := uuid.New()
				invite := &domain.Invite{
					ID:        inviteID,
					Email:     "invite@example.com",
					Status:    domain.InviteStatusPending,
					ExpiresAt: time.Now().Add(24 * time.Hour),
				}
				ir.Invites[inviteID] = invite

				user := &domain.User{
					ID:    userID,
					Email: "different@example.com",
				}
				ur.Users[userID] = user
				ur.UsersByEmail["different@example.com"] = user
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ir := mocks.NewMockInviteRepository()
			ar := mocks.NewMockAccountRepository()
			gr := mocks.NewMockGroupRepository()
			ur := mocks.NewMockUserRepository()
			tt.setup(ir, ar, gr, ur)

			// Get inviteID and userID from setup if they were set
			inviteID := tt.inviteID
			userID := tt.userID
			if inviteID == uuid.Nil {
				for id := range ir.Invites {
					inviteID = id
					break
				}
			}
			if userID == uuid.Nil {
				for id := range ur.Users {
					userID = id
					break
				}
			}
			// If still nil, skip test
			if inviteID == uuid.Nil || userID == uuid.Nil {
				t.Skip("Skipping test: inviteID or userID not set")
				return
			}

			accountSvc := svc.NewAccountService(ar, ur)
			groupSvc := svc.NewGroupService(gr, ar, ur)
			service := svc.NewInviteService(ir, ar, gr, ur, accountSvc, groupSvc)
			ctx := context.Background()

			err := service.AcceptInvite(ctx, inviteID, userID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AcceptInvite() expected error, got nil")
					return
				}
				if appErr, ok := err.(*domain.AppError); ok {
					if appErr.Code != tt.errCode {
						t.Errorf("AcceptInvite() error code = %v, want %v", appErr.Code, tt.errCode)
					}
				}
			} else {
				if err != nil {
					t.Errorf("AcceptInvite() error = %v", err)
					return
				}
			}
		})
	}
}

func TestInviteService_GetPendingInvitesByEmail(t *testing.T) {
	ir := mocks.NewMockInviteRepository()
	ar := mocks.NewMockAccountRepository()
	gr := mocks.NewMockGroupRepository()
	ur := mocks.NewMockUserRepository()

	invite1 := &domain.Invite{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Status:    domain.InviteStatusPending,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	invite2 := &domain.Invite{
		ID:        uuid.New(),
		Email:     "test@example.com",
		Status:    domain.InviteStatusPending,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	ir.Invites[invite1.ID] = invite1
	ir.Invites[invite2.ID] = invite2
	ir.InvitesByEmail["test@example.com"] = []*domain.Invite{invite1, invite2}

	accountSvc := svc.NewAccountService(ar, ur)
	groupSvc := svc.NewGroupService(gr, ar, ur)
	service := svc.NewInviteService(ir, ar, gr, ur, accountSvc, groupSvc)
	ctx := context.Background()

	invites, err := service.GetPendingInvitesByEmail(ctx, "test@example.com")
	if err != nil {
		t.Errorf("GetPendingInvitesByEmail() error = %v", err)
		return
	}
	if len(invites) != 2 {
		t.Errorf("GetPendingInvitesByEmail() = %v invites, want 2", len(invites))
	}
}

func TestInviteService_RejectInvite(t *testing.T) {
	inviteID := uuid.New()
	userID := uuid.New()

	ir := mocks.NewMockInviteRepository()
	ar := mocks.NewMockAccountRepository()
	gr := mocks.NewMockGroupRepository()
	ur := mocks.NewMockUserRepository()

	invite := &domain.Invite{
		ID:        inviteID,
		Email:     "test@example.com",
		Status:    domain.InviteStatusPending,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	ir.Invites[inviteID] = invite

	user := &domain.User{
		ID:    userID,
		Email: "test@example.com",
	}
	ur.Users[userID] = user

	accountSvc := svc.NewAccountService(ar, ur)
	groupSvc := svc.NewGroupService(gr, ar, ur)
	service := svc.NewInviteService(ir, ar, gr, ur, accountSvc, groupSvc)
	ctx := context.Background()

	err := service.RejectInvite(ctx, inviteID, userID)
	if err != nil {
		t.Errorf("RejectInvite() error = %v", err)
		return
	}

	if invite.Status != domain.InviteStatusCancelled {
		t.Errorf("RejectInvite() status = %v, want %v", invite.Status, domain.InviteStatusCancelled)
	}
}

func uuidPtr(u uuid.UUID) *uuid.UUID {
	return &u
}
