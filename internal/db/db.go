package db

import (
	"github.com/self-learning-organization-v2/identity-service/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Initialize establishes a connection to the PostgreSQL database and runs migrations.
// This function is responsible for setting up the database connection and ensuring
// the schema is up to date with the current model definitions.
//
// Parameters:
//   - url: PostgreSQL connection string (e.g., "postgres://user:pass@localhost:5432/dbname")
//
// Returns:
//   - *gorm.DB: Database connection instance
//   - error: Any error that occurred during connection or migration
func Initialize(url string) (*gorm.DB, error) {
	// Open database connection using GORM with PostgreSQL driver
	gdb, err := gorm.Open(postgres.Open(url), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Run database migrations to ensure schema is up to date
	// This will create tables if they don't exist or update them if needed
	if err := Migrate(gdb); err != nil {
		return nil, err
	}
	return gdb, nil
}

// Migrate performs database schema migrations using GORM's AutoMigrate feature.
// It ensures that the database schema matches the current model definitions.
// AutoMigrate will create tables, add missing columns, and update indexes as needed.
//
// Parameters:
//   - gdb: GORM database connection instance
//
// Returns:
//   - error: Any error that occurred during migration
func Migrate(gdb *gorm.DB) error {
	return gdb.AutoMigrate(
		&models.Role{},     // Creates roles table for RBAC
		&models.User{},     // Creates users table for user management
		&models.UserRole{}, // Creates user_roles table for many-to-many relationship
	)
}
