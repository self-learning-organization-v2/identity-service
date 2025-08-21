package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRole represents the many-to-many relationship between users and roles.
// This is a junction table that allows users to have multiple roles and roles
// to be assigned to multiple users, implementing the RBAC (Role-Based Access Control) system.
type UserRole struct {
	gorm.Model           // Embeds GORM's base model (ID, CreatedAt, UpdatedAt, DeletedAt)
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;not Null"` // Unique identifier for the user-role assignment
	UserID     uuid.UUID `gorm:"type:uuid;primaryKey;not Null"` // Foreign key reference to the User table
	RoleID     uuid.UUID `gorm:"type:uuid;primaryKey;not Null"` // Foreign key reference to the Role table
}
