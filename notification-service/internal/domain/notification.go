// Package domain contains the core business entities and data models for the notification service.
package domain

import "time"

// Notification domain model
type Notification struct {
	ID                string    `json:"id"`
	ServiceProviderID string    `json:"service_provider_id" validate:"required,uuid4"`
	Message           string    `json:"message" validate:"required,min=1,max=500"`
	CreatedAt         time.Time `json:"created_at"`
}

// CreateNotificationRequest represents the request payload for creating a notification
type CreateNotificationRequest struct {
	ServiceProviderID string `json:"service_provider_id" validate:"required,uuid4"`
	Message           string `json:"message" validate:"required,min=1,max=500"`
}
