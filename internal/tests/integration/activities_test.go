package integration

import (
	"testing"
)

// TestActivitiesEndpoints tests all activity-related endpoints
func TestActivitiesEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("GET /api/v1/activities - List activities", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/activities", nil, true)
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

	t.Run("GET /api/v1/activities/stats - Get activity stats", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/activities/stats", nil, true)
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

	t.Run("GET /api/v1/activities/history - Get activity history", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/activities/history", nil, true)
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
