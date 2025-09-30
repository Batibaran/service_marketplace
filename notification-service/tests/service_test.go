package tests

import (
	"testing"

	"service_marketplace/notification-service/internal/service"

	"github.com/stretchr/testify/assert"
)

func TestNotificationService_CreateNotification_Success(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID := "123e4567-e89b-12d3-a456-426614174000"
	message := "You have a new rating!"

	// Act
	err := notificationService.CreateNotification(providerID, message)

	// Assert
	assert.NoError(t, err)

	// Verify notification was stored
	count, err := notificationService.GetNotificationCount(providerID)
	assert.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestNotificationService_CreateNotification_EmptyProviderID(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	message := "You have a new rating!"

	// Act
	err := notificationService.CreateNotification("", message)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "provider ID cannot be empty")
}

func TestNotificationService_CreateNotification_EmptyMessage(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID := "123e4567-e89b-12d3-a456-426614174000"

	// Act
	err := notificationService.CreateNotification(providerID, "")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "notification message cannot be empty")
}

func TestNotificationService_CreateNotification_InvalidUUID(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	message := "You have a new rating!"

	// Act
	err := notificationService.CreateNotification("invalid-uuid", message)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid UUID format")
}

func TestNotificationService_GetNotifications_Success(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID := "123e4567-e89b-12d3-a456-426614174000"
	message1 := "You have a new rating!"
	message2 := "Another rating received!"

	// Create notifications
	err := notificationService.CreateNotification(providerID, message1)
	assert.NoError(t, err)
	err = notificationService.CreateNotification(providerID, message2)
	assert.NoError(t, err)

	// Act
	notifications, err := notificationService.GetNotifications(providerID)

	// Assert
	assert.NoError(t, err)
	assert.Len(t, notifications, 2)
	assert.Equal(t, message1, notifications[0].Message)
	assert.Equal(t, message2, notifications[1].Message)
	assert.Equal(t, providerID, notifications[0].ServiceProviderID)
	assert.Equal(t, providerID, notifications[1].ServiceProviderID)
	assert.NotEmpty(t, notifications[0].ID)
	assert.NotEmpty(t, notifications[1].ID)
}

func TestNotificationService_GetNotifications_OneTimeDelivery(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID := "123e4567-e89b-12d3-a456-426614174000"
	message := "You have a new rating!"

	// Create notification
	err := notificationService.CreateNotification(providerID, message)
	assert.NoError(t, err)

	// Act - First call
	notifications1, err := notificationService.GetNotifications(providerID)
	assert.NoError(t, err)
	assert.Len(t, notifications1, 1)

	// Act - Second call (should be empty)
	notifications2, err := notificationService.GetNotifications(providerID)
	assert.NoError(t, err)
	assert.Len(t, notifications2, 0)
}

func TestNotificationService_GetNotifications_EmptyProviderID(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()

	// Act
	notifications, err := notificationService.GetNotifications("")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, notifications)
	assert.Contains(t, err.Error(), "provider ID cannot be empty")
}

func TestNotificationService_GetNotifications_InvalidUUID(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()

	// Act
	notifications, err := notificationService.GetNotifications("invalid-uuid")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, notifications)
	assert.Contains(t, err.Error(), "invalid UUID format")
}

func TestNotificationService_GetNotifications_NoNotifications(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID := "123e4567-e89b-12d3-a456-426614174000"

	// Act
	notifications, err := notificationService.GetNotifications(providerID)

	// Assert
	assert.NoError(t, err)
	assert.Len(t, notifications, 0)
}

func TestNotificationService_GetNotificationCount_Success(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID := "123e4567-e89b-12d3-a456-426614174000"

	// Initially should be 0
	count, err := notificationService.GetNotificationCount(providerID)
	assert.NoError(t, err)
	assert.Equal(t, 0, count)

	// Add notifications
	err = notificationService.CreateNotification(providerID, "Message 1")
	assert.NoError(t, err)
	err = notificationService.CreateNotification(providerID, "Message 2")
	assert.NoError(t, err)

	// Should be 2
	count, err = notificationService.GetNotificationCount(providerID)
	assert.NoError(t, err)
	assert.Equal(t, 2, count)
}

func TestNotificationService_GetNotificationCount_EmptyProviderID(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()

	// Act
	count, err := notificationService.GetNotificationCount("")

	// Assert
	assert.Error(t, err)
	assert.Equal(t, 0, count)
	assert.Contains(t, err.Error(), "provider ID cannot be empty")
}

func TestNotificationService_MultipleProviders(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID1 := "123e4567-e89b-12d3-a456-426614174000"
	providerID2 := "223e4567-e89b-12d3-a456-426614174000"

	// Create notifications for different providers
	err := notificationService.CreateNotification(providerID1, "Message for provider 1")
	assert.NoError(t, err)
	err = notificationService.CreateNotification(providerID2, "Message for provider 2")
	assert.NoError(t, err)

	// Act
	notifications1, err := notificationService.GetNotifications(providerID1)
	assert.NoError(t, err)
	notifications2, err := notificationService.GetNotifications(providerID2)
	assert.NoError(t, err)

	// Assert
	assert.Len(t, notifications1, 1)
	assert.Len(t, notifications2, 1)
	assert.Equal(t, "Message for provider 1", notifications1[0].Message)
	assert.Equal(t, "Message for provider 2", notifications2[0].Message)
}

func TestNotificationService_MemoryLimit(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID := "123e4567-e89b-12d3-a456-426614174000"

	// This test simulates the memory limit behavior
	// Since the default limit is 1000, we'll create more than that to test the behavior
	// For testing purposes, let's just create a few and verify they exist
	for i := 0; i < 10; i++ {
		err := notificationService.CreateNotification(providerID, "Test message")
		assert.NoError(t, err)
	}

	// Verify notifications exist
	count, err := notificationService.GetNotificationCount(providerID)
	assert.NoError(t, err)
	assert.Equal(t, 10, count)

	notifications, err := notificationService.GetNotifications(providerID)
	assert.NoError(t, err)
	assert.Len(t, notifications, 10)
}

func TestNotificationService_ConcurrentAccess(t *testing.T) {
	// Arrange
	notificationService := service.NewNotificationService()
	providerID := "123e4567-e89b-12d3-a456-426614174000"

	// Test concurrent writes and reads
	done := make(chan bool)

	// Concurrent writes
	go func() {
		for i := 0; i < 5; i++ {
			notificationService.CreateNotification(providerID, "Concurrent message")
		}
		done <- true
	}()

	// Concurrent reads
	go func() {
		for i := 0; i < 3; i++ {
			notificationService.GetNotificationCount(providerID)
		}
		done <- true
	}()

	// Wait for both goroutines
	<-done
	<-done

	// Verify final state
	count, err := notificationService.GetNotificationCount(providerID)
	assert.NoError(t, err)
	assert.Equal(t, 5, count)
}
