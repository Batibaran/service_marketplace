// Package api provides HTTP handlers and routing for the rating service REST API.
//
//	@title			Rating Service API
//	@description	A service marketplace rating API that allows customers to rate service providers
//	@version		1.0
//	@host			localhost:8080
//	@BasePath		/
//	@schemes		http https
//	@accept			json
//	@produce		json
package api

import (
	"log/slog"
	"net/http"

	"service_marketplace/rating-service/internal/domain"
	"service_marketplace/rating-service/internal/service"
	"service_marketplace/rating-service/internal/validation"

	"github.com/gin-gonic/gin"
)

// RatingHandler handles HTTP requests for rating-related operations.
// It provides REST API endpoints for creating ratings and retrieving average ratings.
type RatingHandler struct {
	service *service.RatingService
}

// NewRatingHandler creates a new rating handler with the provided rating service.
func NewRatingHandler(service *service.RatingService) *RatingHandler {
	return &RatingHandler{service: service}
}

// CreateRating handles POST /ratings requests to create a new rating.
// It validates the request payload and creates a rating for the specified service provider.
// Returns 201 Created with the rating details on success, or 400/500 on error.
//
//	@Summary		Create a new rating
//	@Description	Create a new rating for a service provider by a customer
//	@Tags			ratings
//	@Accept			json
//	@Produce		json
//	@Param			rating	body		domain.CreateRatingRequest	true	"Rating data"
//	@Success		201		{object}	domain.Rating				"Rating created successfully"
//	@Failure		400		{object}	map[string]string			"Invalid request data"
//	@Failure		500		{object}	map[string]string			"Internal server error"
//	@Router			/ratings [post]
func (h *RatingHandler) CreateRating(c *gin.Context) {
	var req domain.CreateRatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Warn("Invalid JSON format in rating request", "error", err, "client_ip", c.ClientIP())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	// Validate request
	if err := validation.ValidateStruct(req); err != nil {
		slog.Warn("Validation failed for rating request",
			"error", err,
			"provider_id", req.ServiceProviderID,
			"customer_id", req.CustomerID)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert request to domain model
	rating := &domain.Rating{
		ServiceProviderID: req.ServiceProviderID,
		CustomerID:        req.CustomerID,
		Rating:            req.Rating,
		Comment:           req.Comment,
	}

	if err := h.service.CreateRating(rating); err != nil {
		slog.Error("Failed to create rating",
			"error", err,
			"provider_id", req.ServiceProviderID,
			"customer_id", req.CustomerID,
			"rating", req.Rating)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rating"})
		return
	}

	c.JSON(http.StatusCreated, rating)
}

// GetAverageRating handles GET /ratings/:provider_id requests to retrieve average rating.
// It validates the provider_id parameter and returns the calculated average rating.
// Returns 200 OK with the average rating on success, or 400/500 on error.
//
//	@Summary		Get average rating for a service provider
//	@Description	Retrieve the calculated average rating for a specific service provider
//	@Tags			ratings
//	@Accept			json
//	@Produce		json
//	@Param			provider_id	path		string	true	"Service Provider ID (UUID)"
//	@Success		200			{object}	map[string]float64	"Average rating"
//	@Failure		400			{object}	map[string]string	"Invalid provider ID"
//	@Failure		500			{object}	map[string]string	"Internal server error"
//	@Router			/ratings/{provider_id} [get]
func (h *RatingHandler) GetAverageRating(c *gin.Context) {
	providerID := c.Param("provider_id")

	// Validate provider_id is a valid UUID
	if err := validation.ValidateStruct(struct {
		ProviderID string `validate:"required,uuid4"`
	}{ProviderID: providerID}); err != nil {
		slog.Warn("Invalid provider_id in get average rating request", "provider_id", providerID, "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid provider_id: must be a valid UUID"})
		return
	}

	avg, err := h.service.GetAverageRating(providerID)
	if err != nil {
		slog.Error("Failed to get average rating", "provider_id", providerID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get average rating"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"average_rating": avg})
}
