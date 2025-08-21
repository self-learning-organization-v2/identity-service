package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a user entity in the system.
// It contains all the necessary information for user authentication and profile management.
// The struct uses GORM tags for database mapping and validation.
type User struct {
	gorm.Model             // Embeds GORM's base model (ID, CreatedAt, UpdatedAt, DeletedAt)
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`     // Unique identifier for the user
	Email        string    `gorm:"uniqueIndex:idx_email"`    // User's email address (unique)
	Phone        string    `gorm:"uniqueIndex:idx_phone"`    // User's phone number (unique)
	Username     string    `gorm:"uniqueIndex:idx_username"` // User's username (unique)
	PasswordHash string    // Hashed password for security (never store plain text)
	FirstName    string    // User's first name
	LastName     string    // User's last name
	DisplayName  string    // User's display name (can be different from real name)
	Gender       string    `gorm:"type:varchar(20)"` // User's gender (male, female, other, etc.)
}

// Gender constants for type safety
const (
	GenderMale           = "male"
	GenderFemale         = "female"
	GenderOther          = "other"
	GenderPreferNotToSay = "prefer_not_to_say"
)

// IsValidGender checks if the gender value is valid
func IsValidGender(gender string) bool {
	switch gender {
	case GenderMale, GenderFemale, GenderOther, GenderPreferNotToSay:
		return true
	default:
		return false
	}
}
