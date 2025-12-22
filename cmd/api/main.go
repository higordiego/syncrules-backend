package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/syncrules/backend/internal/app"
	"github.com/syncrules/backend/internal/config"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		// Não é fatal se o arquivo não existir (pode estar usando variáveis de ambiente do sistema)
		log.Printf("Warning: Error loading .env file: %v\n", err)
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Create application instance
	application, err := app.NewApp(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create application: %v\n", err)
		os.Exit(1)
	}
	defer application.Close()

	// Run application
	if err := application.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Application error: %v\n", err)
		os.Exit(1)
	}
}
