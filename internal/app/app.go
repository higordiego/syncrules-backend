package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/syncrules/backend/internal/api/handlers"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/database"
	"github.com/syncrules/backend/internal/observability"
	"github.com/syncrules/backend/internal/repository"
	"github.com/syncrules/backend/internal/service"
	"github.com/syncrules/backend/internal/storage"
	"go.uber.org/zap"
)

// App represents the application and its dependencies
type App struct {
	config  *config.Config
	db      *database.PostgresDB
	redis   *database.RedisClient
	storage storage.Storage
	router  *http.Server
	cleanup []func()
}

// NewApp creates a new application instance
func NewApp(cfg *config.Config) (*App, error) {
	app := &App{
		config:  cfg,
		cleanup: make([]func(), 0),
	}

	// Initialize observability first
	if err := app.initObservability(); err != nil {
		return nil, fmt.Errorf("failed to initialize observability: %w", err)
	}

	// Initialize database connections
	if err := app.initDatabase(); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize storage
	if err := app.initStorage(); err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	// Initialize services and handlers
	app.initServices()

	// Setup router
	if err := app.initRouter(); err != nil {
		return nil, fmt.Errorf("failed to initialize router: %w", err)
	}

	return app, nil
}

// initObservability initializes logging, tracing, and metrics
func (a *App) initObservability() error {
	// Initialize structured logger
	if err := observability.InitLogger(a.config.LogLevel, a.config.Environment); err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	a.cleanup = append(a.cleanup, func() {
		_ = observability.Sync()
	})

	observability.Logger.Info("Starting application",
		zap.String("environment", a.config.Environment),
		zap.Int("port", a.config.Port),
	)

	// Initialize tracing
	traceCleanup, err := observability.InitTracing("syncrules-backend", a.config.JaegerURL, a.config.OTLPEndpoint, a.config.OTLPInsecure)
	if err != nil {
		return fmt.Errorf("failed to initialize tracing: %w", err)
	}
	a.cleanup = append(a.cleanup, traceCleanup)

	// Initialize metrics
	_, err = observability.InitMetrics("syncrules-backend")
	if err != nil {
		return fmt.Errorf("failed to initialize metrics: %w", err)
	}

	observability.Logger.Info("Observability initialized",
		zap.String("jaeger_url", a.config.JaegerURL),
		zap.String("otlp_endpoint", a.config.OTLPEndpoint),
	)

	return nil
}

// initDatabase initializes database connections
func (a *App) initDatabase() error {
	// Initialize PostgreSQL
	db, err := database.NewPostgresDB(a.config.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	a.db = db
	a.cleanup = append(a.cleanup, func() {
		_ = db.Close()
	})
	observability.Logger.Info("Database connected")

	// Initialize Redis
	redisClient, err := database.NewRedisClient(a.config.RedisURL)
	if err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}
	a.redis = redisClient
	a.cleanup = append(a.cleanup, func() {
		_ = redisClient.Close()
	})
	observability.Logger.Info("Redis connected")

	return nil
}

// initStorage initializes file storage (local or S3)
func (a *App) initStorage() error {
	storageInstance, err := storage.NewStorage(a.config)
	if err != nil {
		return fmt.Errorf("failed to create storage: %w", err)
	}
	a.storage = storageInstance

	observability.Logger.Info("Storage initialized",
		zap.String("type", a.config.StorageType),
	)

	return nil
}

// initServices initializes repositories, services, and handlers
func (a *App) initServices() {
	// Initialize repositories
	repos := a.initRepositories()

	// Initialize services
	services := a.initServicesFromRepos(repos)

	// Initialize handlers
	a.initHandlers(services)
}

// Repositories holds all repository instances
type Repositories struct {
	User          repository.UserRepository
	Document      repository.DocumentRepository
	MCPKey        repository.MCPKeyRepository
	Activity      repository.ActivityRepository
	IDEConnection repository.IDEConnectionRepository
	MCPSettings   repository.MCPSettingsRepository
	UsageStats    repository.UsageStatsRepository
	AuditLog      repository.AuditLogRepository
}

// initRepositories initializes all repositories
func (a *App) initRepositories() *Repositories {
	return &Repositories{
		User:          repository.NewUserRepository(a.db),
		Document:      repository.NewDocumentRepository(a.db),
		MCPKey:        repository.NewMCPKeyRepository(a.db),
		Activity:      repository.NewActivityRepository(a.db),
		IDEConnection: repository.NewIDEConnectionRepository(a.db),
		MCPSettings:   repository.NewMCPSettingsRepository(a.db),
		UsageStats:    repository.NewUsageStatsRepository(a.db),
		AuditLog:      repository.NewAuditLogRepository(a.db),
	}
}

// Services holds all service instances
type Services struct {
	Audit    *service.AuditService
	Auth     *service.AuthService
	Document *service.DocumentService
	MCPKey   *service.MCPKeyService
	Activity *service.ActivityService
	Sync     *service.SyncService
	Usage    *service.UsageService
}

// initServicesFromRepos initializes all services from repositories
func (a *App) initServicesFromRepos(repos *Repositories) *Services {
	return &Services{
		Audit:    service.NewAuditService(repos.AuditLog),
		Auth:     service.NewAuthService(repos.User, a.config),
		Document: service.NewDocumentService(repos.Document, repos.Activity, repos.UsageStats, repos.User, a.config, a.storage),
		MCPKey:   service.NewMCPKeyService(repos.MCPKey, repos.Activity, a.config),
		Activity: service.NewActivityService(repos.Activity, repos.UsageStats),
		Sync:     service.NewSyncService(repos.IDEConnection, repos.MCPSettings, repos.Document, repos.Activity, a.config),
		Usage:    service.NewUsageService(repos.UsageStats, repos.User, repos.Document),
	}
}

// Handlers holds all handler instances
type Handlers struct {
	Auth     *handlers.AuthHandler
	User     *handlers.UserHandler
	Document *handlers.DocumentHandler
	MCPKey   *handlers.MCPKeyHandler
	Activity *handlers.ActivityHandler
	Sync     *handlers.SyncHandler
	Usage    *handlers.UsageHandler
	Plan     *handlers.PlanHandler
	Audit    *handlers.AuditHandler
}

// initHandlers initializes all handlers from services
func (a *App) initHandlers(services *Services) *Handlers {
	repos := a.initRepositories()

	return &Handlers{
		Auth:     handlers.NewAuthHandler(services.Auth),
		User:     handlers.NewUserHandler(repos.User, services.Auth),
		Document: handlers.NewDocumentHandler(services.Document, services.Auth),
		MCPKey:   handlers.NewMCPKeyHandler(services.MCPKey, services.Auth),
		Activity: handlers.NewActivityHandler(services.Activity, services.Auth),
		Sync:     handlers.NewSyncHandler(services.Sync, services.Auth),
		Usage:    handlers.NewUsageHandler(services.Usage, services.Auth),
		Plan:     handlers.NewPlanHandler(services.Auth),
		Audit:    handlers.NewAuditHandler(services.Audit, services.Auth),
	}
}

// initRouter initializes the HTTP router
func (a *App) initRouter() error {
	repos := a.initRepositories()
	services := a.initServicesFromRepos(repos)
	handlers := a.initHandlers(services)

	router := NewRouter(handlers, services, a.db, a.redis, a.config)

	a.router = &http.Server{
		Addr:         fmt.Sprintf(":%d", a.config.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return nil
}

// Run starts the application server
func (a *App) Run() error {
	// Start server in goroutine
	go func() {
		observability.Logger.Info("Server starting", zap.Int("port", a.config.Port))
		if err := a.router.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			observability.Logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	observability.Logger.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.router.Shutdown(ctx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	observability.Logger.Info("Server exited")
	return nil
}

// Close cleans up all resources
func (a *App) Close() error {
	// Execute cleanup functions in reverse order
	for i := len(a.cleanup) - 1; i >= 0; i-- {
		if cleanup := a.cleanup[i]; cleanup != nil {
			cleanup()
		}
	}
	return nil
}
