package integration

import (
	"testing"

	"github.com/google/uuid"
)

// TestRulesEndpoints tests all rule-related endpoints
func TestRulesEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	// Create a project first
	projectReq := map[string]interface{}{
		"name": "Test Project for Rules",
	}
	projectRecorder, err := ta.MakeRequest("POST", "/api/v1/projects", projectReq, true)
	if err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}
	projectResponse := AssertResponseJSON(t, projectRecorder)
	projectData := projectResponse["data"].(map[string]interface{})
	projectID := projectData["id"].(string)

	t.Run("GET /api/v1/rules - List rules", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/rules", nil, true)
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

	t.Run("POST /api/v1/rules - Create rule", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"projectId": projectID,
			"name":      "Test Rule",
			"path":      "/test/rule",
			"content":   "rule content here",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/rules", reqBody, true)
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

		if name, ok := data["name"].(string); !ok || name != "Test Rule" {
			t.Errorf("Expected name 'Test Rule', got %v", data["name"])
		}

		// Cleanup
		if id, ok := data["id"].(string); ok {
			ruleUUID, _ := uuid.Parse(id)
			ta.CleanupTestData(t, "rule", ruleUUID)
		}
	})

	t.Run("GET /api/v1/rules/{id} - Get rule", func(t *testing.T) {
		// First create a rule
		createReq := map[string]interface{}{
			"projectId": projectID,
			"name":      "Rule to Get",
			"path":      "/test/get",
			"content":   "content",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/rules", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create rule: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		ruleID := createData["id"].(string)

		// Get the rule
		getRecorder, err := ta.MakeRequest("GET", "/api/v1/rules/"+ruleID, nil, true)
		if err != nil {
			t.Fatalf("Failed to get rule: %v", err)
		}

		AssertResponseStatus(t, getRecorder, 200)
		AssertResponseSuccess(t, getRecorder)

		// Cleanup
		ruleUUID, _ := uuid.Parse(ruleID)
		ta.CleanupTestData(t, "rule", ruleUUID)
	})

	// Cleanup project
	projectUUID, _ := uuid.Parse(projectID)
	ta.CleanupTestData(t, "project", projectUUID)
}
