package service

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestGroupService_CreateGroup(t *testing.T) {
	tests := []struct {
		name    string
		req     svc.CreateGroupRequest
		setup   func(*mocks.MockGroupRepository, *mocks.MockAccountRepository, *mocks.MockUserRepository)
		wantErr bool
		errCode domain.ErrorCode
	}{
		{
			name: "create_group_success",
			req: svc.CreateGroupRequest{
				AccountIDs:  []uuid.UUID{uuid.New()},
				Name:        "Test Group",
				Description: stringPtr("Test Description"),
				CreatedBy:   uuid.New(),
			},
			setup: func(gr *mocks.MockGroupRepository, ar *mocks.MockAccountRepository, ur *mocks.MockUserRepository) {
				accountID := uuid.New()
				userID := uuid.New()
				ar.Accounts[accountID] = &domain.Account{ID: accountID}
				ar.Members[accountID] = map[uuid.UUID]*domain.AccountMember{
					userID: {AccountID: accountID, UserID: userID},
				}
			},
			wantErr: false,
		},
		{
			name: "fail_when_name_empty",
			req: svc.CreateGroupRequest{
				AccountIDs: []uuid.UUID{uuid.New()},
				Name:       "",
				CreatedBy:  uuid.New(),
			},
			setup:   func(*mocks.MockGroupRepository, *mocks.MockAccountRepository, *mocks.MockUserRepository) {},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail_when_no_accounts",
			req: svc.CreateGroupRequest{
				AccountIDs: []uuid.UUID{},
				Name:       "Test Group",
				CreatedBy:  uuid.New(),
			},
			setup:   func(*mocks.MockGroupRepository, *mocks.MockAccountRepository, *mocks.MockUserRepository) {},
			wantErr: true,
			errCode: domain.ErrCodeValidation,
		},
		{
			name: "fail_when_account_not_found",
			req: svc.CreateGroupRequest{
				AccountIDs: []uuid.UUID{uuid.New()},
				Name:       "Test Group",
				CreatedBy:  uuid.New(),
			},
			setup: func(gr *mocks.MockGroupRepository, ar *mocks.MockAccountRepository, ur *mocks.MockUserRepository) {
				ar.Error = sql.ErrNoRows
			},
			wantErr: true,
			errCode: domain.ErrCodeNotFound,
		},
		{
			name: "fail_when_user_not_member",
			req: svc.CreateGroupRequest{
				AccountIDs: []uuid.UUID{uuid.New()},
				Name:       "Test Group",
				CreatedBy:  uuid.New(),
			},
			setup: func(gr *mocks.MockGroupRepository, ar *mocks.MockAccountRepository, ur *mocks.MockUserRepository) {
				accountID := uuid.New()
				ar.Accounts[accountID] = &domain.Account{ID: accountID}
				ar.Members[accountID] = map[uuid.UUID]*domain.AccountMember{}
			},
			wantErr: true,
			errCode: domain.ErrCodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gr := mocks.NewMockGroupRepository()
			ar := mocks.NewMockAccountRepository()
			ur := mocks.NewMockUserRepository()
			tt.setup(gr, ar, ur)

			service := svc.NewGroupService(gr, ar, ur)
			ctx := context.Background()

			// Ajustar AccountIDs no req para usar os IDs corretos do setup
			if len(tt.req.AccountIDs) > 0 && tt.name != "fail_when_no_accounts" {
				for accountID := range ar.Accounts {
					tt.req.AccountIDs[0] = accountID
					if len(ar.Members[accountID]) > 0 {
						for userID := range ar.Members[accountID] {
							tt.req.CreatedBy = userID
						}
					}
					break
				}
			}

			group, err := service.CreateGroup(ctx, tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateGroup() expected error, got nil")
					return
				}
				if appErr, ok := err.(*domain.AppError); ok {
					if appErr.Code != tt.errCode {
						t.Errorf("CreateGroup() error code = %v, want %v", appErr.Code, tt.errCode)
					}
				}
			} else {
				if err != nil {
					t.Errorf("CreateGroup() error = %v", err)
					return
				}
				if group == nil {
					t.Errorf("CreateGroup() returned nil group")
					return
				}
				if group.Name != tt.req.Name {
					t.Errorf("CreateGroup() group.Name = %v, want %v", group.Name, tt.req.Name)
				}
			}
		})
	}
}

func TestGroupService_GetGroupByID(t *testing.T) {
	groupID := uuid.New()
	group := &domain.Group{
		ID:   groupID,
		Name: "Test Group",
	}

	gr := mocks.NewMockGroupRepository()
	gr.Groups[groupID] = group

	service := svc.NewGroupService(gr, mocks.NewMockAccountRepository(), mocks.NewMockUserRepository())
	ctx := context.Background()

	got, err := service.GetGroupByID(ctx, groupID)
	if err != nil {
		t.Errorf("GetGroupByID() error = %v", err)
		return
	}
	if got.ID != groupID {
		t.Errorf("GetGroupByID() = %v, want %v", got.ID, groupID)
	}
}

func TestGroupService_ListGroupsByAccountID(t *testing.T) {
	accountID := uuid.New()
	group1 := &domain.Group{ID: uuid.New(), AccountIDs: []uuid.UUID{accountID}}
	group2 := &domain.Group{ID: uuid.New(), AccountIDs: []uuid.UUID{accountID}}

	gr := mocks.NewMockGroupRepository()
	gr.Groups[group1.ID] = group1
	gr.Groups[group2.ID] = group2
	gr.GroupAccountIDs[group1.ID] = []uuid.UUID{accountID}
	gr.GroupAccountIDs[group2.ID] = []uuid.UUID{accountID}

	service := svc.NewGroupService(gr, mocks.NewMockAccountRepository(), mocks.NewMockUserRepository())
	ctx := context.Background()

	groups, err := service.ListGroupsByAccountID(ctx, accountID)
	if err != nil {
		t.Errorf("ListGroupsByAccountID() error = %v", err)
		return
	}
	if len(groups) != 2 {
		t.Errorf("ListGroupsByAccountID() = %v groups, want 2", len(groups))
	}
}

func TestGroupService_UpdateGroup(t *testing.T) {
	groupID := uuid.New()
	group := &domain.Group{
		ID:   groupID,
		Name: "Old Name",
	}

	gr := mocks.NewMockGroupRepository()
	gr.Groups[groupID] = group

	service := svc.NewGroupService(gr, mocks.NewMockAccountRepository(), mocks.NewMockUserRepository())
	ctx := context.Background()

	newName := "New Name"
	req := svc.UpdateGroupRequest{
		Name: &newName,
	}

	updated, err := service.UpdateGroup(ctx, groupID, req)
	if err != nil {
		t.Errorf("UpdateGroup() error = %v", err)
		return
	}
	if updated.Name != newName {
		t.Errorf("UpdateGroup() name = %v, want %v", updated.Name, newName)
	}
}

func TestGroupService_DeleteGroup(t *testing.T) {
	groupID := uuid.New()
	group := &domain.Group{ID: groupID}

	gr := mocks.NewMockGroupRepository()
	gr.Groups[groupID] = group

	service := svc.NewGroupService(gr, mocks.NewMockAccountRepository(), mocks.NewMockUserRepository())
	ctx := context.Background()

	err := service.DeleteGroup(ctx, groupID)
	if err != nil {
		t.Errorf("DeleteGroup() error = %v", err)
		return
	}
	if _, exists := gr.Groups[groupID]; exists {
		t.Errorf("DeleteGroup() group still exists")
	}
}

func TestGroupService_AddGroupMember(t *testing.T) {
	groupID := uuid.New()
	userID := uuid.New()
	accountID := uuid.New()

	group := &domain.Group{
		ID:         groupID,
		AccountIDs: []uuid.UUID{accountID},
	}

	gr := mocks.NewMockGroupRepository()
	gr.Groups[groupID] = group
	gr.GroupAccountIDs[groupID] = []uuid.UUID{accountID}

	ar := mocks.NewMockAccountRepository()
	ar.Accounts[accountID] = &domain.Account{ID: accountID}
	ar.Members[accountID] = map[uuid.UUID]*domain.AccountMember{
		userID: {AccountID: accountID, UserID: userID},
	}

	ur := mocks.NewMockUserRepository()
	ur.Users[userID] = &domain.User{ID: userID}

	service := svc.NewGroupService(gr, ar, ur)
	ctx := context.Background()

	req := svc.AddGroupMemberRequest{
		UserID:  userID,
		AddedBy: userID,
	}

	err := service.AddGroupMember(ctx, groupID, req)
	if err != nil {
		t.Errorf("AddGroupMember() error = %v", err)
		return
	}
}

func TestGroupService_RemoveGroupMember(t *testing.T) {
	groupID := uuid.New()
	userID := uuid.New()

	group := &domain.Group{ID: groupID}
	gr := mocks.NewMockGroupRepository()
	gr.Groups[groupID] = group
	gr.GroupMembers[groupID] = map[uuid.UUID]*domain.GroupMember{
		userID: {ID: uuid.New(), GroupID: groupID, UserID: userID},
	}

	service := svc.NewGroupService(gr, mocks.NewMockAccountRepository(), mocks.NewMockUserRepository())
	ctx := context.Background()

	err := service.RemoveGroupMember(ctx, groupID, userID)
	if err != nil {
		t.Errorf("RemoveGroupMember() error = %v", err)
		return
	}
}

func TestGroupService_ListGroupMembers(t *testing.T) {
	groupID := uuid.New()
	member1 := &domain.GroupMember{ID: uuid.New(), GroupID: groupID, UserID: uuid.New()}
	member2 := &domain.GroupMember{ID: uuid.New(), GroupID: groupID, UserID: uuid.New()}

	gr := mocks.NewMockGroupRepository()
	gr.Groups[groupID] = &domain.Group{ID: groupID}
	gr.GroupMembers[groupID] = map[uuid.UUID]*domain.GroupMember{
		member1.UserID: member1,
		member2.UserID: member2,
	}

	service := svc.NewGroupService(gr, mocks.NewMockAccountRepository(), mocks.NewMockUserRepository())
	ctx := context.Background()

	members, err := service.ListGroupMembers(ctx, groupID)
	if err != nil {
		t.Errorf("ListGroupMembers() error = %v", err)
		return
	}
	if len(members) != 2 {
		t.Errorf("ListGroupMembers() = %v members, want 2", len(members))
	}
}

func stringPtr(s string) *string {
	return &s
}
