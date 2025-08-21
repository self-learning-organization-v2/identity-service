package auth

// SignupRequest represents the data structure for user registration requests.
// It includes validation tags for input validation using the validator package.
// Users can register using email, phone, or username (at least one is required).
type SignupRequest struct {
	Email       string `json:"email" validate:"omitempty,email"`                                      // User's email address (optional, must be valid email if provided)
	Phone       string `json:"phone" validate:"omitempty"`                                            // User's phone number (optional)
	Username    string `json:"username" validate:"omitempty,alphanum"`                                // User's username (optional, alphanumeric only)
	Password    string `json:"password" validate:"required,min=8"`                                    // User's password (required, minimum 8 characters)
	FirstName   string `json:"first_name"`                                                            // User's first name
	LastName    string `json:"last_name"`                                                             // User's last name
	DisplayName string `json:"display_name"`                                                          // User's display name
	Gender      string `json:"gender" validate:"omitempty,oneof=male female other prefer_not_to_say"` // User's gender
}

// LoginRequest represents the data structure for user authentication requests.
// Users can login using email, phone, or username (at least one is required).
// The password is always required for authentication.
type LoginRequest struct {
	Email    string `json:"email" validate:"omitempty,email"`       // User's email address (optional, must be valid email if provided)
	Phone    string `json:"phone" validate:"omitempty"`             // User's phone number (optional)
	Username string `json:"username" validate:"omitempty,alphanum"` // User's username (optional, alphanumeric only)
	Password string `json:"password" validate:"required"`           // User's password (required for authentication)
}

// AuthResponse represents the response structure for successful authentication.
// It contains the JWT token that the client should use for subsequent authenticated requests.
type AuthResponse struct {
	Token string `json:"token"` // JWT token for authenticated requests
}
