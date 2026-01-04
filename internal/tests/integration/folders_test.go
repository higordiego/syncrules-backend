package integration

import (
	"testing"

	"github.com/google/uuid"
)

// TestFoldersEndpoints tests all folder-related endpoints
func TestFoldersEndpoints(t *testing.T) {
	ta := SetupTestApp(t)
	defer TeardownTestApp(t)

	t.Run("GET /api/v1/folders - List folders", func(t *testing.T) {
		recorder, err := ta.MakeRequest("GET", "/api/v1/folders", nil, true)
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

	t.Run("POST /api/v1/folders - Create folder", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"name": "Test Folder",
			"path": "/test/folder",
		}

		recorder, err := ta.MakeRequest("POST", "/api/v1/folders", reqBody, true)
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

		if name, ok := data["name"].(string); !ok || name != "Test Folder" {
			t.Errorf("Expected name 'Test Folder', got %v", data["name"])
		}

		// Cleanup
		if id, ok := data["id"].(string); ok {
			folderUUID, _ := uuid.Parse(id)
			ta.CleanupTestData(t, "folder", folderUUID)
		}
	})

	t.Run("GET /api/v1/folders/{id} - Get folder", func(t *testing.T) {
		// First create a folder
		createReq := map[string]interface{}{
			"name": "Folder to Get",
			"path": "/test/get",
		}

		createRecorder, err := ta.MakeRequest("POST", "/api/v1/folders", createReq, true)
		if err != nil {
			t.Fatalf("Failed to create folder: %v", err)
		}

		createResponse := AssertResponseJSON(t, createRecorder)
		createData := createResponse["data"].(map[string]interface{})
		folderID := createData["id"].(string)

		// Get the folder
		getRecorder, err := ta.MakeRequest("GET", "/api/v1/folders/"+folderID, nil, true)
		if err != nil {
			t.Fatalf("Failed to get folder: %v", err)
		}

		AssertResponseStatus(t, getRecorder, 200)
		AssertResponseSuccess(t, getRecorder)

		// Cleanup
		folderUUID, _ := uuid.Parse(folderID)
		ta.CleanupTestData(t, "folder", folderUUID)
	})
}
