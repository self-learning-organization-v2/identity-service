package db

import (
	"github.com/self-learning-organization-v2/identity-service/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Initialize(url string) (*gorm.DB, error) {
	gdb, err := gorm.Open(postgres.Open(url), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := Migrate(gdb); err != nil {
		return nil, err
	}
	return gdb, nil
}

func Migrate(gdb *gorm.DB) error {
	return gdb.AutoMigrate(
		&models.Role{},
		&models.User{},
		&models.UserRole{},
	)
}
