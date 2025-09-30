// Package main provides the entry point for the rating service server.
// It initializes the database connection, runs migrations, and starts the HTTP server.
package main

import (
	"database/sql"
	"log/slog"
	"os"
	"time"

	"service_marketplace/rating-service/internal/api"
	"service_marketplace/rating-service/internal/config"
	"service_marketplace/rating-service/internal/migration"
	"service_marketplace/rating-service/internal/repository"
	"service_marketplace/rating-service/internal/service"

	_ "service_marketplace/rating-service/docs" // Import generated docs

	_ "github.com/lib/pq"
)

// connectWithRetry attempts to connect to the database with retry logic.
// It retries up to maxRetries times with the specified delay between attempts.
// Returns a connected database instance or exits the program if all retries fail.
func connectWithRetry(dbSource string, maxRetries int, delay time.Duration) *sql.DB {
	var db *sql.DB
	var err error

	for i := 1; i <= maxRetries; i++ {
		db, err = sql.Open("postgres", dbSource)
		if err == nil {
			// Test the connection
			if err = db.Ping(); err == nil {
				slog.Info("Successfully connected to database", "attempt", i)
				return db
			}
			db.Close()
		}

		if i == maxRetries {
			slog.Error("Failed to connect to database after all attempts", "attempts", maxRetries, "error", err)
			os.Exit(1)
		}

		time.Sleep(delay)
	}
	return nil // Should never reach here
}

// migrateWithRetry attempts to run database migrations with retry logic.
// It retries up to maxRetries times with the specified delay between attempts.
// Exits the program if all migration attempts fail.
func migrateWithRetry(db *sql.DB, maxRetries int, delay time.Duration) {
	var err error

	for i := 1; i <= maxRetries; i++ {
		migrator := migration.NewMigrator(db)
		err = migrator.Up()
		if err == nil {
			slog.Info("Database migrations completed successfully", "attempt", i)
			return
		}

		if i == maxRetries {
			slog.Error("Failed to run database migrations after all attempts", "attempts", maxRetries, "error", err)
			os.Exit(1)
		}

		time.Sleep(delay)
	}
}

// setupLogger configures and initializes the structured logger with JSON format.
func setupLogger(cfg *config.Config) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.Log.GetLogLevel(),
	})

	logger := slog.New(handler)
	slog.SetDefault(logger)

	slog.Info("Logger initialized", "level", cfg.Log.Level, "format", "JSON")
}

// main is the entry point for the rating service.
// It loads configuration, connects to the database, runs migrations,
// and starts the HTTP server on port 8080.
func main() {
	cfg := config.LoadConfig()

	// Initialize structured logging
	setupLogger(cfg)

	// Connect to database with retry logic
	db := connectWithRetry(cfg.DBSource, 30, 2*time.Second)
	defer db.Close()

	// Run database migrations with retry logic
	migrateWithRetry(db, 10, 1*time.Second)

	ratingRepo := repository.NewPostgresRatingRepository(db)

	notificationClient := service.NewNotificationClient(cfg.NotificationServiceURL)
	ratingService := service.NewRatingService(ratingRepo, notificationClient)
	ratingHandler := api.NewRatingHandler(ratingService)

	router := api.SetupRouter(ratingHandler)

	slog.Info("Starting rating service server", "port", 8080)
	router.Run(":8080")
}
