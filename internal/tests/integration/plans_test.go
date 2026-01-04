package integration

import (
	"testing"
)

// TestPlansEndpoints tests all plan-related endpoints
func TestPlansEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("GET /api/v1/plans - List plans (public)", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/plans", nil, false)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 200)
		AssertResponseSuccess(t, recorder)

		response := AssertResponseJSON(t, recorder)
		data, ok := response["data"].([]interface{})
		if !ok {
			t.Fatalf("Expected data array in response")
		}

		if len(data) == 0 {
			t.Errorf("Expected at least one plan in response")
		}
	})

	t.Run("GET /api/v1/plans/{id} - Get plan (public)", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/plans/freemium", nil, false)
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

		if id, ok := data["id"].(string); !ok || id != "freemium" {
			t.Errorf("Expected id 'freemium', got %v", data["id"])
		}
	})

	t.Run("GET /api/v1/plans/{id} - Plan not found", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/plans/invalid", nil, false)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 404)
	})
}
