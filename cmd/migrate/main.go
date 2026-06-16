package main

import (
	"context"
	"log"
	"os"

	"github.com/Bhanu280801/user-api/config"
	"github.com/Bhanu280801/user-api/internal/repository"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	db, err := repository.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	// Read migration file
	sql, err := os.ReadFile("db/migrations/001_create_users.sql")
	if err != nil {
		log.Fatalf("failed to read migration file: %v", err)
	}

	// Execute migration
	_, err = db.Exec(context.Background(), string(sql))
	if err != nil {
		log.Fatalf("failed to execute migration: %v", err)
	}

	log.Println("Migration applied successfully! The users table now exists.")
}
