package auth

import "github.com/self-learning-organization-v2/identity-service/internal/models"

type SignupRequest struct {
	Email       string `json:"email" validate:"omitempty,email"`
	Phone       string `json:"phone" validate:"omitempty"`
	Username    string `json:"username" validate:"omitempty,alphanum"`
	Password    string `json:"password" validate:"required,min=8"`
	FirstName   string
	LastName    string
	DisplayName string
	Gender      models.Gender
}

type LoginRequest struct {
	Email    string `json:"email" validate:"omitempty,email"`
	Phone    string `json:"phone" validate:"omitempty"`
	Username string `json:"username" validate:"omitempty,alphanum"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
}
