package integration

import (
	"testing"
)

// TestUsageEndpoints tests all usage-related endpoints
func TestUsageEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("GET /api/v1/usage/stats - Get usage stats", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/usage/stats", nil, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 200)
		AssertResponseSuccess(t, recorder)

		response := AssertResponseJSON(t, recorder)
		if _, ok := response["data"].(map[string]interface{}); !ok {
			t.Errorf("Expected data object in response")
		}
	})

	t.Run("GET /api/v1/usage/limits - Get usage limits", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/usage/limits", nil, true)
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

		if _, ok := data["plan"].(string); !ok {
			t.Errorf("Expected plan in response")
		}
		if _, ok := data["limits"].(map[string]interface{}); !ok {
			t.Errorf("Expected limits in response")
		}
	})

	t.Run("GET /api/v1/usage/history - Get usage history", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/usage/history", nil, true)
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
