package db

import (
	"context"
	"errors"

	"github.com/self-learning-organization-v2/identity-service/internal/models"
	"gorm.io/gorm"
)

// UserRepository defines the interface for user data access operations.
// This interface abstracts the database operations and allows for easy testing
// and potential implementation swapping (e.g., for caching or different databases).
type UserRepository interface {
	// Create persists a new user to the database
	Create(ctx context.Context, user *models.User) error

	// FindByCredentials searches for a user by email, phone, or username
	// At least one credential must be provided (email, phone, or username)
	FindByCredentials(ctx context.Context, email, phone, username string) (*models.User, error)
}

// userRepository implements the UserRepository interface using GORM and PostgreSQL.
// It provides concrete implementations of user data access operations.
type userRepository struct {
	db *gorm.DB // Database connection for executing queries
}

// NewUserRepository creates a new instance of UserRepository with the given database connection.
//
// Parameters:
//   - db: GORM database connection instance
//
// Returns:
//   - UserRepository: Interface implementation for user data access
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create persists a new user to the database.
// It uses the provided context for request cancellation and timeout handling.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - user: User model to be created in the database
//
// Returns:
//   - error: Any error that occurred during the database operation
func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// FindByCredentials searches for a user by email, phone, or username.
// The method prioritizes email over phone over username. At least one credential
// must be provided, otherwise an error is returned.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - email: User's email address (optional)
//   - phone: User's phone number (optional)
//   - username: User's username (optional)
//
// Returns:
//   - *models.User: Found user or nil if not found
//   - error: Any error that occurred during the search or if no credentials provided
func (r *userRepository) FindByCredentials(ctx context.Context, email, phone, username string) (*models.User, error) {
	var user models.User

	// Start building the query with context
	query := r.db.WithContext(ctx)

	// Build WHERE clause based on provided credentials
	// Priority: email > phone > username
	if email != "" {
		query = query.Where("email = ?", email)
	} else if phone != "" {
		query = query.Where("phone = ?", phone)
	} else if username != "" {
		query = query.Where("username = ?", username)
	} else {
		// Return error if no credentials were provided
		return nil, errors.New("no credentials provided")
	}

	// Execute the query and get the first matching user
	if err := query.First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
