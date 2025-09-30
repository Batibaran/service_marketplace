// Package api provides HTTP handlers and routing for the notification service REST API.
//
//	@title			Notification Service API
//	@description	A notification service API that manages notifications for service providers
//	@version		1.0
//	@host			localhost:8081
//	@BasePath		/
//	@schemes		http https
//	@accept			json
//	@produce		json
package api

import (
	"log/slog"
	"net/http"

	"service_marketplace/notification-service/internal/domain"
	"service_marketplace/notification-service/internal/service"
	"service_marketplace/notification-service/internal/validation"

	"github.com/gin-gonic/gin"
)

// NotificationHandler handles HTTP requests for notification-related operations.
// It provides REST API endpoints for creating notifications and retrieving pending notifications.
type NotificationHandler struct {
	service *service.NotificationService
}

// NewNotificationHandler creates a new notification handler with the provided notification service.
func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

// CreateNotification handles POST /notifications requests to create a new notification.
// It validates the request payload and creates a notification for the specified service provider.
// Returns 201 Created on success, or 400 on validation/processing errors.
//
//	@Summary		Create a new notification
//	@Description	Create a new notification for a service provider
//	@Tags			notifications
//	@Accept			json
//	@Produce		json
//	@Param			notification	body	domain.CreateNotificationRequest	true	"Notification data"
//	@Success		201				"Notification created successfully"
//	@Failure		400				{object}	map[string]string	"Invalid request data"
//	@Router			/notifications [post]
func (h *NotificationHandler) CreateNotification(c *gin.Context) {
	var req domain.CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Warn("Invalid JSON format in notification request", "error", err, "client_ip", c.ClientIP())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	// Validate request
	if err := validation.ValidateStruct(req); err != nil {
		slog.Warn("Validation failed for notification request", "error", err, "provider_id", req.ServiceProviderID)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.CreateNotification(req.ServiceProviderID, req.Message); err != nil {
		slog.Error("Failed to create notification", "error", err, "provider_id", req.ServiceProviderID)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusCreated)
}

// GetNotifications handles GET /notifications/:provider_id requests to retrieve pending notifications.
// It validates the provider_id parameter and returns all pending notifications for that provider.
// Notifications are returned only once (one-time delivery). Returns 200 OK with notifications array.
//
//	@Summary		Get notifications for a service provider
//	@Description	Retrieve all pending notifications for a specific service provider (one-time delivery)
//	@Tags			notifications
//	@Accept			json
//	@Produce		json
//	@Param			provider_id	path		string	true	"Service Provider ID (UUID)"
//	@Success		200			{array}		domain.Notification	"List of notifications"
//	@Failure		400			{object}	map[string]string	"Invalid provider ID"
//	@Router			/notifications/{provider_id} [get]
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	providerID := c.Param("provider_id")

	// Validate provider_id is a valid UUID
	if err := validation.ValidateStruct(struct {
		ProviderID string `validate:"required,uuid4"`
	}{ProviderID: providerID}); err != nil {
		slog.Warn("Invalid provider_id in get notifications request", "provider_id", providerID, "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid provider_id: must be a valid UUID"})
		return
	}

	notifications, err := h.service.GetNotifications(providerID)
	if err != nil {
		slog.Error("Failed to get notifications", "provider_id", providerID, "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, notifications)
}
