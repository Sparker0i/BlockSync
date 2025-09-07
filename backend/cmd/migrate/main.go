package main

import (
	"log"

	"twitter-sync/internal/config"
	"twitter-sync/internal/database"
)

func main() {
	// Load configuration
	cfg := config.Load()

	log.Println("Running database migrations...")

	// Initialize database
	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.AutoMigrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	log.Println("Database migrations completed successfully")
}