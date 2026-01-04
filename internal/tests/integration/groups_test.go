package integration

import (
	"testing"

	"github.com/google/uuid"
)

// TestGroupsEndpoints tests all group-related endpoints
func TestGroupsEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("POST /api/v1/groups - Create group", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name":        "Test Group",
			"description": "Test group description",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/groups", reqBody, true)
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

		// Verify group fields
		if name, ok := data["name"].(string); !ok || name != "Test Group" {
			t.Errorf("Expected name 'Test Group', got %v", data["name"])
		}
	})

	t.Run("POST /api/v1/groups - Validation error (empty name)", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name": "",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/groups", reqBody, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 400)
		AssertResponseError(t, recorder, "VALIDATION_ERROR")
	})

	t.Run("POST /api/v1/groups - Unauthorized", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name": "Test Group",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/groups", reqBody, false)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 401)
	})

	t.Run("GET /api/v1/groups - List all groups", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/groups", nil, true)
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

	t.Run("PUT /api/v1/groups/{id} - Update group", func(t *testing.T) {
		// First create a group
		createReq := map[string]interface{}{
			"name":        "Original Group",
			"description": "Original description",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/groups", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create group: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		groupID := createData["id"].(string)

		// Update the group
		updateReq := map[string]interface{}{
			"name":        "Updated Group",
			"description": "Updated description",
		}

		updateRecorder, err := ta.MakeRequest("PUT", "/api/v1/groups/"+groupID, updateReq, true)
		if err != nil {
			t.Fatalf("Failed to update group: %v", err)
		}

		AssertResponseStatus(t, updateRecorder, 200)
		AssertResponseSuccess(t, updateRecorder)

		updateResponse := AssertResponseJSON(t, updateRecorder)
		updateData := updateResponse["data"].(map[string]interface{})
		if name, ok := updateData["name"].(string); !ok || name != "Updated Group" {
			t.Errorf("Expected name 'Updated Group', got %v", updateData["name"])
		}

		// Cleanup
		groupUUID, _ := uuid.Parse(groupID)
		ta.CleanupTestData(t, "group", groupUUID)
	})

	t.Run("PUT /api/v1/groups/{id} - Group not found", func(t *testing.T) {
		nonExistentID := uuid.New().String()
		updateReq := map[string]interface{}{
			"name": "Updated Group",
		}

		recorder, err := ta.MakeRequest("PUT", "/api/v1/groups/"+nonExistentID, updateReq, true)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}

		AssertResponseStatus(t, recorder, 404)
		AssertResponseError(t, recorder, "NOT_FOUND")
	})

	t.Run("DELETE /api/v1/groups/{id} - Delete group", func(t *testing.T) {
		// First create a group
		createReq := map[string]interface{}{
			"name": "Group to Delete",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/groups", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create group: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		groupID := createData["id"].(string)

		// Delete the group
		deleteRecorder, err := ta.MakeRequest("DELETE", "/api/v1/groups/"+groupID, nil, true)
		if err != nil {
			t.Fatalf("Failed to delete group: %v", err)
		}

		AssertResponseStatus(t, deleteRecorder, 200)
		AssertResponseSuccess(t, deleteRecorder)

		// Verify group is deleted
		getRecorder, err := ta.MakeRequest("GET", "/api/v1/groups/"+groupID, nil, true)
		if err != nil {
			t.Fatalf("Failed to get group: %v", err)
		}

		AssertResponseStatus(t, getRecorder, 404)
	})

	t.Run("GET /api/v1/groups/{id} - Get group", func(t *testing.T) {
		// First create a group
		createReq := map[string]interface{}{
			"name":        "Group to Get",
			"description": "Description",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/groups", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create group: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		groupID := createData["id"].(string)

		// Get the group
		getRecorder, err := ta.MakeRequest("GET", "/api/v1/groups/"+groupID, nil, true)
		if err != nil {
			t.Fatalf("Failed to get group: %v", err)
		}

		AssertResponseStatus(t, getRecorder, 200)
		AssertResponseSuccess(t, getRecorder)

		getResponse := AssertResponseJSON(t, getRecorder)
		getData := getResponse["data"].(map[string]interface{})
		if id, ok := getData["id"].(string); !ok || id != groupID {
			t.Errorf("Expected id %s, got %v", groupID, getData["id"])
		}

		// Cleanup
		groupUUID, _ := uuid.Parse(groupID)
		ta.CleanupTestData(t, "group", groupUUID)
	})
}
