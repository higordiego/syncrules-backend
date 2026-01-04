package app

import (
	"encoding/json"
	"net/http"
	"time"

	"context"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/syncrules/backend/internal/api/handlers"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/database"
)

// NewRouter creates and configures the HTTP router
func NewRouter(
	handlers *Handlers,
	services *Services,
	repos *Repositories,
	db *database.PostgresDB,
	redis *database.RedisClient,
	cfg *config.Config,
) *mux.Router {
	router := mux.NewRouter()
	// router.StrictSlash(true) // Disable to avoid unexpected 404/301 on subrouters

	// Middleware (order matters!)
	router.Use(middleware.RequestID)               // Generate request ID first
	router.Use(middleware.ObservabilityMiddleware) // Observability (tracing, metrics, logging)
	router.Use(middleware.Recovery)
	router.Use(middleware.CORS) // CORS headers for all routes

	// Handle OPTIONS requests for all routes (CORS preflight)
	router.PathPrefix("/").Methods("OPTIONS").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CORS headers are already set by middleware, just return OK
		w.WriteHeader(http.StatusOK)
	})

	// Metrics endpoint (Prometheus) - NO account scoping
	router.Handle("/metrics", promhttp.Handler()).Methods("GET")

	// Health check - NO account scoping
	router.HandleFunc("/health", newHealthHandler(db, redis)).Methods("GET")

	// Swagger documentation
	router.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
	)).Methods("GET")

	// API v1 routes
	setupAPIRoutes(router, handlers, repos, cfg)

	return router
}

// newHealthHandler creates a health check handler
func newHealthHandler(db *database.PostgresDB, redis *database.RedisClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		dbHealthy := true
		if err := db.Ping(ctx); err != nil {
			dbHealthy = false
		}

		redisHealthy := true
		if err := redis.Ping(ctx); err != nil {
			redisHealthy = false
		}

		status := http.StatusOK
		if !dbHealthy || !redisHealthy {
			status = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":   "ok",
			"database": map[string]bool{"healthy": dbHealthy},
			"redis":    map[string]bool{"healthy": redisHealthy},
		})
	}
}

// setupAPIRoutes configures all API routes
func setupAPIRoutes(router *mux.Router, handlers *Handlers, repos *Repositories, cfg *config.Config) {
	apiV1 := router.PathPrefix("/api/v1").Subrouter()

	// Authentication routes (public - NO account scoping)
	setupAuthRoutes(apiV1, handlers.Auth, repos, cfg)

	// Authenticated routes (auth only, NO account scoping) - for routes that don't need account context
	authenticatedRoutes := apiV1.PathPrefix("").Subrouter()
	authenticatedRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret, repos.User))

	// Account routes that don't require account scoping (user needs to see/list accounts first)
	authenticatedRoutes.HandleFunc("/accounts", handlers.Account.CreateAccount).Methods("POST")
	authenticatedRoutes.HandleFunc("/accounts/", handlers.Account.CreateAccount).Methods("POST")
	authenticatedRoutes.HandleFunc("/accounts", handlers.Account.ListAccounts).Methods("GET")
	authenticatedRoutes.HandleFunc("/accounts/", handlers.Account.ListAccounts).Methods("GET")

	// Protected routes subrouter - applies auth + account scoping to all routes
	protectedRoutes := apiV1.PathPrefix("").Subrouter()
	protectedRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret, repos.User))
	protectedRoutes.Use(middleware.AccountScopingMiddleware(repos.Account))

	// User routes (protected - account scoped)
	setupUserRoutes(protectedRoutes, handlers.User, cfg)

	// Account-scoped routes
	accountRoutes := protectedRoutes.PathPrefix("/accounts").Subrouter()

	// Member routes that use account ID from context (convenience endpoint)
	protectedRoutes.HandleFunc("/members", handlers.Account.GetAccountMembersFromContext).Methods("GET")

	// Other account and member routes
	setupAccountRoutes(accountRoutes, handlers.Account)

	// Project routes (protected - account scoped)
	setupProjectRoutes(protectedRoutes, handlers.Project, cfg)

	// Folder routes (protected - account scoped)
	setupFolderRoutes(protectedRoutes, handlers.Folder, cfg)

	// Rule routes (protected - account scoped)
	setupRuleRoutes(protectedRoutes, handlers.Rule, cfg)

	// Project Permission routes (protected - account scoped)
	setupProjectPermissionRoutes(protectedRoutes, handlers.ProjectPermission, cfg)

	// Folder Permission routes (protected - account scoped)
	setupFolderPermissionRoutes(protectedRoutes, handlers.FolderPermission, cfg)

	// Group routes (standalone protected + nested under accounts - account scoped)
	setupGroupRoutes(protectedRoutes, accountRoutes, handlers.Group, cfg)

	// Invite routes (protected - account scoped)
	setupInviteRoutes(protectedRoutes, handlers.Invite, cfg)

	// Document routes (protected - account scoped)
	setupDocumentRoutes(protectedRoutes, handlers.Document, cfg)

	// MCP Keys routes (protected - account scoped)
	setupMCPKeyRoutes(protectedRoutes, handlers.MCPKey, cfg)

	// Activity routes (protected - account scoped)
	setupActivityRoutes(protectedRoutes, handlers.Activity, cfg)

	// Sync routes (protected - account scoped)
	setupSyncRoutes(protectedRoutes, handlers.Sync, cfg)

	// Usage routes (protected - account scoped)
	setupUsageRoutes(protectedRoutes, handlers.Usage, cfg)

	// Plans routes (public listing, protected subscription)
	setupPlanRoutes(apiV1, protectedRoutes, handlers.Plan, cfg)

}

// setupAuthRoutes configures authentication routes
func setupAuthRoutes(apiV1 *mux.Router, handler *handlers.AuthHandler, repos *Repositories, cfg *config.Config) {
	authRoutes := apiV1.PathPrefix("/auth").Subrouter()
	authRoutes.HandleFunc("/google", handler.GoogleOAuth).Methods("POST", "OPTIONS")
	authRoutes.HandleFunc("/refresh", handler.RefreshToken).Methods("POST", "OPTIONS")
	authRoutes.HandleFunc("/logout", handler.Logout).Methods("POST", "OPTIONS")
	// Note: /me route validates user exists in database
	authRoutes.HandleFunc("/me", middleware.Auth(handler.GetMe, cfg.JWTSecret, repos.User)).Methods("GET", "OPTIONS")
}

// setupUserRoutes configures user routes
func setupUserRoutes(router *mux.Router, handler *handlers.UserHandler, cfg *config.Config) {
	userRoutes := router.PathPrefix("/users").Subrouter()
	userRoutes.HandleFunc("/search", handler.SearchUsers).Methods("GET")
	userRoutes.HandleFunc("/{id}", handler.GetUser).Methods("GET")
	userRoutes.HandleFunc("/{id}", handler.UpdateUser).Methods("PUT")
	userRoutes.HandleFunc("/{id}", handler.DeleteUser).Methods("DELETE")
}

// setupDocumentRoutes configures document routes
func setupDocumentRoutes(router *mux.Router, handler *handlers.DocumentHandler, cfg *config.Config) {
	docRoutes := router.PathPrefix("/documents").Subrouter()
	docRoutes.HandleFunc("", handler.ListDocuments).Methods("GET")
	docRoutes.HandleFunc("", handler.CreateDocument).Methods("POST")
	docRoutes.HandleFunc("/search", handler.SearchDocuments).Methods("GET")
	docRoutes.HandleFunc("/upload", handler.UploadFiles).Methods("POST")
	docRoutes.HandleFunc("/upload-directory", handler.UploadDirectory).Methods("POST")
	docRoutes.HandleFunc("/{id}", handler.GetDocument).Methods("GET")
	docRoutes.HandleFunc("/{id}", handler.UpdateDocument).Methods("PUT")
	docRoutes.HandleFunc("/{id}", handler.DeleteDocument).Methods("DELETE")
	docRoutes.HandleFunc("/{id}/path", handler.GetDocumentPath).Methods("GET")
	docRoutes.HandleFunc("/{id}/move", handler.MoveDocument).Methods("POST")
}

// setupMCPKeyRoutes configures MCP key routes
func setupMCPKeyRoutes(router *mux.Router, handler *handlers.MCPKeyHandler, cfg *config.Config) {
	mcpRoutes := router.PathPrefix("/mcp-keys").Subrouter()
	mcpRoutes.HandleFunc("", handler.ListKeys).Methods("GET")
	mcpRoutes.HandleFunc("", handler.CreateKey).Methods("POST")
	mcpRoutes.HandleFunc("/{id}", handler.GetKey).Methods("GET")
	mcpRoutes.HandleFunc("/{id}", handler.UpdateKey).Methods("PUT")
	mcpRoutes.HandleFunc("/{id}", handler.DeleteKey).Methods("DELETE")
	mcpRoutes.HandleFunc("/{id}/validate", handler.ValidateKey).Methods("POST")
}

// setupActivityRoutes configures activity routes
func setupActivityRoutes(router *mux.Router, handler *handlers.ActivityHandler, cfg *config.Config) {
	activityRoutes := router.PathPrefix("/activities").Subrouter()
	activityRoutes.HandleFunc("", handler.ListActivities).Methods("GET")
	activityRoutes.HandleFunc("/stats", handler.GetStats).Methods("GET")
	activityRoutes.HandleFunc("/history", handler.GetHistory).Methods("GET")
}

// setupSyncRoutes configures sync routes
func setupSyncRoutes(router *mux.Router, handler *handlers.SyncHandler, cfg *config.Config) {
	syncRoutes := router.PathPrefix("/sync").Subrouter()
	syncRoutes.HandleFunc("/settings", handler.GetSettings).Methods("GET")
	syncRoutes.HandleFunc("/settings", handler.UpdateSettings).Methods("PUT")
	syncRoutes.HandleFunc("/ide-connections", handler.ListIDEConnections).Methods("GET")
	syncRoutes.HandleFunc("/ide-connections", handler.CreateIDEConnection).Methods("POST")
	syncRoutes.HandleFunc("/ide-connections/{id}", handler.UpdateIDEConnection).Methods("PUT")
	syncRoutes.HandleFunc("/ide-connections/{id}", handler.DeleteIDEConnection).Methods("DELETE")
	syncRoutes.HandleFunc("/sync", handler.TriggerSync).Methods("POST")
}

// setupUsageRoutes configures usage routes
func setupUsageRoutes(router *mux.Router, handler *handlers.UsageHandler, cfg *config.Config) {
	usageRoutes := router.PathPrefix("/usage").Subrouter()
	usageRoutes.HandleFunc("/stats", handler.GetStats).Methods("GET")
	usageRoutes.HandleFunc("/limits", handler.GetLimits).Methods("GET")
	usageRoutes.HandleFunc("/history", handler.GetHistory).Methods("GET")
}

// setupPlanRoutes configures plan routes
func setupPlanRoutes(publicRouter *mux.Router, protectedRouter *mux.Router, handler *handlers.PlanHandler, cfg *config.Config) {
	// Public routes (no auth required)
	planRoutes := publicRouter.PathPrefix("/plans").Subrouter()
	planRoutes.HandleFunc("", handler.ListPlans).Methods("GET")
	planRoutes.HandleFunc("/{id}", handler.GetPlan).Methods("GET")

	// Protected routes (auth + account scoping required)
	planRoutesProtected := protectedRouter.PathPrefix("/plans").Subrouter()
	planRoutesProtected.HandleFunc("/{id}/subscribe", handler.Subscribe).Methods("POST")
}

// setupAccountRoutes configures account routes
func setupAccountRoutes(accountRoutes *mux.Router, handler *handlers.AccountHandler) {
	accountRoutes.HandleFunc("/{id}", handler.GetAccount).Methods("GET")
	accountRoutes.HandleFunc("/{id}", handler.UpdateAccount).Methods("PUT")
	accountRoutes.HandleFunc("/{id}", handler.DeleteAccount).Methods("DELETE")
	// Member routes
	accountRoutes.HandleFunc("/{id}/members", handler.GetAccountMembers).Methods("GET")
	accountRoutes.HandleFunc("/{id}/members", handler.AddAccountMember).Methods("POST")
	accountRoutes.HandleFunc("/{id}/members/search", handler.SearchMembers).Methods("GET") // Search members by email (must be before /{id}/members/{userId})
	accountRoutes.HandleFunc("/{id}/members/{userId}", handler.RemoveAccountMember).Methods("DELETE")
	accountRoutes.HandleFunc("/{id}/members/{userId}/role", handler.UpdateAccountMemberRole).Methods("PUT")
}

// setupGroupRoutes configures group routes
func setupGroupRoutes(router *mux.Router, accountSubrouter *mux.Router, handler *handlers.GroupHandler, cfg *config.Config) {
	// Nested group routes under accounts
	accountSubrouter.HandleFunc("/{id}/groups", handler.ListGroups).Methods("GET")
	accountSubrouter.HandleFunc("/{id}/groups", handler.CreateGroup).Methods("POST")
	accountSubrouter.HandleFunc("/{id}/groups/associate", handler.AddGroupToAccount).Methods("POST")
	accountSubrouter.HandleFunc("/{id}/groups/{groupId}", handler.RemoveGroupFromAccount).Methods("DELETE")

	// Standalone group routes
	groupRoutes := router.PathPrefix("/groups").Subrouter()
	groupRoutes.HandleFunc("", handler.ListAllGroups).Methods("GET")
	groupRoutes.HandleFunc("", handler.CreateGroup).Methods("POST")
	groupRoutes.HandleFunc("/{id}", handler.GetGroup).Methods("GET")
	groupRoutes.HandleFunc("/{id}", handler.UpdateGroup).Methods("PUT")
	groupRoutes.HandleFunc("/{id}", handler.DeleteGroup).Methods("DELETE")
	groupRoutes.HandleFunc("/{id}/members", handler.ListGroupMembers).Methods("GET")
	groupRoutes.HandleFunc("/{id}/members", handler.AddGroupMember).Methods("POST")
	groupRoutes.HandleFunc("/{id}/members/{userId}", handler.RemoveGroupMember).Methods("DELETE")
}

// setupProjectRoutes configures project routes
func setupProjectRoutes(router *mux.Router, handler *handlers.ProjectHandler, cfg *config.Config) {
	projectRoutes := router.PathPrefix("/projects").Subrouter()
	projectRoutes.HandleFunc("", handler.CreateProject).Methods("POST")
	projectRoutes.HandleFunc("/", handler.CreateProject).Methods("POST")
	projectRoutes.HandleFunc("", handler.ListProjects).Methods("GET")
	projectRoutes.HandleFunc("/", handler.ListProjects).Methods("GET")
	projectRoutes.HandleFunc("/{id}", handler.GetProject).Methods("GET")
	projectRoutes.HandleFunc("/{id}", handler.UpdateProject).Methods("PUT")
	projectRoutes.HandleFunc("/{id}", handler.DeleteProject).Methods("DELETE")
}

// setupFolderRoutes configures folder routes
func setupFolderRoutes(router *mux.Router, handler *handlers.FolderHandler, cfg *config.Config) {
	folderRoutes := router.PathPrefix("/folders").Subrouter()
	folderRoutes.HandleFunc("", handler.ListFolders).Methods("GET")
	folderRoutes.HandleFunc("", handler.CreateFolder).Methods("POST")
	folderRoutes.HandleFunc("/{id}", handler.GetFolder).Methods("GET")
	folderRoutes.HandleFunc("/{id}/move", handler.MoveFolder).Methods("POST")
	folderRoutes.HandleFunc("/{id}/share", handler.ShareFolder).Methods("POST")
	folderRoutes.HandleFunc("/{id}/share/{projectId}", handler.UnshareFolder).Methods("DELETE")
	folderRoutes.HandleFunc("/{id}/shared-projects", handler.GetSharedProjects).Methods("GET")
	folderRoutes.HandleFunc("/{id}", handler.DeleteFolder).Methods("DELETE")
}

// setupRuleRoutes configures rule routes
func setupRuleRoutes(router *mux.Router, handler *handlers.RuleHandler, cfg *config.Config) {
	ruleRoutes := router.PathPrefix("/rules").Subrouter()
	ruleRoutes.HandleFunc("", handler.ListRules).Methods("GET")
	ruleRoutes.HandleFunc("", handler.CreateRule).Methods("POST")
	ruleRoutes.HandleFunc("/{id}", handler.GetRule).Methods("GET")
	ruleRoutes.HandleFunc("/{id}", handler.UpdateRule).Methods("PUT")
	ruleRoutes.HandleFunc("/{id}", handler.DeleteRule).Methods("DELETE")
	ruleRoutes.HandleFunc("/{id}/move", handler.MoveRule).Methods("POST")
}

// setupProjectPermissionRoutes configures project permission routes
func setupProjectPermissionRoutes(router *mux.Router, handler *handlers.ProjectPermissionHandler, cfg *config.Config) {
	permissionRoutes := router.PathPrefix("/project-permissions").Subrouter()
	permissionRoutes.HandleFunc("", handler.ListPermissions).Methods("GET")
	permissionRoutes.HandleFunc("", handler.CreatePermission).Methods("POST")
	permissionRoutes.HandleFunc("/toggle-inherit", handler.ToggleInheritPermissions).Methods("POST")
	permissionRoutes.HandleFunc("/{id}", handler.UpdatePermission).Methods("PUT")
	permissionRoutes.HandleFunc("/{id}", handler.DeletePermission).Methods("DELETE")
}

// setupFolderPermissionRoutes configures folder permission routes
func setupFolderPermissionRoutes(router *mux.Router, handler *handlers.FolderPermissionHandler, cfg *config.Config) {
	permissionRoutes := router.PathPrefix("/folders/{folderId}/permissions").Subrouter()
	permissionRoutes.HandleFunc("", handler.ListPermissions).Methods("GET")
	permissionRoutes.HandleFunc("", handler.CreatePermission).Methods("POST")

	// Direct routes (not under folderId) for update/delete if needed,
	// typically REST uses /permissions/{id} but here we might want scoped or direct.
	// The handler uses mux vars for list/create, but update/delete uses just {id}
	// So we need another subrouter or just global registration

	globalPermissionRoutes := router.PathPrefix("/folder-permissions").Subrouter()
	globalPermissionRoutes.HandleFunc("/{id}", handler.UpdatePermission).Methods("PUT")
	globalPermissionRoutes.HandleFunc("/{id}", handler.DeletePermission).Methods("DELETE")
}

// setupInviteRoutes configures invite routes
func setupInviteRoutes(router *mux.Router, handler *handlers.InviteHandler, cfg *config.Config) {
	inviteRoutes := router.PathPrefix("/invites").Subrouter()
	inviteRoutes.HandleFunc("", handler.CreateInvite).Methods("POST")
	inviteRoutes.HandleFunc("/pending", handler.GetPendingInvitesByEmail).Methods("GET")
	inviteRoutes.HandleFunc("/my-pending", handler.GetPendingInvitesForUser).Methods("GET") // Get pending invites for logged-in user
	inviteRoutes.HandleFunc("/{id}/accept", handler.AcceptInvite).Methods("POST")
	inviteRoutes.HandleFunc("/{id}/reject", handler.RejectInvite).Methods("POST") // Reject invite
}
