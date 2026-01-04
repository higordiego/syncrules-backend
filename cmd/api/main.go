package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/syncrules/backend/docs" // Swagger documentation
	"github.com/syncrules/backend/internal/app"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/observability"
	"go.uber.org/zap"
)

// @title           SyncRules API
// @version         1.0
// @description     API RESTful para gerenciamento de regras de sincronização, projetos, pastas, permissões e muito mais.
// @termsOfService  https://syncrules.com/terms

// @contact.name   API Support
// @contact.url    https://syncrules.com/support
// @contact.email  support@syncrules.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:3001
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @securityDefinitions.apikey AccountID
// @in header
// @name X-Account-Id
// @description Account ID for multi-tenant isolation

func main() {
	// Load .env file (non-fatal if not found)
	_ = godotenv.Load()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger early for startup messages
	// Use basic config since full observability will be initialized in app.NewApp
	if err := observability.InitLogger("syncrules-backend", cfg.Version, cfg.LogLevel, cfg.Environment); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer observability.Sync()

	// Create application instance
	application, err := app.NewApp(cfg)
	if err != nil {
		observability.Logger.Fatal("Failed to create application",
			zap.Error(err),
		)
	}
	defer application.Close()

	// Run application
	if err := application.Run(); err != nil {
		observability.Logger.Fatal("Application error",
			zap.Error(err),
		)
	}
}
