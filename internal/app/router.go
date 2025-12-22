package app

import (
	"encoding/json"
	"net/http"
	"time"

	"context"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/syncrules/backend/internal/api/handlers"
	"github.com/syncrules/backend/internal/api/middleware"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/database"
)

// NewRouter creates and configures the HTTP router
func NewRouter(
	handlers *Handlers,
	services *Services,
	db *database.PostgresDB,
	redis *database.RedisClient,
	cfg *config.Config,
) *mux.Router {
	router := mux.NewRouter()

	// Middleware (order matters!)
	router.Use(middleware.RequestID)               // Generate request ID first
	router.Use(middleware.ObservabilityMiddleware) // Observability (tracing, metrics, logging)
	router.Use(middleware.Recovery)
	router.Use(middleware.CORS)
	router.Use(middleware.AuditMiddleware(services.Audit)) // Audit middleware logs all requests

	// Handle OPTIONS requests for all routes (CORS preflight) - must be before specific routes
	router.PathPrefix("/").Methods("OPTIONS").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CORS headers are already set by middleware, just return OK
		w.WriteHeader(http.StatusOK)
	})

	// Metrics endpoint (Prometheus)
	router.Handle("/metrics", promhttp.Handler()).Methods("GET")

	// Health check
	router.HandleFunc("/health", newHealthHandler(db, redis)).Methods("GET")

	// API v1 routes
	setupAPIRoutes(router, handlers, cfg)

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
func setupAPIRoutes(router *mux.Router, handlers *Handlers, cfg *config.Config) {
	apiV1 := router.PathPrefix("/api/v1").Subrouter()

	// Authentication routes (public)
	setupAuthRoutes(apiV1, handlers.Auth, cfg)

	// User routes (protected)
	setupUserRoutes(apiV1, handlers.User, cfg)

	// Document routes (protected)
	setupDocumentRoutes(apiV1, handlers.Document, cfg)

	// MCP Keys routes (protected)
	setupMCPKeyRoutes(apiV1, handlers.MCPKey, cfg)

	// Activity routes (protected)
	setupActivityRoutes(apiV1, handlers.Activity, cfg)

	// Sync routes (protected)
	setupSyncRoutes(apiV1, handlers.Sync, cfg)

	// Usage routes (protected)
	setupUsageRoutes(apiV1, handlers.Usage, cfg)

	// Plans routes
	setupPlanRoutes(apiV1, handlers.Plan, cfg)

	// Audit routes (protected)
	setupAuditRoutes(apiV1, handlers.Audit, cfg)
}

// setupAuthRoutes configures authentication routes
func setupAuthRoutes(apiV1 *mux.Router, handler *handlers.AuthHandler, cfg *config.Config) {
	authRoutes := apiV1.PathPrefix("/auth").Subrouter()
	authRoutes.HandleFunc("/google", handler.GoogleOAuth).Methods("POST", "OPTIONS")
	authRoutes.HandleFunc("/refresh", handler.RefreshToken).Methods("POST", "OPTIONS")
	authRoutes.HandleFunc("/logout", handler.Logout).Methods("POST", "OPTIONS")
	authRoutes.HandleFunc("/me", middleware.Auth(handler.GetMe, cfg.JWTSecret)).Methods("GET", "OPTIONS")
}

// setupUserRoutes configures user routes
func setupUserRoutes(apiV1 *mux.Router, handler *handlers.UserHandler, cfg *config.Config) {
	userRoutes := apiV1.PathPrefix("/users").Subrouter()
	userRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	userRoutes.HandleFunc("/{id}", handler.GetUser).Methods("GET")
	userRoutes.HandleFunc("/{id}", handler.UpdateUser).Methods("PUT")
	userRoutes.HandleFunc("/{id}", handler.DeleteUser).Methods("DELETE")
}

// setupDocumentRoutes configures document routes
func setupDocumentRoutes(apiV1 *mux.Router, handler *handlers.DocumentHandler, cfg *config.Config) {
	docRoutes := apiV1.PathPrefix("/documents").Subrouter()
	docRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret))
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
func setupMCPKeyRoutes(apiV1 *mux.Router, handler *handlers.MCPKeyHandler, cfg *config.Config) {
	mcpRoutes := apiV1.PathPrefix("/mcp-keys").Subrouter()
	mcpRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	mcpRoutes.HandleFunc("", handler.ListKeys).Methods("GET")
	mcpRoutes.HandleFunc("", handler.CreateKey).Methods("POST")
	mcpRoutes.HandleFunc("/{id}", handler.GetKey).Methods("GET")
	mcpRoutes.HandleFunc("/{id}", handler.UpdateKey).Methods("PUT")
	mcpRoutes.HandleFunc("/{id}", handler.DeleteKey).Methods("DELETE")
	mcpRoutes.HandleFunc("/{id}/validate", handler.ValidateKey).Methods("POST")
}

// setupActivityRoutes configures activity routes
func setupActivityRoutes(apiV1 *mux.Router, handler *handlers.ActivityHandler, cfg *config.Config) {
	activityRoutes := apiV1.PathPrefix("/activities").Subrouter()
	activityRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	activityRoutes.HandleFunc("", handler.ListActivities).Methods("GET")
	activityRoutes.HandleFunc("/stats", handler.GetStats).Methods("GET")
	activityRoutes.HandleFunc("/history", handler.GetHistory).Methods("GET")
}

// setupSyncRoutes configures sync routes
func setupSyncRoutes(apiV1 *mux.Router, handler *handlers.SyncHandler, cfg *config.Config) {
	syncRoutes := apiV1.PathPrefix("/sync").Subrouter()
	syncRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	syncRoutes.HandleFunc("/settings", handler.GetSettings).Methods("GET")
	syncRoutes.HandleFunc("/settings", handler.UpdateSettings).Methods("PUT")
	syncRoutes.HandleFunc("/ide-connections", handler.ListIDEConnections).Methods("GET")
	syncRoutes.HandleFunc("/ide-connections", handler.CreateIDEConnection).Methods("POST")
	syncRoutes.HandleFunc("/ide-connections/{id}", handler.UpdateIDEConnection).Methods("PUT")
	syncRoutes.HandleFunc("/ide-connections/{id}", handler.DeleteIDEConnection).Methods("DELETE")
	syncRoutes.HandleFunc("/sync", handler.TriggerSync).Methods("POST")
}

// setupUsageRoutes configures usage routes
func setupUsageRoutes(apiV1 *mux.Router, handler *handlers.UsageHandler, cfg *config.Config) {
	usageRoutes := apiV1.PathPrefix("/usage").Subrouter()
	usageRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	usageRoutes.HandleFunc("/stats", handler.GetStats).Methods("GET")
	usageRoutes.HandleFunc("/limits", handler.GetLimits).Methods("GET")
	usageRoutes.HandleFunc("/history", handler.GetHistory).Methods("GET")
}

// setupPlanRoutes configures plan routes
func setupPlanRoutes(apiV1 *mux.Router, handler *handlers.PlanHandler, cfg *config.Config) {
	planRoutes := apiV1.PathPrefix("/plans").Subrouter()
	planRoutes.HandleFunc("", handler.ListPlans).Methods("GET")
	planRoutes.HandleFunc("/{id}", handler.GetPlan).Methods("GET")
	planRoutesSub := planRoutes.PathPrefix("/{id}").Subrouter()
	planRoutesSub.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	planRoutesSub.HandleFunc("/subscribe", handler.Subscribe).Methods("POST")
}

// setupAuditRoutes configures audit routes
func setupAuditRoutes(apiV1 *mux.Router, handler *handlers.AuditHandler, cfg *config.Config) {
	auditRoutes := apiV1.PathPrefix("/audit").Subrouter()
	auditRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	auditRoutes.HandleFunc("/logs", handler.GetAuditLogs).Methods("GET")
	auditRoutes.HandleFunc("/logs/{id}", handler.GetAuditLog).Methods("GET")
	auditRoutes.HandleFunc("/logs/user/{userId}", handler.GetAuditLogsByUser).Methods("GET")
	auditRoutes.HandleFunc("/logs/resource/{resourceType}/{resourceId}", handler.GetAuditLogsByResource).Methods("GET")
	auditRoutes.HandleFunc("/logs/action/{action}", handler.GetAuditLogsByAction).Methods("GET")
}
