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
	// Initialize structured logger with standard fields
	if err := observability.InitLogger("syncrules-backend", a.config.Version, a.config.LogLevel, a.config.Environment); err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	a.cleanup = append(a.cleanup, func() {
		_ = observability.Sync()
	})

	observability.Logger.Info("Starting application",
		zap.Int("port", a.config.Port),
	)

	// Initialize tracing (Jaeger only - pull-based collection)
	traceCleanup, err := observability.InitTracing("syncrules-backend", a.config.JaegerURL)
	if err != nil {
		return fmt.Errorf("failed to initialize tracing: %w", err)
	}
	a.cleanup = append(a.cleanup, traceCleanup)

	// Initialize metrics (Prometheus - pull-based collection)
	_, err = observability.InitMetrics("syncrules-backend")
	if err != nil {
		return fmt.Errorf("failed to initialize metrics: %w", err)
	}

	observability.Logger.Info("Observability initialized",
		zap.String("jaeger_url", a.config.JaegerURL),
		zap.String("note", "Traces and metrics are pull-based only - no data is sent externally"),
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
	User              repository.UserRepository
	Account           repository.AccountRepository
	Project           repository.ProjectRepository
	Folder            repository.FolderRepository
	Rule              repository.RuleRepository
	ProjectPermission repository.ProjectPermissionRepository
	FolderPermission  repository.FolderPermissionRepository
	Group             repository.GroupRepository
	Invite            repository.InviteRepository
	Document          repository.DocumentRepository
	MCPKey            repository.MCPKeyRepository
	Activity          repository.ActivityRepository
	IDEConnection     repository.IDEConnectionRepository
	MCPSettings       repository.MCPSettingsRepository
	UsageStats        repository.UsageStatsRepository
}

// initRepositories initializes all repositories
func (a *App) initRepositories() *Repositories {
	return &Repositories{
		User:              repository.NewUserRepository(a.db),
		Account:           repository.NewAccountRepository(a.db),
		Project:           repository.NewProjectRepository(a.db),
		Folder:            repository.NewFolderRepository(a.db),
		Rule:              repository.NewRuleRepository(a.db),
		ProjectPermission: repository.NewProjectPermissionRepository(a.db),
		FolderPermission:  repository.NewFolderPermissionRepository(a.db),
		Group:             repository.NewGroupRepository(a.db),
		Invite:            repository.NewInviteRepository(a.db),
		Document:          repository.NewDocumentRepository(a.db),
		MCPKey:            repository.NewMCPKeyRepository(a.db),
		Activity:          repository.NewActivityRepository(a.db),
		IDEConnection:     repository.NewIDEConnectionRepository(a.db),
		MCPSettings:       repository.NewMCPSettingsRepository(a.db),
		UsageStats:        repository.NewUsageStatsRepository(a.db),
	}
}

// Services holds all service instances
type Services struct {
	Auth              *service.AuthService
	Account           *service.AccountService
	Project           *service.ProjectService
	Folder            *service.FolderService
	Rule              *service.RuleService
	ProjectPermission *service.ProjectPermissionService
	FolderPermission  *service.FolderPermissionService
	Group             *service.GroupService
	Invite            *service.InviteService
	Document          *service.DocumentService
	MCPKey            *service.MCPKeyService
	Activity          *service.ActivityService
	Sync              *service.SyncService
	Usage             *service.UsageService
}

// initServicesFromRepos initializes all services from repositories
func (a *App) initServicesFromRepos(repos *Repositories) *Services {
	// Initialize services that don't depend on others first

	accountSvc := service.NewAccountService(repos.Account, repos.User)
	groupSvc := service.NewGroupService(repos.Group, repos.Account, repos.User)
	inviteSvc := service.NewInviteService(repos.Invite, repos.Account, repos.Group, repos.User, accountSvc, groupSvc)

	folderSvc := service.NewFolderService(repos.Folder, repos.Project, repos.Account, repos.Rule)
	ruleSvc := service.NewRuleService(repos.Rule, repos.Folder, repos.Project)
	projectPermissionSvc := service.NewProjectPermissionService(repos.ProjectPermission, repos.Project, repos.Account)
	folderPermissionSvc := service.NewFolderPermissionService(repos.FolderPermission, repos.Folder, repos.Project, repos.User, repos.Group)

	return &Services{

		Auth:              service.NewAuthService(repos.User, repos.Account, inviteSvc, a.config),
		Account:           accountSvc,
		Project:           service.NewProjectService(repos.Project, repos.Account, repos.Folder, repos.ProjectPermission),
		Folder:            folderSvc,
		Rule:              ruleSvc,
		ProjectPermission: projectPermissionSvc,
		FolderPermission:  folderPermissionSvc,
		Group:             groupSvc,
		Invite:            inviteSvc,
		Document:          service.NewDocumentService(repos.Document, repos.Activity, repos.UsageStats, repos.User, a.config, a.storage),
		MCPKey:            service.NewMCPKeyService(repos.MCPKey, repos.Project, repos.Activity, a.config),
		Activity:          service.NewActivityService(repos.Activity, repos.UsageStats),
		Sync:              service.NewSyncService(repos.IDEConnection, repos.MCPSettings, repos.Document, repos.Activity, a.config),
		Usage:             service.NewUsageService(repos.UsageStats, repos.User, repos.Document, repos.Rule, repos.Folder, repos.Activity),
	}
}

// Handlers holds all handler instances
type Handlers struct {
	Auth              *handlers.AuthHandler
	User              *handlers.UserHandler
	Account           *handlers.AccountHandler
	Project           *handlers.ProjectHandler
	Folder            *handlers.FolderHandler
	Rule              *handlers.RuleHandler
	ProjectPermission *handlers.ProjectPermissionHandler
	FolderPermission  *handlers.FolderPermissionHandler
	Group             *handlers.GroupHandler
	Invite            *handlers.InviteHandler
	Document          *handlers.DocumentHandler
	MCPKey            *handlers.MCPKeyHandler
	Activity          *handlers.ActivityHandler
	Sync              *handlers.SyncHandler
	Usage             *handlers.UsageHandler
	Plan              *handlers.PlanHandler
}

// initHandlers initializes all handlers from services
func (a *App) initHandlers(services *Services) *Handlers {
	repos := a.initRepositories()

	return &Handlers{
		Auth:              handlers.NewAuthHandler(services.Auth),
		User:              handlers.NewUserHandler(repos.User, services.Auth),
		Account:           handlers.NewAccountHandler(services.Account),
		Project:           handlers.NewProjectHandler(services.Project),
		Folder:            handlers.NewFolderHandler(services.Folder),
		Rule:              handlers.NewRuleHandler(services.Rule),
		ProjectPermission: handlers.NewProjectPermissionHandler(services.ProjectPermission),
		FolderPermission:  handlers.NewFolderPermissionHandler(services.FolderPermission),
		Group:             handlers.NewGroupHandler(services.Group),
		Invite:            handlers.NewInviteHandler(services.Invite),
		Document:          handlers.NewDocumentHandler(services.Document, services.Auth),
		MCPKey:            handlers.NewMCPKeyHandler(services.MCPKey, services.Auth),
		Activity:          handlers.NewActivityHandler(services.Activity, services.Auth),
		Sync:              handlers.NewSyncHandler(services.Sync, services.Auth),
		Usage:             handlers.NewUsageHandler(services.Usage, services.Auth),
		Plan:              handlers.NewPlanHandler(services.Auth),
	}
}

// initRouter initializes the HTTP router
func (a *App) initRouter() error {
	repos := a.initRepositories()
	services := a.initServicesFromRepos(repos)
	handlers := a.initHandlers(services)

	router := NewRouter(handlers, services, repos, a.db, a.redis, a.config)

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

// GetRepositories returns the repositories (for testing)
func (a *App) GetRepositories() *Repositories {
	return a.initRepositories()
}

// GetServices returns the services (for testing)
func (a *App) GetServices() *Services {
	repos := a.initRepositories()
	return a.initServicesFromRepos(repos)
}

// GetHandlers returns the handlers (for testing)
func (a *App) GetHandlers() *Handlers {
	repos := a.initRepositories()
	services := a.initServicesFromRepos(repos)
	return a.initHandlers(services)
}

// GetRouter returns the HTTP router (for testing)
func (a *App) GetRouter() http.Handler {
	repos := a.initRepositories()
	services := a.initServicesFromRepos(repos)
	handlers := a.initHandlers(services)
	return NewRouter(handlers, services, repos, a.db, a.redis, a.config)
}
