// Package repository provides data access layer implementations for the rating service.
package repository

import (
	"database/sql"
	"service_marketplace/rating-service/internal/domain"
	"time"
)

// RatingRepository defines the interface for rating data operations.
// It provides methods for saving and retrieving ratings from persistent storage.
type RatingRepository interface {
	// Save persists a rating to the storage backend.
	Save(rating *domain.Rating) error
	// GetByServiceProviderID retrieves all ratings for a specific service provider.
	GetByServiceProviderID(providerID string) ([]*domain.Rating, error)
}

// PostgresRatingRepository implements RatingRepository using PostgreSQL as the storage backend.
// It provides concrete implementations for all rating data operations.
type PostgresRatingRepository struct {
	db *sql.DB
}

// NewPostgresRatingRepository creates a new PostgreSQL rating repository instance.
// It requires a database connection to perform operations.
func NewPostgresRatingRepository(db *sql.DB) RatingRepository {
	return &PostgresRatingRepository{db: db}
}

// Save stores a rating in the PostgreSQL database.
// It sets the created_at and updated_at timestamps before insertion.
// Returns an error if the database operation fails.
func (r *PostgresRatingRepository) Save(rating *domain.Rating) error {
	now := time.Now()
	rating.CreatedAt = now
	rating.UpdatedAt = now

	query := `INSERT INTO ratings (id, service_provider_id, customer_id, rating, comment, created_at, updated_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.Exec(query, rating.ID, rating.ServiceProviderID, rating.CustomerID, rating.Rating, rating.Comment, rating.CreatedAt, rating.UpdatedAt)
	return err
}

// GetByServiceProviderID retrieves all ratings for a specific service provider from PostgreSQL.
// Results are ordered by creation date in descending order (newest first).
// Returns an empty slice if no ratings are found, or an error if the database operation fails.
func (r *PostgresRatingRepository) GetByServiceProviderID(providerID string) ([]*domain.Rating, error) {
	query := `SELECT id, service_provider_id, customer_id, rating, comment, created_at, updated_at
              FROM ratings WHERE service_provider_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, providerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ratings []*domain.Rating
	for rows.Next() {
		var rating domain.Rating
		if err := rows.Scan(&rating.ID, &rating.ServiceProviderID, &rating.CustomerID, &rating.Rating, &rating.Comment, &rating.CreatedAt, &rating.UpdatedAt); err != nil {
			return nil, err
		}
		ratings = append(ratings, &rating)
	}
	return ratings, nil
}
