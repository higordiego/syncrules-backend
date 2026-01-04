package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/syncrules/backend/internal/api/handlers/dto"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/api/utils"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/observability"
	"github.com/syncrules/backend/internal/service"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"
)

// ProjectHandler handles project requests
type ProjectHandler struct {
	projectService *service.ProjectService
}

// NewProjectHandler creates a new project handler
func NewProjectHandler(projectService *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
	}
}

// CreateProject handles project creation
// @Summary      Create a new project
// @Description  Create a new project within the current account
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateProjectRequest true "Project creation request"
// @Success      201  {object}  map[string]interface{}  "Project created successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Failure      500  {object}  map[string]interface{}  "Internal server error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /projects [post]
func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project.create")
	defer span.End()

	authCtx, err := domain.GetAuthContext(r.Context())
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeAuthRequired, "Unauthorized"))
		return
	}

	var req dto.CreateProjectRequest

	// Decode and validate request body
	if err := utils.DecodeAndValidateJSON(w, r, &req); err != nil {
		observability.RecordSpanError(ctx, err)
		utils.WriteValidationError(w, err)
		return
	}

	// AccountID comes from context (set by AccountScopingMiddleware)
	accountID, err := middleware.GetAccountIDFromRequest(r)
	if err != nil {
		utils.WriteError(w, err.(*domain.AppError))
		return
	}

	project, err := h.projectService.CreateProject(ctx, service.CreateProjectRequest{
		AccountID:   accountID,
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   authCtx.UserID,
	})

	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to create project", zap.Error(err))
		utils.WriteError(w, err)
		return
	}

	observability.AddSpanAttributes(ctx,
		attribute.String("project.id", project.ID.String()),
		attribute.String("project.name", project.Name),
		attribute.String("project.account_id", project.AccountID.String()),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    project,
	})
}

// GetProject gets a project by ID
// @Summary      Get project by ID
// @Description  Retrieve a project by its ID
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Project ID"
// @Success      200  {object}  map[string]interface{}  "Project retrieved successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid project ID"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Failure      404  {object}  map[string]interface{}  "Project not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /projects/{id} [get]
func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project.get")
	defer span.End()

	authCtx, err := domain.GetAuthContext(r.Context())
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeAuthRequired, "Unauthorized"))
		return
	}

	vars := mux.Vars(r)
	projectID, err := uuid.Parse(vars["id"])
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeValidation, "Invalid project ID"))
		return
	}

	// AccountID comes from context (set by AccountScopingMiddleware)
	accountID, err := middleware.GetAccountIDFromRequest(r)
	if err != nil {
		utils.WriteError(w, err.(*domain.AppError))
		return
	}

	// Validate user is member of account before getting project (IDOR protection)
	project, err := h.projectService.GetProjectByIDWithAccessCheck(ctx, projectID, authCtx.UserID, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		utils.WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    project,
	})
}

// ListProjects lists all projects for an account
// @Summary      List all projects
// @Description  Retrieve all projects for the current account
// @Tags         projects
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Projects retrieved successfully"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Failure      500  {object}  map[string]interface{}  "Internal server error"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /projects [get]
func (h *ProjectHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project.list")
	defer span.End()

	authCtx, err := domain.GetAuthContext(r.Context())
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeAuthRequired, "Unauthorized"))
		return
	}

	// AccountID comes from context (set by AccountScopingMiddleware)
	accountID, err := middleware.GetAccountIDFromRequest(r)
	if err != nil {
		utils.WriteError(w, err.(*domain.AppError))
		return
	}

	// Validate user is member of account before listing projects (IDOR protection)
	projects, err := h.projectService.GetProjectsByAccountIDWithAccessCheck(ctx, accountID, authCtx.UserID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		utils.WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    projects,
	})
}

// UpdateProject handles project updates
// @Summary      Update a project
// @Description  Update an existing project
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Project ID"
// @Param        request body dto.UpdateProjectRequest true "Project update request"
// @Success      200  {object}  map[string]interface{}  "Project updated successfully"
// @Failure      400  {object}  map[string]interface{}  "Validation error"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Failure      404  {object}  map[string]interface{}  "Project not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /projects/{id} [put]
func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project.update")
	defer span.End()

	authCtx, err := domain.GetAuthContext(r.Context())
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeAuthRequired, "Unauthorized"))
		return
	}

	vars := mux.Vars(r)
	projectID, err := uuid.Parse(vars["id"])
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeValidation, "Invalid project ID"))
		return
	}

	// AccountID comes from context (set by AccountScopingMiddleware)
	accountID, err := middleware.GetAccountIDFromRequest(r)
	if err != nil {
		utils.WriteError(w, err.(*domain.AppError))
		return
	}

	var req dto.UpdateProjectRequest

	// Decode and validate request body
	if err := utils.DecodeAndValidateJSON(w, r, &req); err != nil {
		observability.RecordSpanError(ctx, err)
		utils.WriteValidationError(w, err)
		return
	}

	// Update project with access check (validates user is member of account)
	var namePtr *string
	if req.Name != "" {
		namePtr = &req.Name
	}
	project, err := h.projectService.UpdateProjectWithAccessCheck(ctx, projectID, authCtx.UserID, accountID, namePtr, req.Description)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		observability.Logger.Error("Failed to update project", zap.Error(err))
		utils.WriteError(w, err)
		return
	}

	observability.AddSpanAttributes(ctx,
		attribute.String("project.id", project.ID.String()),
		attribute.String("project.name", project.Name),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    project,
	})
}

// DeleteProject handles project deletion
// @Summary      Delete a project
// @Description  Delete an existing project
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Project ID"
// @Success      200  {object}  map[string]interface{}  "Project deleted successfully"
// @Failure      400  {object}  map[string]interface{}  "Invalid project ID"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Failure      404  {object}  map[string]interface{}  "Project not found"
// @Security     BearerAuth
// @Security     AccountID
// @Router       /projects/{id} [delete]
func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	ctx, span := observability.StartSpan(r.Context(), "project.delete")
	defer span.End()

	authCtx, err := domain.GetAuthContext(r.Context())
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeAuthRequired, "Unauthorized"))
		return
	}

	vars := mux.Vars(r)
	projectID, err := uuid.Parse(vars["id"])
	if err != nil {
		utils.WriteError(w, domain.NewAppError(domain.ErrCodeValidation, "Invalid project ID"))
		return
	}

	// AccountID comes from context (set by AccountScopingMiddleware)
	accountID, err := middleware.GetAccountIDFromRequest(r)
	if err != nil {
		utils.WriteError(w, err.(*domain.AppError))
		return
	}

	err = h.projectService.DeleteProjectWithAccessCheck(ctx, projectID, authCtx.UserID, accountID)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		utils.WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Project deleted successfully",
	})
}
