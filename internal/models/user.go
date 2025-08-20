package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email        string    `gorm:"uniqueIndex:idx_email"`
	Phone        string    `gorm:"uniqueIndex:idx_phone"`
	Username     string    `gorm:"uniqueIndex:idx_username"`
	PasswordHash string
	FirstName    string
	LastName     string
	DisplayName  string
	Gender       Gender
}

type Gender struct {
	Male   string
	Female string
}
