package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"crm-system/internal/config"
	"crm-system/internal/database"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	var dbName string

	if err := pool.QueryRow(
		ctx,
		"SELECT current_database()",
	).Scan(&dbName); err != nil {
		return fmt.Errorf("query database: %w", err)
	}

	log.Printf("Successfully connected to database: %s", dbName)

	return nil
}
