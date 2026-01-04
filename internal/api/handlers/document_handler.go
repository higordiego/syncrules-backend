package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/service"
)

// DocumentHandler handles document requests
type DocumentHandler struct {
	documentService *service.DocumentService
	authService     *service.AuthService
}

// NewDocumentHandler creates a new document handler
func NewDocumentHandler(documentService *service.DocumentService, authService *service.AuthService) *DocumentHandler {
	return &DocumentHandler{
		documentService: documentService,
		authService:     authService,
	}
}

// ListDocuments lists documents
// @Summary      List documents
// @Description  List documents with optional filters (parentId, type)
// @Tags         documents
// @Accept       json
// @Produce      json
// @Param        parentId query string false "Parent document ID"
// @Param        type query string false "Document type filter"
// @Success      200  {object}  map[string]interface{}  "Documents retrieved successfully"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /documents [get]
func (h *DocumentHandler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	parentIDStr := r.URL.Query().Get("parentId")
	var parentID *uuid.UUID
	if parentIDStr != "" {
		id, err := uuid.Parse(parentIDStr)
		if err == nil {
			parentID = &id
		}
	}

	docTypeStr := r.URL.Query().Get("type")
	var docType *domain.DocumentType
	if docTypeStr != "" {
		dt := domain.DocumentType(docTypeStr)
		docType = &dt
	}

	docs, err := h.documentService.ListDocuments(r.Context(), userID, parentID, docType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    docs,
	})
}

// GetDocument gets a document by ID
// @Summary      Get document by ID
// @Description  Retrieve a document by its ID
// @Tags         documents
// @Accept       json
// @Produce      json
// @Param        id path string true "Document ID"
// @Success      200  {object}  map[string]interface{}  "Document retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid document ID"
// @Failure      404  {object}  map[string]interface{}  "Document not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /documents/{id} [get]
func (h *DocumentHandler) GetDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	docID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	doc, err := h.documentService.GetDocument(r.Context(), userID, docID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    doc,
	})
}

// CreateDocument creates a new document
// @Summary      Create document
// @Description  Create a new document
// @Tags         documents
// @Accept       json
// @Produce      json
// @Param        request body domain.Document true "Document creation request"
// @Success      201  {object}  map[string]interface{}  "Document created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /documents [post]
func (h *DocumentHandler) CreateDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)

	var doc domain.Document
	if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.documentService.CreateDocument(r.Context(), userID, &doc); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    doc,
	})
}

// UpdateDocument updates a document
// @Summary      Update document
// @Description  Update an existing document
// @Tags         documents
// @Accept       json
// @Produce      json
// @Param        id path string true "Document ID"
// @Param        request body domain.Document true "Document update request"
// @Success      200  {object}  map[string]interface{}  "Document updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /documents/{id} [put]
func (h *DocumentHandler) UpdateDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	docID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	var updates domain.Document
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.documentService.UpdateDocument(r.Context(), userID, docID, &updates); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Document updated successfully",
	})
}

// DeleteDocument deletes a document
// @Summary      Delete document
// @Description  Delete a document by ID
// @Tags         documents
// @Accept       json
// @Produce      json
// @Param        id path string true "Document ID"
// @Success      200  {object}  map[string]interface{}  "Document deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid document ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /documents/{id} [delete]
func (h *DocumentHandler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	docID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	count, freedStorage, err := h.documentService.DeleteDocument(r.Context(), userID, docID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Document deleted successfully",
		"data": map[string]interface{}{
			"deletedCount": count,
			"freedStorage": freedStorage,
		},
	})
}

// GetDocumentPath gets the breadcrumb path for a document
// @Summary      Get document path
// @Description  Get the breadcrumb path for a document
// @Tags         documents
// @Accept       json
// @Produce      json
// @Param        id path string true "Document ID"
// @Success      200  {object}  map[string]interface{}  "Document path retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid document ID"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /documents/{id}/path [get]
func (h *DocumentHandler) GetDocumentPath(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	docID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	path, err := h.documentService.GetDocumentPath(r.Context(), userID, docID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    path,
	})
}

// MoveDocument moves a document
// @Summary      Move document
// @Description  Move a document to a different parent
// @Tags         documents
// @Accept       json
// @Produce      json
// @Param        id path string true "Document ID"
// @Param        request body object true "Move document request" SchemaExample({"parentId": "uuid"})
// @Success      200  {object}  map[string]interface{}  "Document moved successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /documents/{id}/move [post]
func (h *DocumentHandler) MoveDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	vars := mux.Vars(r)
	docID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	var req struct {
		ParentID *uuid.UUID `json:"parentId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.documentService.MoveDocument(r.Context(), userID, docID, req.ParentID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Document moved successfully",
	})
}

// SearchDocuments searches documents
// @Summary      Search documents
// @Description  Search for documents by query
// @Tags         documents
// @Accept       json
// @Produce      json
// @Param        q query string true "Search query"
// @Success      200  {object}  map[string]interface{}  "Documents found"
// @Failure      400  {object}  map[string]interface{}  "Query parameter required"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /documents/search [get]
func (h *DocumentHandler) SearchDocuments(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserIDFromRequest(r)
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	docs, err := h.documentService.SearchDocuments(r.Context(), userID, query, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    docs,
	})
}

// UploadFiles handles file uploads
func (h *DocumentHandler) UploadFiles(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement file upload
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// UploadDirectory handles directory uploads
func (h *DocumentHandler) UploadDirectory(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement directory upload
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}
