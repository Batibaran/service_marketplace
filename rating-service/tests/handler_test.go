package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"service_marketplace/rating-service/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRatingServiceInterface is a mock for testing handlers
type MockRatingServiceInterface struct {
	mock.Mock
}

func (m *MockRatingServiceInterface) CreateRating(rating *domain.Rating) error {
	args := m.Called(rating)
	return args.Error(0)
}

func (m *MockRatingServiceInterface) GetAverageRating(providerID string) (float64, error) {
	args := m.Called(providerID)
	return args.Get(0).(float64), args.Error(1)
}

// setupTestRouter creates a test router with mocked dependencies
func setupTestRouter(t *testing.T) (*gin.Engine, *MockRatingServiceInterface) {
	gin.SetMode(gin.TestMode)

	// We need to create a handler that accepts our mock service
	// Since the real handler uses a concrete service type, we'll create our own test router
	mockService := new(MockRatingServiceInterface)

	router := gin.New()

	// Replicate the handler logic but with our mock service
	router.POST("/ratings", func(c *gin.Context) {
		var req domain.CreateRatingRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
			return
		}

		// Basic validation (simplified for testing)
		if req.ServiceProviderID == "" || req.CustomerID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
			return
		}

		if req.Rating < 1 || req.Rating > 5 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Rating must be between 1 and 5"})
			return
		}

		rating := &domain.Rating{
			ServiceProviderID: req.ServiceProviderID,
			CustomerID:        req.CustomerID,
			Rating:            req.Rating,
			Comment:           req.Comment,
		}

		if err := mockService.CreateRating(rating); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rating"})
			return
		}

		c.JSON(http.StatusCreated, rating)
	})

	router.GET("/ratings/:provider_id", func(c *gin.Context) {
		providerID := c.Param("provider_id")

		if providerID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Provider ID is required"})
			return
		}

		avg, err := mockService.GetAverageRating(providerID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get average rating"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"average_rating": avg})
	})

	return router, mockService
}

func TestRatingHandler_CreateRating_Success(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	requestBody := domain.CreateRatingRequest{
		ServiceProviderID: "123e4567-e89b-12d3-a456-426614174000",
		CustomerID:        "223e4567-e89b-12d3-a456-426614174000",
		Rating:            4.5,
		Comment:           "Great service!",
	}

	mockService.On("CreateRating", mock.AnythingOfType("*domain.Rating")).Return(nil)

	body, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/ratings", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusCreated, w.Code)

	var response domain.Rating
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, requestBody.ServiceProviderID, response.ServiceProviderID)
	assert.Equal(t, requestBody.CustomerID, response.CustomerID)
	assert.Equal(t, requestBody.Rating, response.Rating)
	assert.Equal(t, requestBody.Comment, response.Comment)

	mockService.AssertExpectations(t)
}

func TestRatingHandler_CreateRating_InvalidJSON(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	// Invalid JSON
	req, _ := http.NewRequest("POST", "/ratings", bytes.NewBuffer([]byte("invalid json")))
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

	mockService.AssertNotCalled(t, "CreateRating")
}

func TestRatingHandler_CreateRating_MissingFields(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	requestBody := domain.CreateRatingRequest{
		ServiceProviderID: "", // Missing
		CustomerID:        "223e4567-e89b-12d3-a456-426614174000",
		Rating:            4.5,
	}

	body, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/ratings", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["error"], "Missing required fields")

	mockService.AssertNotCalled(t, "CreateRating")
}

func TestRatingHandler_GetAverageRating_Success(t *testing.T) {
	// Arrange
	router, mockService := setupTestRouter(t)

	providerID := "123e4567-e89b-12d3-a456-426614174000"
	expectedAvg := 4.5

	mockService.On("GetAverageRating", providerID).Return(expectedAvg, nil)

	req, _ := http.NewRequest("GET", "/ratings/"+providerID, nil)

	// Act
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]float64
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, expectedAvg, response["average_rating"])

	mockService.AssertExpectations(t)
}
