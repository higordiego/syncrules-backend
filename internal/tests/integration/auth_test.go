package integration

import (
	"testing"
)

// TestAuthEndpoints tests all authentication-related endpoints
func TestAuthEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("GET /api/v1/auth/me - Get current user", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/auth/me", nil, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 200)
		AssertResponseSuccess(t, recorder)

		response := AssertResponseJSON(t, recorder)
		data, ok := response["data"].(map[string]interface{})
		if !ok {
			t.Fatalf("Expected data object in response")
		}

		// Verify user fields
		if email, ok := data["email"].(string); !ok || email != "test@example.com" {
			t.Errorf("Expected email 'test@example.com', got %v", data["email"])
		}
	})

	t.Run("GET /api/v1/auth/me - Unauthorized", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/auth/me", nil, false)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 401)
	})

	t.Run("POST /api/v1/auth/logout - Logout", func(t *testing.T) {
		recorder, err := ta.MakeRequest("POST", "/api/v1/auth/logout", nil, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 200)
		AssertResponseSuccess(t, recorder)
	})

	// Note: GoogleOAuth and RefreshToken tests require actual OAuth setup
	// and are typically tested in E2E tests with real Google credentials
	t.Run("POST /api/v1/auth/google - Missing code", func(t *testing.T) {
		reqBody := map[string]interface{}{}

		recorder, err := ta.MakeRequest("POST", "/api/v1/auth/google", reqBody, false)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 400)
		AssertResponseError(t, recorder, "INVALID_REQUEST")
	})

	t.Run("POST /api/v1/auth/refresh - Missing token", func(t *testing.T) {
		recorder, err := ta.MakeRequest("POST", "/api/v1/auth/refresh", nil, false)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 401)
		AssertResponseError(t, recorder, "AUTH_REQUIRED")
	})
}
