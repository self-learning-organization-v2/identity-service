package db

import (
	"context"
	"errors"

	"github.com/self-learning-organization-v2/identity-service/internal/models"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByCredentials(ctx context.Context, email, phone, username string) (*models.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) FindByCredentials(ctx context.Context, email, phone, username string) (*models.User, error) {
	var user models.User

	query := r.db.WithContext(ctx)

	if email != "" {
		query = query.Where("email = ?", email)
	} else if phone != "" {
		query = query.Where("phone = ?", phone)
	} else if username != "" {
		query = query.Where("username = ?", username)
	} else {
		return nil, errors.New("no credentials provided")
	}

	if err := query.First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
