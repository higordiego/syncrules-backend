package integration

import (
	"testing"

	"github.com/google/uuid"
)

// TestAccountsEndpoints tests all account-related endpoints
func TestAccountsEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("POST /api/v1/accounts - Create account", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name": "New Test Account",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/accounts", reqBody, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 201)
		AssertResponseSuccess(t, recorder)

		response := AssertResponseJSON(t, recorder)
		data, ok := response["data"].(map[string]interface{})
		if !ok {
			t.Fatalf("Expected data object in response")
		}

		if name, ok := data["name"].(string); !ok || name != "New Test Account" {
			t.Errorf("Expected name 'New Test Account', got %v", data["name"])
		}
	})

	t.Run("GET /api/v1/accounts - List accounts", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/accounts", nil, true)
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

	t.Run("GET /api/v1/accounts/{id} - Get account", func(t *testing.T) {
		accountID := ta.TestAccount.ID.String()
		recorder, err := ta.MakeRequest("GET", "/api/v1/accounts/"+accountID, nil, true)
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

		if id, ok := data["id"].(string); !ok || id != accountID {
			t.Errorf("Expected id %s, got %v", accountID, data["id"])
		}
	})

	t.Run("GET /api/v1/accounts/{id} - Account not found", func(t *testing.T) {
		nonExistentID := uuid.New().String()
		recorder, err := ta.MakeRequest("GET", "/api/v1/accounts/"+nonExistentID, nil, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 404)
		AssertResponseError(t, recorder, "ACCOUNT_NOT_FOUND")
	})

	t.Run("GET /api/v1/members - Get account members from context", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/members", nil, true)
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
