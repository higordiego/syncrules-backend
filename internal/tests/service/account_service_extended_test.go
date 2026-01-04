package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestAccountService_GetAccountMembers(t *testing.T) {
	accountID := uuid.New()
	userID1 := uuid.New()
	userID2 := uuid.New()

	member1 := &domain.AccountMember{
		ID:        uuid.New(),
		AccountID: accountID,
		UserID:    userID1,
		Role:      domain.AccountRoleAdmin,
	}
	member2 := &domain.AccountMember{
		ID:        uuid.New(),
		AccountID: accountID,
		UserID:    userID2,
		Role:      domain.AccountRoleMember,
	}

	ar := mocks.NewMockAccountRepository()
	ar.Accounts[accountID] = &domain.Account{ID: accountID}
	ar.Members[accountID] = map[uuid.UUID]*domain.AccountMember{
		userID1: member1,
		userID2: member2,
	}

	ur := mocks.NewMockUserRepository()
	service := svc.NewAccountService(ar, ur)
	ctx := context.Background()

	members, err := service.GetAccountMembers(ctx, accountID)
	if err != nil {
		t.Errorf("GetAccountMembers() error = %v", err)
		return
	}
	if len(members) != 2 {
		t.Errorf("GetAccountMembers() = %v members, want 2", len(members))
	}
}

func TestAccountService_GetAccountMember(t *testing.T) {
	accountID := uuid.New()
	userID := uuid.New()

	member := &domain.AccountMember{
		ID:        uuid.New(),
		AccountID: accountID,
		UserID:    userID,
		Role:      domain.AccountRoleMember,
	}

	ar := mocks.NewMockAccountRepository()
	ar.Accounts[accountID] = &domain.Account{ID: accountID}
	ar.Members[accountID] = map[uuid.UUID]*domain.AccountMember{
		userID: member,
	}

	ur := mocks.NewMockUserRepository()
	service := svc.NewAccountService(ar, ur)
	ctx := context.Background()

	got, err := service.GetAccountMember(ctx, accountID, userID)
	if err != nil {
		t.Errorf("GetAccountMember() error = %v", err)
		return
	}
	if got.UserID != userID {
		t.Errorf("GetAccountMember() UserID = %v, want %v", got.UserID, userID)
	}
}

func TestAccountService_SearchMembersByEmail(t *testing.T) {
	accountID := uuid.New()
	userID := uuid.New()
	user := &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Name:  "Test User",
	}

	member := &domain.AccountMember{
		ID:        uuid.New(),
		AccountID: accountID,
		UserID:    userID,
		Role:      domain.AccountRoleMember,
	}

	ar := mocks.NewMockAccountRepository()
	ar.Accounts[accountID] = &domain.Account{ID: accountID}
	ar.Members[accountID] = map[uuid.UUID]*domain.AccountMember{
		userID: member,
	}

	ur := mocks.NewMockUserRepository()
	ur.Users[userID] = user
	ur.UsersByEmail["test@example.com"] = user

	service := svc.NewAccountService(ar, ur)
	ctx := context.Background()

	members, err := service.SearchMembersByEmail(ctx, accountID, "test")
	if err != nil {
		t.Errorf("SearchMembersByEmail() error = %v", err)
		return
	}
	if len(members) != 1 {
		t.Errorf("SearchMembersByEmail() = %v members, want 1", len(members))
	}
	if members[0].UserID != userID {
		t.Errorf("SearchMembersByEmail() UserID = %v, want %v", members[0].UserID, userID)
	}
}
