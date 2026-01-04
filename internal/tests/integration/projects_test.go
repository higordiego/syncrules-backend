package integration

import (
	"testing"

	"github.com/google/uuid"
)

// TestProjectsEndpoints tests all project-related endpoints
func TestProjectsEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("POST /api/v1/projects - Create project", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name":        "Test Project",
			"description": "Test project description",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/projects", reqBody, true)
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

		// Verify project fields
		if name, ok := data["name"].(string); !ok || name != "Test Project" {
			t.Errorf("Expected name 'Test Project', got %v", data["name"])
		}
	})

	t.Run("POST /api/v1/projects - Validation error (empty name)", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name": "",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/projects", reqBody, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 400)
		AssertResponseError(t, recorder, "VALIDATION_ERROR")
	})

	t.Run("POST /api/v1/projects - Unauthorized", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name": "Test Project",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/projects", reqBody, false)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 401)
	})

	t.Run("GET /api/v1/projects - List all projects", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/projects", nil, true)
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

	t.Run("GET /api/v1/projects/{id} - Get project", func(t *testing.T) {
		// First create a project
		createReq := map[string]interface{}{
			"name":        "Project to Get",
			"description": "Description",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/projects", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create project: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		projectID := createData["id"].(string)

		// Get the project
		getRecorder, err := ta.MakeRequest("GET", "/api/v1/projects/"+projectID, nil, true)
		if err != nil {
			t.Fatalf("Failed to get project: %v", err)
		}

		AssertResponseStatus(t, getRecorder, 200)
		AssertResponseSuccess(t, getRecorder)

		getResponse := AssertResponseJSON(t, getRecorder)
		getData := getResponse["data"].(map[string]interface{})
		if id, ok := getData["id"].(string); !ok || id != projectID {
			t.Errorf("Expected id %s, got %v", projectID, getData["id"])
		}

		// Cleanup
		projectUUID, _ := uuid.Parse(projectID)
		ta.CleanupTestData(t, "project", projectUUID)
	})

	t.Run("PUT /api/v1/projects/{id} - Update project", func(t *testing.T) {
		// First create a project
		createReq := map[string]interface{}{
			"name":        "Original Project",
			"description": "Original description",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/projects", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create project: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		projectID := createData["id"].(string)

		// Update the project
		updateReq := map[string]interface{}{
			"name":        "Updated Project",
			"description": "Updated description",
		}

		updateRecorder, err := ta.MakeRequest("PUT", "/api/v1/projects/"+projectID, updateReq, true)
		if err != nil {
			t.Fatalf("Failed to update project: %v", err)
		}

		AssertResponseStatus(t, updateRecorder, 200)
		AssertResponseSuccess(t, updateRecorder)

		updateResponse := AssertResponseJSON(t, updateRecorder)
		updateData := updateResponse["data"].(map[string]interface{})
		if name, ok := updateData["name"].(string); !ok || name != "Updated Project" {
			t.Errorf("Expected name 'Updated Project', got %v", updateData["name"])
		}

		// Cleanup
		projectUUID, _ := uuid.Parse(projectID)
		ta.CleanupTestData(t, "project", projectUUID)
	})

	t.Run("PUT /api/v1/projects/{id} - Project not found", func(t *testing.T) {
		nonExistentID := uuid.New().String()
		updateReq := map[string]interface{}{
			"name": "Updated Project",
		}

		recorder, err := ta.MakeRequest("PUT", "/api/v1/projects/"+nonExistentID, updateReq, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 404)
		AssertResponseError(t, recorder, "NOT_FOUND")
	})

	t.Run("DELETE /api/v1/projects/{id} - Delete project", func(t *testing.T) {
		// First create a project
		createReq := map[string]interface{}{
			"name": "Project to Delete",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/projects", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create project: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		projectID := createData["id"].(string)

		// Delete the project
		deleteRecorder, err := ta.MakeRequest("DELETE", "/api/v1/projects/"+projectID, nil, true)
		if err != nil {
			t.Fatalf("Failed to delete project: %v", err)
		}

		AssertResponseStatus(t, deleteRecorder, 200)
		AssertResponseSuccess(t, deleteRecorder)

		// Verify project is deleted
		getRecorder, err := ta.MakeRequest("GET", "/api/v1/projects/"+projectID, nil, true)
		if err != nil {
			t.Fatalf("Failed to get project: %v", err)
		}

		AssertResponseStatus(t, getRecorder, 404)
	})
}
