package tests

import (
	"testing"

	"service_marketplace/rating-service/internal/domain"
	"service_marketplace/rating-service/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRatingRepository is a mock implementation of RatingRepository
type MockRatingRepository struct {
	mock.Mock
}

func (m *MockRatingRepository) Save(rating *domain.Rating) error {
	args := m.Called(rating)
	return args.Error(0)
}

func (m *MockRatingRepository) GetByServiceProviderID(providerID string) ([]*domain.Rating, error) {
	args := m.Called(providerID)
	return args.Get(0).([]*domain.Rating), args.Error(1)
}

// MockNotificationClient is a mock implementation of NotificationClientInterface
type MockNotificationClient struct {
	mock.Mock
}

func (m *MockNotificationClient) NotifyNewRating(rating *domain.Rating) error {
	args := m.Called(rating)
	return args.Error(0)
}

func TestRatingService_CreateRating_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockRatingRepository)
	mockNotification := new(MockNotificationClient)
	ratingService := service.NewRatingService(mockRepo, mockNotification)

	rating := &domain.Rating{
		ServiceProviderID: "123e4567-e89b-12d3-a456-426614174000",
		CustomerID:        "223e4567-e89b-12d3-a456-426614174000",
		Rating:            4.5,
		Comment:           "Great service!",
	}

	mockRepo.On("Save", mock.AnythingOfType("*domain.Rating")).Return(nil)
	mockNotification.On("NotifyNewRating", mock.AnythingOfType("*domain.Rating")).Return(nil)

	// Act
	err := ratingService.CreateRating(rating)

	// Assert
	assert.NoError(t, err)
	assert.NotEmpty(t, rating.ID) // UUID should be generated
	mockRepo.AssertExpectations(t)

	// Give some time for the goroutine to complete
	// Note: In real tests, we might want to make this more deterministic
	// by using dependency injection for the goroutine handling
}

func TestRatingService_CreateRating_InvalidProviderID(t *testing.T) {
	// Arrange
	mockRepo := new(MockRatingRepository)
	mockNotification := new(MockNotificationClient)
	ratingService := service.NewRatingService(mockRepo, mockNotification)

	rating := &domain.Rating{
		ServiceProviderID: "", // Invalid: empty
		CustomerID:        "223e4567-e89b-12d3-a456-426614174000",
		Rating:            4.5,
		Comment:           "Great service!",
	}

	// Act
	err := ratingService.CreateRating(rating)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "service provider ID cannot be empty")
	mockRepo.AssertNotCalled(t, "Save")
	mockNotification.AssertNotCalled(t, "NotifyNewRating")
}

func TestRatingService_CreateRating_InvalidRating(t *testing.T) {
	// Arrange
	mockRepo := new(MockRatingRepository)
	mockNotification := new(MockNotificationClient)
	ratingService := service.NewRatingService(mockRepo, mockNotification)

	rating := &domain.Rating{
		ServiceProviderID: "123e4567-e89b-12d3-a456-426614174000",
		CustomerID:        "223e4567-e89b-12d3-a456-426614174000",
		Rating:            6.0, // Invalid: out of range
		Comment:           "Great service!",
	}

	// Act
	err := ratingService.CreateRating(rating)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "rating must be between 1 and 5")
	mockRepo.AssertNotCalled(t, "Save")
	mockNotification.AssertNotCalled(t, "NotifyNewRating")
}

func TestRatingService_GetAverageRating_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockRatingRepository)
	mockNotification := new(MockNotificationClient)
	ratingService := service.NewRatingService(mockRepo, mockNotification)

	providerID := "123e4567-e89b-12d3-a456-426614174000"
	ratings := []*domain.Rating{
		{Rating: 4.0},
		{Rating: 5.0},
		{Rating: 3.0},
	}

	mockRepo.On("GetByServiceProviderID", providerID).Return(ratings, nil)

	// Act
	avg, err := ratingService.GetAverageRating(providerID)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, 4.0, avg) // (4+5+3)/3 = 4.0
	mockRepo.AssertExpectations(t)
}

func TestRatingService_GetAverageRating_NoRatings(t *testing.T) {
	// Arrange
	mockRepo := new(MockRatingRepository)
	mockNotification := new(MockNotificationClient)
	ratingService := service.NewRatingService(mockRepo, mockNotification)

	providerID := "123e4567-e89b-12d3-a456-426614174000"
	ratings := []*domain.Rating{}

	mockRepo.On("GetByServiceProviderID", providerID).Return(ratings, nil)

	// Act
	avg, err := ratingService.GetAverageRating(providerID)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, 0.0, avg) // No ratings should return 0
	mockRepo.AssertExpectations(t)
}

func TestRatingService_GetAverageRating_InvalidProviderID(t *testing.T) {
	// Arrange
	mockRepo := new(MockRatingRepository)
	mockNotification := new(MockNotificationClient)
	ratingService := service.NewRatingService(mockRepo, mockNotification)

	// Act
	avg, err := ratingService.GetAverageRating("")

	// Assert
	assert.Error(t, err)
	assert.Equal(t, 0.0, avg)
	assert.Contains(t, err.Error(), "provider ID cannot be empty")
	mockRepo.AssertNotCalled(t, "GetByServiceProviderID")
}

func TestRatingService_GetAverageRating_InvalidUUID(t *testing.T) {
	// Arrange
	mockRepo := new(MockRatingRepository)
	mockNotification := new(MockNotificationClient)
	ratingService := service.NewRatingService(mockRepo, mockNotification)

	// Act
	avg, err := ratingService.GetAverageRating("invalid-uuid")

	// Assert
	assert.Error(t, err)
	assert.Equal(t, 0.0, avg)
	assert.Contains(t, err.Error(), "invalid UUID format")
	mockRepo.AssertNotCalled(t, "GetByServiceProviderID")
}
