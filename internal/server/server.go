package server

import (
	"github.com/gin-gonic/gin"
	"github.com/self-learning-organization-v2/identity-service/internal/auth"
	"github.com/self-learning-organization-v2/identity-service/internal/config"
	"github.com/self-learning-organization-v2/identity-service/internal/db"
	"gorm.io/gorm"
)

type Server struct {
	router *gin.Engine
	cfg    *config.Config
	db     *gorm.DB
}

func New(cfg *config.Config, gdb *gorm.DB) *Server {
	r := gin.Default()

	// Setup Repos & Services
	userRepo := db.NewUserRepository(gdb)
	authService := auth.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.Expiry)

	// Setup Routes
	v1 := r.Group("/v1")
	{
		authHandler := auth.NewHandler(authService)
		v1.POST("/auth/signup", authHandler.Signup)
		v1.POST("/auth/login", authHandler.Login)
	}

	return &Server{
		router: r,
		cfg:    cfg,
		db:     gdb,
	}
}

func (s *Server) Run() error {
	return s.router.Run() // default ":8080"
}
