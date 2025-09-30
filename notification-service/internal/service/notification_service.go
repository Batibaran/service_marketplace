// Package service contains the business logic and service layer implementations for the notification service.
package service

import (
	"errors"
	"fmt"
	"log/slog"
	"service_marketplace/notification-service/internal/domain"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrInvalidProviderID indicates an invalid service provider ID.
	ErrInvalidProviderID = errors.New("invalid service provider ID")
	// ErrEmptyMessage indicates an empty notification message.
	ErrEmptyMessage = errors.New("notification message cannot be empty")
)

// NotificationService manages in-memory notification storage with one-time delivery.
type NotificationService struct {
	notifications    map[string][]domain.Notification
	mu               sync.RWMutex // Use RWMutex for better read performance
	maxNotifications int          // Limit to prevent memory bloat
}

// NewNotificationService creates a new notification service with default configuration.
func NewNotificationService() *NotificationService {
	return &NotificationService{
		notifications:    make(map[string][]domain.Notification),
		maxNotifications: 1000, // Limit to prevent memory bloat
	}
}

// CreateNotification creates and stores a notification for the given service provider.
// Returns an error if validation fails.
func (s *NotificationService) CreateNotification(providerID, message string) error {
	if providerID == "" {
		return fmt.Errorf("%w: provider ID cannot be empty", ErrInvalidProviderID)
	}
	if message == "" {
		return fmt.Errorf("%w", ErrEmptyMessage)
	}

	if _, err := uuid.Parse(providerID); err != nil {
		return fmt.Errorf("%w: invalid UUID format for provider ID: %s", ErrInvalidProviderID, providerID)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	notification := domain.Notification{
		ID:                uuid.New().String(),
		ServiceProviderID: providerID,
		Message:           message,
		CreatedAt:         time.Now(),
	}

	existingNotifications := s.notifications[providerID]
	if len(existingNotifications) >= s.maxNotifications {
		slog.Warn("Notification queue full for provider, removing oldest notifications",
			"provider_id", providerID,
			"current_count", len(existingNotifications),
			"max_notifications", s.maxNotifications)
		existingNotifications = existingNotifications[len(existingNotifications)/2:]
	}

	s.notifications[providerID] = append(existingNotifications, notification)

	// Log notification creation for debugging and testing purposes (per requirements)
	slog.Info("Notification created for debugging/testing",
		"notification_id", notification.ID,
		"provider_id", providerID,
		"message", notification.Message,
		"created_at", notification.CreatedAt.Format("2006-01-02T15:04:05Z"))

	return nil
}

// GetNotifications retrieves and clears all pending notifications for a service provider.
// Implements one-time delivery - notifications are only returned once.
func (s *NotificationService) GetNotifications(providerID string) ([]domain.Notification, error) {
	if providerID == "" {
		return nil, fmt.Errorf("%w: provider ID cannot be empty", ErrInvalidProviderID)
	}

	if _, err := uuid.Parse(providerID); err != nil {
		return nil, fmt.Errorf("%w: invalid UUID format for provider ID: %s", ErrInvalidProviderID, providerID)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	userNotifications := s.notifications[providerID]
	delete(s.notifications, providerID)

	result := make([]domain.Notification, len(userNotifications))
	copy(result, userNotifications)

	return result, nil
}

// GetNotificationCount returns the current number of pending notifications for a provider.
func (s *NotificationService) GetNotificationCount(providerID string) (int, error) {
	if providerID == "" {
		return 0, fmt.Errorf("%w: provider ID cannot be empty", ErrInvalidProviderID)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	count := len(s.notifications[providerID])
	return count, nil
}
