package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Role represents a role entity in the Role-Based Access Control (RBAC) system.
// Roles define permissions and access levels that can be assigned to users.
// This model is part of the RBAC implementation for managing user permissions.
type Role struct {
	gorm.Model            // Embeds GORM's base model (ID, CreatedAt, UpdatedAt, DeletedAt)
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`             // Unique identifier for the role
	Name        string    `gorm:"type:varchar(50);unique;not null"` // Role name (e.g., "admin", "user", "moderator")
	Description string    `gorm:"type:text"`                        // Detailed description of the role's purpose and permissions
}
