package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRole struct {
	gorm.Model
	ID     uuid.UUID `gorm:"type:uuid;primaryKey;not Null"`
	UserID uuid.UUID `gorm:"type:uuid;primaryKey;not Null"`
	RoleID uuid.UUID `gorm:"type:uuid;primaryKey;not Null"`
}
