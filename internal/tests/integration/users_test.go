package integration

import (
	"testing"
)

// TestUsersEndpoints tests all user-related endpoints
func TestUsersEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("GET /api/v1/users/{id} - Get user", func(t *testing.T) {
		userID := ta.TestUser.ID.String()
		recorder, err := ta.MakeRequest("GET", "/api/v1/users/"+userID, nil, true)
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

		if id, ok := data["id"].(string); !ok || id != userID {
			t.Errorf("Expected id %s, got %v", userID, data["id"])
		}
	})

	t.Run("GET /api/v1/users/{id} - Forbidden (different user)", func(t *testing.T) {
		// Try to access a different user's profile
		differentUserID := "00000000-0000-0000-0000-000000000001"
		recorder, err := ta.MakeRequest("GET", "/api/v1/users/"+differentUserID, nil, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 403)
	})

	t.Run("PUT /api/v1/users/{id} - Update user", func(t *testing.T) {
		userID := ta.TestUser.ID.String()
		reqBody := map[string]interface{}{
			"name": "Updated Test User",
		}

		recorder, err := ta.MakeRequest("PUT", "/api/v1/users/"+userID, reqBody, true)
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

		if name, ok := data["name"].(string); !ok || name != "Updated Test User" {
			t.Errorf("Expected name 'Updated Test User', got %v", data["name"])
		}
	})

	t.Run("GET /api/v1/users/search - Search users", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/users/search?email=test@example.com", nil, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 200)
		AssertResponseSuccess(t, recorder)

		response := AssertResponseJSON(t, recorder)
		if _, ok := response["data"].([]interface{}); !ok {
			t.Errorf("Expected data array in response")
		}
	})
}
