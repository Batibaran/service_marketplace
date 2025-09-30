// Package domain contains the core business entities and data models for the rating service.
package domain

import "time"

// Rating domain model
type Rating struct {
	ID                string    `json:"id"`
	ServiceProviderID string    `json:"service_provider_id" validate:"required,uuid4"`
	CustomerID        string    `json:"customer_id" validate:"required,uuid4"`
	Rating            float64   `json:"rating" validate:"required,min=1,max=5"`
	Comment           string    `json:"comment" validate:"max=1000"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// CreateRatingRequest represents the request payload for creating a rating
type CreateRatingRequest struct {
	ServiceProviderID string  `json:"service_provider_id" validate:"required,uuid4"`
	CustomerID        string  `json:"customer_id" validate:"required,uuid4"`
	Rating            float64 `json:"rating" validate:"required,min=1,max=5"`
	Comment           string  `json:"comment" validate:"max=1000"`
}
