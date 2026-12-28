// @title CRM System API
// @version 1.0
// @description REST API for managing sellers, transactions, and sales analytics.
// @BasePath /api/v1
// @schemes http

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "crm-system/docs/swagger"
	"crm-system/internal/config"
	"crm-system/internal/database"
	"crm-system/internal/handler"
	"crm-system/internal/middleware"
	"crm-system/internal/repository/postgres"
	"crm-system/internal/service"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	// Load application configuration.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Connect to PostgreSQL.
	pool, err := database.NewPostgresPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	// Initialize repositories.
	sellerRepo := postgres.NewSellerRepository(pool)
	transactionRepo := postgres.NewTransactionRepository(pool)
	analyticsRepo := postgres.NewAnalyticsRepository(pool)

	// Initialize services.
	sellerService := service.NewSellerService(sellerRepo)
	transactionService := service.NewTransactionService(
		transactionRepo,
		sellerService,
	)
	analyticsService := service.NewAnalyticsService(
		analyticsRepo,
		sellerService,
	)

	// Initialize HTTP handlers.
	sellerHandler := handler.NewSellerHandler(sellerService)
	transactionHandler := handler.NewTransactionHandler(transactionService)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsService)

	// Register HTTP routes.
	mux := http.NewServeMux()

	handler.RegisterRoutes(
		mux,
		sellerHandler,
		transactionHandler,
		analyticsHandler,
	)

	// Register Swagger UI.
	mux.Handle(
		"GET /swagger/",
		httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		),
	)

	// Apply middleware.
	app := middleware.Recovery(
		middleware.Logging(
			middleware.CORS(mux),
		),
	)

	// Configure HTTP server.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      app,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("HTTP server started on port %s", port)

	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("start HTTP server: %w", err)
	}

	return nil
}
