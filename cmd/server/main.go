package main

import (
	"log"

	"github.com/self-learning-organization-v2/identity-service/internal/config"
	"github.com/self-learning-organization-v2/identity-service/internal/db"
	"github.com/self-learning-organization-v2/identity-service/internal/server"
)

func main() {
	// Load configs
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("failed to load configs: %v", err)
	}

	// Init database
	gdb, err := db.Initialize(cfg.Database.URL)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	// Start server
	s := server.New(cfg, gdb)
	if err := s.Run(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
