// Package service contains the business logic and service layer implementations for the rating service.
package service

import (
	"errors"
	"fmt"
	"log/slog"
	"service_marketplace/rating-service/internal/domain"
	"service_marketplace/rating-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

var (
	ErrRatingNotFound    = errors.New("rating not found")
	ErrInvalidProviderID = errors.New("invalid service provider ID")
	ErrDatabaseOperation = errors.New("database operation failed")
)

// NotificationClientInterface defines the interface for sending rating notifications.
type NotificationClientInterface interface {
	// NotifyNewRating sends a notification about a new rating to the notification service.
	NotifyNewRating(rating *domain.Rating) error
}

// RatingService provides business logic for managing ratings.
type RatingService struct {
	repo         repository.RatingRepository
	notification NotificationClientInterface
}

// NewRatingService creates a new RatingService with the provided dependencies.
func NewRatingService(repo repository.RatingRepository, notification NotificationClientInterface) *RatingService {
	return &RatingService{
		repo:         repo,
		notification: notification,
	}
}

// CreateRating creates and saves a new rating for a service provider.
// Returns an error if validation or database operation fails.
func (s *RatingService) CreateRating(rating *domain.Rating) error {
	if rating.ServiceProviderID == "" {
		return fmt.Errorf("%w: service provider ID cannot be empty", ErrInvalidProviderID)
	}
	if rating.Rating < 1 || rating.Rating > 5 {
		return fmt.Errorf("rating must be between 1 and 5, got: %.2f", rating.Rating)
	}

	rating.ID = uuid.New().String()

	err := s.repo.Save(rating)
	if err != nil {
		slog.Error("Database error saving rating", "rating_id", rating.ID, "error", err)
		return fmt.Errorf("%w: failed to save rating: %v", ErrDatabaseOperation, err)
	}

	go s.sendNotificationWithRetry(rating, 3)

	return nil
}

// sendNotificationWithRetry implements a retry mechanism for sending notifications.
// It attempts to send a notification up to maxRetries times with exponential backoff.
// This function runs asynchronously and logs all retry attempts and failures.
func (s *RatingService) sendNotificationWithRetry(rating *domain.Rating, maxRetries int) {
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := s.notification.NotifyNewRating(rating)
		if err == nil {
			return
		}

		lastErr = err
		if attempt < maxRetries {
			// Exponential backoff: wait 1s, 2s, 4s...
			waitTime := time.Duration(1<<(attempt-1)) * time.Second
			time.Sleep(waitTime)
		}
	}

	slog.Error("Failed to send notification for rating after all attempts",
		"rating_id", rating.ID,
		"attempts", maxRetries,
		"provider_id", rating.ServiceProviderID,
		"rating", rating.Rating,
		"error", lastErr)
}

// GetAverageRating calculates and returns the average rating for a service provider.
// Returns 0 if no ratings are found.
func (s *RatingService) GetAverageRating(providerID string) (float64, error) {
	if providerID == "" {
		return 0, fmt.Errorf("%w: provider ID cannot be empty", ErrInvalidProviderID)
	}

	if _, err := uuid.Parse(providerID); err != nil {
		return 0, fmt.Errorf("%w: invalid UUID format for provider ID: %s", ErrInvalidProviderID, providerID)
	}

	ratings, err := s.repo.GetByServiceProviderID(providerID)
	if err != nil {
		slog.Error("Database error retrieving ratings for provider", "provider_id", providerID, "error", err)
		return 0, fmt.Errorf("%w: failed to retrieve ratings for provider %s: %v", ErrDatabaseOperation, providerID, err)
	}

	if len(ratings) == 0 {
		return 0, nil
	}

	var total float64
	for _, r := range ratings {
		total += r.Rating
	}

	return total / float64(len(ratings)), nil
}
