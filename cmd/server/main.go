package main

import (
	"log"

	"github.com/self-learning-organization-v2/identity-service/internal/config"
	"github.com/self-learning-organization-v2/identity-service/internal/db"
	"github.com/self-learning-organization-v2/identity-service/internal/server"
)

// main is the entry point for the Identity Service application.
// It initializes the service by loading configuration, setting up the database,
// and starting the HTTP server with authentication endpoints.
func main() {
	// Load application configuration from YAML file
	// This includes database connection string, JWT settings, and server port
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("failed to load configs: %v", err)
	}

	// Initialize database connection and run migrations
	// This sets up PostgreSQL connection and creates/updates database schema
	gdb, err := db.Initialize(cfg.Database.URL)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	// Create and start the HTTP server
	// The server includes authentication endpoints (signup/login) and middleware
	s := server.New(cfg, gdb)
	if err := s.Run(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
