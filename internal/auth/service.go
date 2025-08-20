package auth

import (
	"context"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/self-learning-organization-v2/identity-service/internal/db"
	"github.com/self-learning-organization-v2/identity-service/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo  db.UserRepository
	jwtSecret string
	jwtExpiry int
	validator *validator.Validate
}

func NewAuthService(userRepo db.UserRepository, jwtSecret string, jwtExpiry int) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
		validator: validator.New(),
	}
}

func (s *AuthService) Signup(ctx context.Context, req SignupRequest) (*models.User, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, err
	}

	if req.Email == "" && req.Phone == "" && req.Username == "" {
		return nil, errors.New("at least one of email, phone or username is required")
	}

	hasedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		DisplayName:  req.DisplayName,
		ID:           uuid.New(),
		Email:        req.Email,
		Phone:        req.Phone,
		Username:     req.Username,
		PasswordHash: string(hasedPassword),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, err
}

func (s *AuthService) Login(ctx context.Context, req LoginRequest) (string, error) {
	if err := s.validator.Struct(req); err != nil {
		return "", err
	}

	if req.Email == "" && req.Phone == "" && req.Username == "" {
		return "", errors.New("at least one of email, phone or username is required")
	}

	user, err := s.userRepo.FindByCredentials(ctx, req.Email, req.Phone, req.Username)
	if err != nil || user == nil {
		return "", errors.New("invalid username")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return "", errors.New("invalid password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"user_id": user.ID.String(),
		"exp":     time.Now().Add(time.Second * time.Duration(s.jwtExpiry)).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
