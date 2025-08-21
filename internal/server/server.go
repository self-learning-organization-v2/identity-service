package server

import (
	"github.com/gin-gonic/gin"
	"github.com/self-learning-organization-v2/identity-service/internal/auth"
	"github.com/self-learning-organization-v2/identity-service/internal/config"
	"github.com/self-learning-organization-v2/identity-service/internal/db"
	"gorm.io/gorm"
)

// Server represents the HTTP server instance with all its dependencies.
// It encapsulates the router, configuration, and database connection.
type Server struct {
	router *gin.Engine    // Gin router for handling HTTP requests
	cfg    *config.Config // Application configuration
	db     *gorm.DB       // Database connection
}

// New creates and configures a new Server instance.
// It sets up the dependency injection chain, initializes repositories and services,
// and configures all the HTTP routes for the authentication endpoints.
//
// Parameters:
//   - cfg: Application configuration containing JWT settings and other configs
//   - gdb: Database connection for data persistence
//
// Returns:
//   - *Server: Configured server instance ready to handle requests
func New(cfg *config.Config, gdb *gorm.DB) *Server {
	// Initialize Gin router with default middleware (logger, recovery)
	r := gin.Default()

	// Setup dependency injection chain:
	// Repository -> Service -> Handler
	userRepo := db.NewUserRepository(gdb)
	authService := auth.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.Expiry)

	// Setup API routes with versioning (v1)
	// All authentication endpoints are grouped under /v1
	v1 := r.Group("/v1")
	{
		// Create authentication handler with the service dependency
		authHandler := auth.NewHandler(authService)

		// Register authentication endpoints:
		// POST /v1/auth/signup - User registration
		// POST /v1/auth/login - User authentication
		v1.POST("/auth/signup", authHandler.Signup)
		v1.POST("/auth/login", authHandler.Login)
	}

	return &Server{
		router: r,
		cfg:    cfg,
		db:     gdb,
	}
}

// Run starts the HTTP server and begins listening for incoming requests.
// The server will run on the port specified in the configuration (default: 8080).
//
// Returns:
//   - error: Any error that occurs during server startup or operation
func (s *Server) Run() error {
	return s.router.Run() // default ":8080"
}
