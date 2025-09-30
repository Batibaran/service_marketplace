// Package main provides the entry point for the notification service server.
// It initializes the notification service and starts the HTTP server.
package main

import (
	"log/slog"
	"os"

	"service_marketplace/notification-service/internal/api"
	"service_marketplace/notification-service/internal/config"
	"service_marketplace/notification-service/internal/service"

	_ "service_marketplace/notification-service/docs" // Import generated docs
)

// setupLogger configures and initializes the structured logger with JSON format.
func setupLogger(cfg *config.Config) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.Log.GetLogLevel(),
	})

	logger := slog.New(handler)
	slog.SetDefault(logger)

	slog.Info("Logger initialized", "level", cfg.Log.Level, "format", "JSON")
}

// main is the entry point for the notification service.
// It creates the notification service, sets up HTTP handlers,
// and starts the HTTP server on port 8081.
func main() {
	cfg := config.LoadConfig()

	// Initialize structured logging
	setupLogger(cfg)

	notificationService := service.NewNotificationService()
	notificationHandler := api.NewNotificationHandler(notificationService)

	router := api.SetupRouter(notificationHandler)

	slog.Info("Starting notification service server", "port", 8081)
	router.Run(":8081")
}
