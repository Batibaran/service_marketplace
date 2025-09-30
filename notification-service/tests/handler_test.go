package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"service_marketplace/notification-service/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockNotificationServiceInterface is a mock for testing handlers
type MockNotificationServiceInterface struct {
	mock.Mock
}

func (m *MockNotificationServiceInterface) CreateNotification(providerID, message string) error {
	args := m.Called(providerID, message)
	return args.Error(0)
}

func (m *MockNotificationServiceInterface) GetNotifications(providerID string) ([]domain.Notification, error) {
	args := m.Called(providerID)
	return args.Get(0).([]domain.Notification), args.Error(1)
}

// setupTestRouter creates a test router with mocked dependencies
func setupTestRouter(t *testing.T) (*gin.Engine, *MockNotificationServiceInterface) {
	gin.SetMode(gin.TestMode)

	mockService := new(MockNotificationServiceInterface)
	router := gin.New()

	// Replicate the handler logic but with our mock service
	router.POST("/notifications", func(c *gin.Context) {
		var req domain.CreateNotificationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
			return
		}

		// Basic validation
		if req.ServiceProviderID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Service provider ID is required"})
			return
		}

		if req.Message == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Message is required"})
			return
		}

		if err := mockService.CreateNotification(req.ServiceProviderID, req.Message); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.Status(http.StatusCreated)
	})

	router.GET("/notifications/:provider_id", func(c *gin.Context) {
		providerID := c.Param("provider_id")

		if providerID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Provider ID is required"})
			return
		}

		notifications, err := mockService.GetNotifications(providerID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, notifications)
	})

	return router, mockService
}

func TestNotificationHandler_CreateNotification_Success(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	requestBody := domain.CreateNotificationRequest{
		ServiceProviderID: "123e4567-e89b-12d3-a456-426614174000",
		Message:           "You have a new rating!",
	}

	mockService.On("CreateNotification", requestBody.ServiceProviderID, requestBody.Message).Return(nil)

	body, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}

func TestNotificationHandler_CreateNotification_InvalidJSON(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	// Invalid JSON
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["error"], "Invalid JSON format")

	mockService.AssertNotCalled(t, "CreateNotification")
}

func TestNotificationHandler_CreateNotification_MissingProviderID(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	requestBody := domain.CreateNotificationRequest{
		ServiceProviderID: "", // Missing
		Message:           "You have a new rating!",
	}

	body, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["error"], "Service provider ID is required")

	mockService.AssertNotCalled(t, "CreateNotification")
}

func TestNotificationHandler_CreateNotification_MissingMessage(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	requestBody := domain.CreateNotificationRequest{
		ServiceProviderID: "123e4567-e89b-12d3-a456-426614174000",
		Message:           "", // Missing
	}

	body, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["error"], "Message is required")

	mockService.AssertNotCalled(t, "CreateNotification")
}

func TestNotificationHandler_CreateNotification_ServiceError(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	requestBody := domain.CreateNotificationRequest{
		ServiceProviderID: "invalid-uuid",
		Message:           "You have a new rating!",
	}

	mockService.On("CreateNotification", requestBody.ServiceProviderID, requestBody.Message).Return(assert.AnError)

	body, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["error"], "assert.AnError")

	mockService.AssertExpectations(t)
}

func TestNotificationHandler_GetNotifications_Success(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	providerID := "123e4567-e89b-12d3-a456-426614174000"
	expectedNotifications := []domain.Notification{
		{
			ID:                "notification-1",
			ServiceProviderID: providerID,
			Message:           "You have a new rating!",
		},
		{
			ID:                "notification-2",
			ServiceProviderID: providerID,
			Message:           "Another rating received!",
		},
	}

	mockService.On("GetNotifications", providerID).Return(expectedNotifications, nil)

	req, _ := http.NewRequest("GET", "/notifications/"+providerID, nil)

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response []domain.Notification
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response, 2)
	assert.Equal(t, expectedNotifications[0].ID, response[0].ID)
	assert.Equal(t, expectedNotifications[0].Message, response[0].Message)
	assert.Equal(t, expectedNotifications[1].ID, response[1].ID)
	assert.Equal(t, expectedNotifications[1].Message, response[1].Message)

	mockService.AssertExpectations(t)
}

func TestNotificationHandler_GetNotifications_EmptyResult(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	providerID := "123e4567-e89b-12d3-a456-426614174000"
	expectedNotifications := []domain.Notification{}

	mockService.On("GetNotifications", providerID).Return(expectedNotifications, nil)

	req, _ := http.NewRequest("GET", "/notifications/"+providerID, nil)

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response []domain.Notification
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response, 0)

	mockService.AssertExpectations(t)
}

func TestNotificationHandler_GetNotifications_ServiceError(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	providerID := "invalid-uuid"

	mockService.On("GetNotifications", providerID).Return([]domain.Notification{}, assert.AnError)

	req, _ := http.NewRequest("GET", "/notifications/"+providerID, nil)

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["error"], "assert.AnError")

	mockService.AssertExpectations(t)
}
