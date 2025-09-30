// Package service contains the notification client implementation for the rating service.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"service_marketplace/rating-service/internal/domain"
	"time"
)

// NotificationClient handles HTTP communication with the notification service.
type NotificationClient struct {
	Client  *http.Client
	BaseURL string
}

// NewNotificationClient creates a new notification client with optimized HTTP settings.
func NewNotificationClient(baseURL string) *NotificationClient {
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:       10,
			IdleConnTimeout:    30 * time.Second,
			DisableCompression: true,
		},
	}

	return &NotificationClient{
		Client:  client,
		BaseURL: baseURL,
	}
}

// NotifyNewRating sends a notification about a new rating to the notification service.
func (c *NotificationClient) NotifyNewRating(rating *domain.Rating) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	notification := map[string]string{
		"service_provider_id": rating.ServiceProviderID,
		"message":             fmt.Sprintf("You have a new rating of %.1f!", rating.Rating),
	}

	jsonData, err := json.Marshal(notification)
	if err != nil {
		slog.Error("Failed to marshal notification data", "error", err, "rating_id", rating.ID)
		return fmt.Errorf("failed to marshal notification data: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/notifications", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Failed to create HTTP request", "error", err, "rating_id", rating.ID)
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "rating-service/1.0")

	resp, err := c.Client.Do(req)
	if err != nil {
		slog.Error("Failed to send notification request", "error", err, "rating_id", rating.ID)
		return fmt.Errorf("failed to send notification request: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusCreated, http.StatusOK:
		// Log successful notification delivery for debugging/testing purposes (per requirements)
		slog.Info("Notification delivered for debugging/testing",
			"rating_id", rating.ID,
			"provider_id", rating.ServiceProviderID,
			"rating", rating.Rating,
			"message", fmt.Sprintf("You have a new rating of %.1f!", rating.Rating))
		return nil
	case http.StatusBadRequest:
		body, _ := io.ReadAll(resp.Body)
		slog.Error("Notification request failed with bad request",
			"rating_id", rating.ID,
			"status_code", resp.StatusCode,
			"response_body", string(body))
		return fmt.Errorf("bad request: %s", string(body))
	case http.StatusInternalServerError:
		body, _ := io.ReadAll(resp.Body)
		slog.Error("Notification service internal error",
			"rating_id", rating.ID,
			"status_code", resp.StatusCode,
			"response_body", string(body))
		return fmt.Errorf("notification service internal error: %s", string(body))
	case http.StatusServiceUnavailable:
		body, _ := io.ReadAll(resp.Body)
		slog.Warn("Notification service unavailable",
			"rating_id", rating.ID,
			"status_code", resp.StatusCode,
			"response_body", string(body))
		return fmt.Errorf("notification service unavailable: %s", string(body))
	default:
		body, _ := io.ReadAll(resp.Body)
		slog.Error("Unexpected response from notification service",
			"rating_id", rating.ID,
			"status_code", resp.StatusCode,
			"response_body", string(body))
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}
}
