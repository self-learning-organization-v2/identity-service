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

// AuthService handles the business logic for user authentication and authorization.
// It provides methods for user registration (signup) and authentication (login),
// including password hashing, JWT token generation, and input validation.
type AuthService struct {
	userRepo  db.UserRepository   // Repository for user data access
	jwtSecret string              // Secret key for signing JWT tokens
	jwtExpiry int                 // Token expiration time in seconds
	validator *validator.Validate // Validator for request validation
}

// NewAuthService creates a new instance of AuthService with the provided dependencies.
//
// Parameters:
//   - userRepo: Repository for user data access operations
//   - jwtSecret: Secret key for signing JWT tokens
//   - jwtExpiry: Token expiration time in seconds
//
// Returns:
//   - *AuthService: Configured authentication service
func NewAuthService(userRepo db.UserRepository, jwtSecret string, jwtExpiry int) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
		validator: validator.New(),
	}
}

// Signup handles user registration by validating input, hashing the password,
// and creating a new user in the database.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - req: Signup request containing user information
//
// Returns:
//   - *models.User: Created user object (without password hash)
//   - error: Any error that occurred during the signup process
func (s *AuthService) Signup(ctx context.Context, req SignupRequest) (*models.User, error) {
	// Validate the request using struct tags
	if err := s.validator.Struct(req); err != nil {
		return nil, err
	}

	// Ensure at least one credential is provided (email, phone, or username)
	if req.Email == "" && req.Phone == "" && req.Username == "" {
		return nil, errors.New("at least one of email, phone or username is required")
	}

	// Hash the password using bcrypt for secure storage
	// bcrypt automatically handles salt generation and is resistant to rainbow table attacks
	hasedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user object with provided information
	user := &models.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		DisplayName:  req.DisplayName,
		ID:           uuid.New(), // Generate unique UUID for the user
		Email:        req.Email,
		Phone:        req.Phone,
		Username:     req.Username,
		PasswordHash: string(hasedPassword), // Store hashed password, never plain text
		Gender:       req.Gender,
	}

	// Persist the user to the database
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, err
}

// Login handles user authentication by validating credentials and generating a JWT token.
// It supports login with email, phone, or username, and verifies the password hash.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - req: Login request containing user credentials
//
// Returns:
//   - string: JWT token for authenticated requests
//   - error: Any error that occurred during the login process
func (s *AuthService) Login(ctx context.Context, req LoginRequest) (string, error) {
	// Validate the request using struct tags
	if err := s.validator.Struct(req); err != nil {
		return "", err
	}

	// Ensure at least one credential is provided (email, phone, or username)
	if req.Email == "" && req.Phone == "" && req.Username == "" {
		return "", errors.New("at least one of email, phone or username is required")
	}

	// Find user by provided credentials
	user, err := s.userRepo.FindByCredentials(ctx, req.Email, req.Phone, req.Username)
	if err != nil || user == nil {
		return "", errors.New("invalid username")
	}

	// Verify password by comparing with stored hash
	// bcrypt.CompareHashAndPassword handles the comparison securely
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return "", errors.New("invalid password")
	}

	// Generate JWT token with user information and expiration
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID.String(),                                                // Include user ID in token claims
		"exp":     time.Now().Add(time.Second * time.Duration(s.jwtExpiry)).Unix(), // Set expiration time
	})

	// Sign the token with the secret key
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
