package service

import (
	"context"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/domain"
	svc "github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/tests/mocks"
)

func TestAuthService_ValidateToken(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:            "test-secret-key-for-testing-purposes-only",
		JWTRefreshSecret:     "test-refresh-secret-key-for-testing-purposes-only",
		JWTExpiration:        60,
		JWTRefreshExpiration: 7,
		GoogleClientID:       "",
		GoogleClientSecret:   "",
		GoogleRedirectURL:    "",
	}

	ur := mocks.NewMockUserRepository()
	ar := mocks.NewMockAccountRepository()
	inviteSvc := svc.NewInviteService(mocks.NewMockInviteRepository(), ar, mocks.NewMockGroupRepository(), ur, svc.NewAccountService(ar, ur), svc.NewGroupService(mocks.NewMockGroupRepository(), ar, ur))
	service := svc.NewAuthService(ur, ar, inviteSvc, cfg)

	userID := uuid.New()
	user := &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Plan:  domain.PlanFreemium,
	}
	ur.Users[userID] = user

	// Generate a valid token using RefreshToken flow
	refreshToken, err := generateTestRefreshToken(cfg, userID)
	if err != nil {
		t.Fatalf("Failed to generate refresh token: %v", err)
	}
	accessToken, _, err := service.RefreshToken(context.Background(), refreshToken)
	if err != nil {
		t.Fatalf("Failed to refresh token: %v", err)
	}
	token := accessToken

	// Test valid token
	validatedUserID, err := service.ValidateToken(token)
	if err != nil {
		t.Errorf("ValidateToken() error = %v", err)
		return
	}
	if validatedUserID != userID {
		t.Errorf("ValidateToken() userID = %v, want %v", validatedUserID, userID)
	}

	// Test invalid token
	_, err = service.ValidateToken("invalid-token")
	if err == nil {
		t.Errorf("ValidateToken() expected error for invalid token")
		return
	}
}

func TestAuthService_RefreshToken(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:            "test-secret-key-for-testing-purposes-only",
		JWTRefreshSecret:     "test-refresh-secret-key-for-testing-purposes-only",
		JWTExpiration:        60,
		JWTRefreshExpiration: 7,
		GoogleClientID:       "",
		GoogleClientSecret:   "",
		GoogleRedirectURL:    "",
	}

	ur := mocks.NewMockUserRepository()
	ar := mocks.NewMockAccountRepository()
	inviteSvc := svc.NewInviteService(mocks.NewMockInviteRepository(), ar, mocks.NewMockGroupRepository(), ur, svc.NewAccountService(ar, ur), svc.NewGroupService(mocks.NewMockGroupRepository(), ar, ur))
	service := svc.NewAuthService(ur, ar, inviteSvc, cfg)

	userID := uuid.New()
	user := &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Plan:  domain.PlanFreemium,
	}
	ur.Users[userID] = user

	// Generate refresh token using helper
	refreshToken, err := generateTestRefreshToken(cfg, userID)
	if err != nil {
		t.Fatalf("Failed to generate refresh token: %v", err)
	}

	// Test refresh token
	accessToken, newRefreshToken, err := service.RefreshToken(context.Background(), refreshToken)
	if err != nil {
		t.Errorf("RefreshToken() error = %v", err)
		return
	}
	if accessToken == "" {
		t.Errorf("RefreshToken() accessToken is empty")
	}
	if newRefreshToken == "" {
		t.Errorf("RefreshToken() newRefreshToken is empty")
	}

	// Test invalid refresh token
	_, _, err = service.RefreshToken(context.Background(), "invalid-refresh-token")
	if err == nil {
		t.Errorf("RefreshToken() expected error for invalid refresh token")
		return
	}
}

func TestAuthService_GetUserByID(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:            "test-secret",
		JWTRefreshSecret:     "test-refresh-secret",
		JWTExpiration:        60,
		JWTRefreshExpiration: 7,
	}

	ur := mocks.NewMockUserRepository()
	ar := mocks.NewMockAccountRepository()
	inviteSvc := svc.NewInviteService(mocks.NewMockInviteRepository(), ar, mocks.NewMockGroupRepository(), ur, svc.NewAccountService(ar, ur), svc.NewGroupService(mocks.NewMockGroupRepository(), ar, ur))
	service := svc.NewAuthService(ur, ar, inviteSvc, cfg)

	userID := uuid.New()
	user := &domain.User{
		ID:    userID,
		Email: "test@example.com",
	}
	ur.Users[userID] = user

	got, err := service.GetUserByID(context.Background(), userID)
	if err != nil {
		t.Errorf("GetUserByID() error = %v", err)
		return
	}
	if got.ID != userID {
		t.Errorf("GetUserByID() userID = %v, want %v", got.ID, userID)
	}
}

func TestAuthService_validateRefreshToken(t *testing.T) {
	cfg := &config.Config{
		JWTRefreshSecret:     "test-refresh-secret-key-for-testing-purposes-only",
		JWTSecret:            "test-secret-key-for-testing-purposes-only",
		JWTExpiration:        60,
		JWTRefreshExpiration: 7,
	}

	ur := mocks.NewMockUserRepository()
	ar := mocks.NewMockAccountRepository()
	inviteSvc := svc.NewInviteService(mocks.NewMockInviteRepository(), ar, mocks.NewMockGroupRepository(), ur, svc.NewAccountService(ar, ur), svc.NewGroupService(mocks.NewMockGroupRepository(), ar, ur))
	service := svc.NewAuthService(ur, ar, inviteSvc, cfg)

	userID := uuid.New()
	ur.Users[userID] = &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Plan:  domain.PlanFreemium,
	}

	refreshToken, err := generateTestRefreshToken(cfg, userID)
	if err != nil {
		t.Fatalf("Failed to generate refresh token: %v", err)
	}

	// Test refresh token validation through RefreshToken method
	_, _, err = service.RefreshToken(context.Background(), refreshToken)
	if err != nil {
		t.Errorf("RefreshToken() error = %v", err)
		return
	}

	// Test empty token
	_, _, err = service.RefreshToken(context.Background(), "")
	if err == nil {
		t.Errorf("RefreshToken() expected error for empty token")
	}
}

func TestAuthService_generateAccessToken(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:     "test-secret-key-for-testing-purposes-only",
		JWTExpiration: 60,
	}

	ur := mocks.NewMockUserRepository()
	ar := mocks.NewMockAccountRepository()
	accountID := uuid.New()
	ar.Accounts[accountID] = &domain.Account{ID: accountID}
	ar.Members[accountID] = map[uuid.UUID]*domain.AccountMember{
		uuid.New(): {AccountID: accountID},
	}

	inviteSvc := svc.NewInviteService(mocks.NewMockInviteRepository(), ar, mocks.NewMockGroupRepository(), ur, svc.NewAccountService(ar, ur), svc.NewGroupService(mocks.NewMockGroupRepository(), ar, ur))
	service := svc.NewAuthService(ur, ar, inviteSvc, cfg)

	userID := uuid.New()
	ur.Users[userID] = &domain.User{
		ID:    userID,
		Email: "test@example.com",
		Plan:  domain.PlanFreemium,
	}

	// Generate token through RefreshToken flow
	refreshToken, err := generateTestRefreshToken(cfg, userID)
	if err != nil {
		t.Fatalf("Failed to generate refresh token: %v", err)
	}

	token, _, err := service.RefreshToken(context.Background(), refreshToken)
	if err != nil {
		t.Errorf("RefreshToken() error = %v", err)
		return
	}
	if token == "" {
		t.Errorf("RefreshToken() token is empty")
		return
	}

	// Verify token can be parsed
	parsedToken, err := jwt.ParseWithClaims(token, &domain.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil {
		t.Errorf("Failed to parse generated token: %v", err)
		return
	}
	if !parsedToken.Valid {
		t.Errorf("Generated token is not valid")
	}
}

// Helper function to generate refresh token for testing
func generateTestRefreshToken(cfg *config.Config, userID uuid.UUID) (string, error) {
	// Create a simple refresh token manually for testing
	claims := &domain.JWTClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: userID.String(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTRefreshSecret))
}
