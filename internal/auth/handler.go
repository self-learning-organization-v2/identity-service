package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for authentication endpoints.
// It provides HTTP handlers for user signup and login operations,
// converting HTTP requests to service calls and formatting responses.
type Handler struct {
	service *AuthService // Authentication service for business logic
}

// NewHandler creates a new authentication handler with the provided service dependency.
//
// Parameters:
//   - service: Authentication service for handling business logic
//
// Returns:
//   - *Handler: Configured HTTP handler for authentication endpoints
func NewHandler(service *AuthService) *Handler {
	return &Handler{service: service}
}

// Signup handles HTTP POST requests for user registration.
// It validates the request body, calls the authentication service,
// and returns appropriate HTTP responses.
//
// HTTP Method: POST
// Endpoint: /v1/auth/signup
// Content-Type: application/json
//
// Request Body: SignupRequest
// Response: JSON with user_id on success, error message on failure
func (h *Handler) Signup(c *gin.Context) {
	var req SignupRequest

	// Parse and validate the JSON request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call the authentication service to handle user registration
	user, err := h.service.Signup(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Return success response with the created user's ID
	c.JSON(http.StatusOK, gin.H{"user_id": user.ID})
}

// Login handles HTTP POST requests for user authentication.
// It validates the request body, calls the authentication service,
// and returns a JWT token upon successful authentication.
//
// HTTP Method: POST
// Endpoint: /v1/auth/login
// Content-Type: application/json
//
// Request Body: LoginRequest
// Response: JSON with JWT token on success, error message on failure
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest

	// Parse and validate the JSON request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call the authentication service to handle user login
	token, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Return success response with the JWT token
	c.JSON(http.StatusOK, AuthResponse{Token: token})
}
