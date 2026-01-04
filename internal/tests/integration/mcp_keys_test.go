package integration

import (
	"testing"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/domain"
)

// TestMCPKeysEndpoints tests all MCP key-related endpoints
func TestMCPKeysEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("POST /api/v1/mcp-keys - Create MCP key (all_projects scope)", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name":        "Test MCP Key",
			"description": "Test MCP key description",
			"scope":       "all_projects",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", reqBody, true)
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

		// Verify key fields
		if name, ok := data["name"].(string); !ok || name != "Test MCP Key" {
			t.Errorf("Expected name 'Test MCP Key', got %v", data["name"])
		}
		if scope, ok := data["scope"].(string); !ok || scope != string(domain.MCPKeyScopeAllProjects) {
			t.Errorf("Expected scope 'all_projects', got %v", data["scope"])
		}
		if key, ok := data["key"].(string); !ok || key == "" {
			t.Errorf("Expected key to be present and masked")
		}
	})

	t.Run("POST /api/v1/mcp-keys - Create MCP key (project scope)", func(t *testing.T) {
		// First create a project
		projectReq := map[string]interface{}{
			"name": "Test Project for MCP Key",
		}
		projectRecorder, err := ta.MakeRequest("POST", "/api/v1/projects", projectReq, true)
		if err != nil {
			t.Fatalf("Failed to create project: %v", err)
		}
		projectResponse := AssertResponseJSON(t, projectRecorder)
		projectData := projectResponse["data"].(map[string]interface{})
		projectID := projectData["id"].(string)

		// Create MCP key with project scope
		reqBody := map[string]interface{}{
			"name":       "Project MCP Key",
			"scope":      "project",
			"projectIds": []string{projectID},
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", reqBody, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 201)
		AssertResponseSuccess(t, recorder)

		// Cleanup
		projectUUID, _ := uuid.Parse(projectID)
		ta.CleanupTestData(t, "project", projectUUID)
	})

	t.Run("POST /api/v1/mcp-keys - Validation error (empty name)", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name":  "",
			"scope": "all_projects",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", reqBody, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 400)
		AssertResponseError(t, recorder, "VALIDATION_ERROR")
	})

	t.Run("POST /api/v1/mcp-keys - Validation error (invalid scope)", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name":  "Test Key",
			"scope": "invalid_scope",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", reqBody, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 400)
		AssertResponseError(t, recorder, "VALIDATION_ERROR")
	})

	t.Run("POST /api/v1/mcp-keys - Unauthorized", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name":  "Test Key",
			"scope": "all_projects",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", reqBody, false)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 401)
	})

	t.Run("GET /api/v1/mcp-keys - List all MCP keys", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/mcp-keys", nil, true)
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

	t.Run("GET /api/v1/mcp-keys/{id} - Get MCP key", func(t *testing.T) {
		// First create a key
		createReq := map[string]interface{}{
			"name":  "Key to Get",
			"scope": "all_projects",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create key: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		keyID := createData["id"].(string)

		// Get the key
		getRecorder, err := ta.MakeRequest("GET", "/api/v1/mcp-keys/"+keyID, nil, true)
		if err != nil {
			t.Fatalf("Failed to get key: %v", err)
		}

		AssertResponseStatus(t, getRecorder, 200)
		AssertResponseSuccess(t, getRecorder)

		getResponse := AssertResponseJSON(t, getRecorder)
		getData := getResponse["data"].(map[string]interface{})
		if id, ok := getData["id"].(string); !ok || id != keyID {
			t.Errorf("Expected id %s, got %v", keyID, getData["id"])
		}

		// Cleanup
		keyUUID, _ := uuid.Parse(keyID)
		ta.CleanupTestData(t, "mcp_key", keyUUID)
	})

	t.Run("GET /api/v1/mcp-keys/{id} - Key not found", func(t *testing.T) {
		nonExistentID := uuid.New().String()
		recorder, err := ta.MakeRequest("GET", "/api/v1/mcp-keys/"+nonExistentID, nil, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 404)
	})

	t.Run("PUT /api/v1/mcp-keys/{id} - Update MCP key", func(t *testing.T) {
		// First create a key
		createReq := map[string]interface{}{
			"name":  "Original Key",
			"scope": "all_projects",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create key: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		keyID := createData["id"].(string)

		// Update the key
		updateReq := map[string]interface{}{
			"name":        "Updated Key",
			"description": "Updated description",
		}

		updateRecorder, err := ta.MakeRequest("PUT", "/api/v1/mcp-keys/"+keyID, updateReq, true)
		if err != nil {
			t.Fatalf("Failed to update key: %v", err)
		}

		AssertResponseStatus(t, updateRecorder, 200)
		AssertResponseSuccess(t, updateRecorder)

		updateResponse := AssertResponseJSON(t, updateRecorder)
		updateData := updateResponse["data"].(map[string]interface{})
		if name, ok := updateData["name"].(string); !ok || name != "Updated Key" {
			t.Errorf("Expected name 'Updated Key', got %v", updateData["name"])
		}

		// Cleanup
		keyUUID, _ := uuid.Parse(keyID)
		ta.CleanupTestData(t, "mcp_key", keyUUID)
	})

	t.Run("PUT /api/v1/mcp-keys/{id} - Key not found", func(t *testing.T) {
		nonExistentID := uuid.New().String()
		updateReq := map[string]interface{}{
			"name": "Updated Key",
		}

		recorder, err := ta.MakeRequest("PUT", "/api/v1/mcp-keys/"+nonExistentID, updateReq, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 400)
	})

	t.Run("DELETE /api/v1/mcp-keys/{id} - Delete MCP key", func(t *testing.T) {
		// First create a key
		createReq := map[string]interface{}{
			"name":  "Key to Delete",
			"scope": "all_projects",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create key: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		keyID := createData["id"].(string)

		// Delete the key
		deleteRecorder, err := ta.MakeRequest("DELETE", "/api/v1/mcp-keys/"+keyID, nil, true)
		if err != nil {
			t.Fatalf("Failed to delete key: %v", err)
		}

		AssertResponseStatus(t, deleteRecorder, 200)
		AssertResponseSuccess(t, deleteRecorder)

		// Verify key is deleted
		getRecorder, err := ta.MakeRequest("GET", "/api/v1/mcp-keys/"+keyID, nil, true)
		if err != nil {
			t.Fatalf("Failed to get key: %v", err)
		}

		AssertResponseStatus(t, getRecorder, 404)
	})

	t.Run("POST /api/v1/mcp-keys/{id}/validate - Validate MCP key", func(t *testing.T) {
		// First create a key
		createReq := map[string]interface{}{
			"name":  "Key to Validate",
			"scope": "all_projects",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create key: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		keyID := createData["id"].(string)

		// Validate the key
		validateRecorder, err := ta.MakeRequest("POST", "/api/v1/mcp-keys/"+keyID+"/validate", nil, true)
		if err != nil {
			t.Fatalf("Failed to validate key: %v", err)
		}

		AssertResponseStatus(t, validateRecorder, 200)
		AssertResponseSuccess(t, validateRecorder)

		validateResponse := AssertResponseJSON(t, validateRecorder)
		data, ok := validateResponse["data"].(map[string]interface{})
		if !ok {
			t.Fatalf("Expected data object in response")
		}
		if valid, ok := data["valid"].(bool); !ok || !valid {
			t.Errorf("Expected valid=true, got %v", data["valid"])
		}

		// Cleanup
		keyUUID, _ := uuid.Parse(keyID)
		ta.CleanupTestData(t, "mcp_key", keyUUID)
	})
}
