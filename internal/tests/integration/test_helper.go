package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/app"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/storage"
)

// TestApp holds the test application and dependencies
type TestApp struct {
	App         *app.App
	Router      http.Handler
	DB          *database.PostgresDB
	Redis       *database.RedisClient
	Storage     storage.Storage
	Config      *config.Config
	Repos       *app.Repositories
	Services    *app.Services
	Handlers    *app.Handlers
	TestUser    *domain.User
	TestAccount *domain.Account
	JWTSecret   string
}

var testApp *TestApp

// SetupTestApp initializes the test application
func SetupTestApp(t *testing.T) *TestApp {
	if testApp != nil {
		return testApp
	}

	// Load test configuration
	cfg := &config.Config{
		Port:                 3001,
		Environment:          "test",
		APIURL:               "http://localhost:3001",
		DatabaseURL:          getTestDatabaseURL(),
		RedisURL:             getTestRedisURL(),
		JWTSecret:            "test-jwt-secret-key-for-integration-tests-only",
		JWTRefreshSecret:     "test-jwt-refresh-secret-key-for-integration-tests-only",
		JWTExpiration:        60,
		JWTRefreshExpiration: 7,
		EncryptionKey:        "test-encryption-key-32-bytes-long!!",
		LogLevel:             "error", // Reduce noise in tests
		Version:              "test",
		StorageType:          "local",
		LocalStoragePath:     "./test-storage",
		EnableFileStorage:    false,
	}

	// Initialize database
	db, err := database.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Initialize Redis (skip if not available)
	redis, err := database.NewRedisClient(cfg.RedisURL)
	if err != nil {
		t.Logf("Warning: Redis not available for tests: %v", err)
		redis = nil
	}

	// Initialize storage
	storageInstance, err := storage.NewStorage(cfg)
	if err != nil {
		t.Fatalf("Failed to initialize storage: %v", err)
	}

	// Create application
	application, err := app.NewApp(cfg)
	if err != nil {
		t.Fatalf("Failed to create test application: %v", err)
	}

	// Get dependencies from app
	repos := application.GetRepositories()
	services := application.GetServices()
	handlers := application.GetHandlers()
	router := application.GetRouter()

	// Create test user and account
	testUser, testAccount := createTestUserAndAccount(t, repos, services)

	testApp = &TestApp{
		App:         application,
		Router:      router,
		DB:          db,
		Redis:       redis,
		Storage:     storageInstance,
		Config:      cfg,
		Repos:       repos,
		Services:    services,
		Handlers:    handlers,
		TestUser:    testUser,
		TestAccount: testAccount,
		JWTSecret:   cfg.JWTSecret,
	}

	return testApp
}

// TeardownTestApp cleans up test resources
func TeardownTestApp(t *testing.T) {
	if testApp == nil {
		return
	}

	// Clean up test data
	ctx := context.Background()
	if testApp.TestAccount != nil {
		_ = testApp.Repos.Account.Delete(ctx, testApp.TestAccount.ID)
	}
	if testApp.TestUser != nil {
		_ = testApp.Repos.User.Delete(ctx, testApp.TestUser.ID)
	}

	// Close connections
	if testApp.DB != nil {
		_ = testApp.DB.Close()
	}
	if testApp.Redis != nil {
		_ = testApp.Redis.Close()
	}
	if testApp.App != nil {
		_ = testApp.App.Close()
	}

	testApp = nil
}

// getTestDatabaseURL returns the test database URL
func getTestDatabaseURL() string {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://postgres:postgres@localhost:5432/syncrules_test?sslmode=disable"
}

// getTestRedisURL returns the test Redis URL
func getTestRedisURL() string {
	if url := os.Getenv("TEST_REDIS_URL"); url != "" {
		return url
	}
	return "redis://localhost:6379/1" // Use DB 1 for tests
}

// createTestUserAndAccount creates a test user and account
func createTestUserAndAccount(t *testing.T, repos *app.Repositories, services *app.Services) (*domain.User, *domain.Account) {
	ctx := context.Background()

	// Create test user
	userID := uuid.New()
	user := &domain.User{
		ID:        userID,
		Email:     "test@example.com",
		Name:      "Test User",
		Picture:   "https://example.com/avatar.jpg",
		Plan:      domain.PlanFreemium,
		GoogleID:  "test-google-id",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := repos.User.Create(ctx, user); err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Create test account
	accountID := uuid.New()
	account := &domain.Account{
		ID:        accountID,
		Name:      "Test Account",
		Slug:      "test-account",
		CreatedBy: userID,
		Plan:      domain.PlanFreemium,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := repos.Account.Create(ctx, account); err != nil {
		t.Fatalf("Failed to create test account: %v", err)
	}

	// Add user as owner to account
	member := &domain.AccountMember{
		ID:        uuid.New(),
		AccountID: accountID,
		UserID:    userID,
		Role:      domain.AccountRoleOwner,
		CreatedAt: time.Now(),
	}

	if err := repos.Account.AddMember(ctx, member); err != nil {
		t.Fatalf("Failed to add user to account: %v", err)
	}

	return user, account
}

// GenerateTestToken generates a JWT token for testing
func (ta *TestApp) GenerateTestToken(userID uuid.UUID, accountID uuid.UUID) (string, error) {
	expirationTime := time.Now().Add(60 * time.Minute)

	claims := &domain.JWTClaims{
		UserID:    userID,
		AccountID: accountID.String(),
		Email:     "test@example.com",
		Plan:      domain.PlanFreemium,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(ta.JWTSecret))
}

// MakeRequest makes an HTTP request to the test server
func (ta *TestApp) MakeRequest(method, path string, body interface{}, authenticated bool) (*httptest.ResponseRecorder, error) {
	var bodyBytes []byte
	var err error

	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	if authenticated {
		token, err := ta.GenerateTestToken(ta.TestUser.ID, ta.TestAccount.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to generate test token: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Account-Id", ta.TestAccount.ID.String())
	}

	recorder := httptest.NewRecorder()

	// Use the router from test app
	ta.Router.ServeHTTP(recorder, req)

	return recorder, nil
}

// AssertResponseStatus asserts the response status code
func AssertResponseStatus(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int) {
	if recorder.Code != expectedStatus {
		t.Errorf("Expected status %d, got %d. Body: %s", expectedStatus, recorder.Code, recorder.Body.String())
	}
}

// AssertResponseJSON asserts the response is valid JSON
func AssertResponseJSON(t *testing.T, recorder *httptest.ResponseRecorder) map[string]interface{} {
	var response map[string]interface{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v. Body: %s", err, recorder.Body.String())
	}
	return response
}

// AssertResponseSuccess asserts the response indicates success
func AssertResponseSuccess(t *testing.T, recorder *httptest.ResponseRecorder) {
	response := AssertResponseJSON(t, recorder)
	if success, ok := response["success"].(bool); !ok || !success {
		t.Errorf("Expected success=true, got %v. Response: %+v", response["success"], response)
	}
}

// AssertResponseError asserts the response indicates an error
func AssertResponseError(t *testing.T, recorder *httptest.ResponseRecorder, expectedCode string) {
	response := AssertResponseJSON(t, recorder)
	if success, ok := response["success"].(bool); ok && success {
		t.Errorf("Expected success=false, got true. Response: %+v", response)
	}

	if errorObj, ok := response["error"].(map[string]interface{}); ok {
		if code, ok := errorObj["code"].(string); ok && code != expectedCode {
			t.Errorf("Expected error code %s, got %s", expectedCode, code)
		}
	}
}

// CleanupTestData cleans up test data for a specific test
func (ta *TestApp) CleanupTestData(t *testing.T, entityType string, entityID uuid.UUID) {
	ctx := context.Background()
	switch entityType {
	case "project":
		_ = ta.Repos.Project.Delete(ctx, entityID)
	case "folder":
		_ = ta.Repos.Folder.Delete(ctx, entityID)
	case "rule":
		_ = ta.Repos.Rule.Delete(ctx, entityID)
	case "group":
		_ = ta.Repos.Group.Delete(ctx, entityID)
	case "mcp_key":
		_ = ta.Repos.MCPKey.Delete(ctx, entityID)
	}
}
