package config

import (
	"github.com/spf13/viper"
)

// Config represents the application configuration structure.
// It contains all the necessary settings for database, JWT, and other services.
type Config struct {
	// Database configuration for PostgreSQL connection
	Database struct {
		URL string // PostgreSQL connection string
	}
	// JWT configuration for token generation and validation
	JWT struct {
		Secret string // Secret key for signing JWT tokens
		Expiry int    // Token expiration time in seconds
	}
}

// LoadConfig reads configuration from a YAML file and unmarshals it into a Config struct.
// It uses Viper for configuration management which supports multiple formats and sources.
//
// Parameters:
//   - path: File path to the configuration file (e.g., "configs/config.yaml")
//
// Returns:
//   - *Config: Pointer to the loaded configuration
//   - error: Any error that occurred during loading or parsing
func LoadConfig(path string) (*Config, error) {
	// Set the configuration file path
	viper.SetConfigFile(path)

	// Read the configuration file
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	// Unmarshal the configuration into the Config struct
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
