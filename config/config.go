package config

import (
	"os"
)

// Config holds application configuration
type Config struct {
	Server   ServerConfig
	LiveKit  LiveKitConfig
	Security SecurityConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port      string
	HTTPSPort string
}

// LiveKitConfig holds LiveKit-related configuration
type LiveKitConfig struct {
	APIKey    string
	APISecret string
	URL       string
}

// SecurityConfig holds security-related configuration
type SecurityConfig struct {
	CertFile string
	KeyFile  string
}

// DefaultConfig returns default configuration values
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:      "8080",
			HTTPSPort: "8443",
		},
		LiveKit: LiveKitConfig{
			APIKey:    "",
			APISecret: "",
			URL:       "",
		},
		Security: SecurityConfig{
			CertFile: "server.crt",
			KeyFile:  "server.key",
		},
	}
}

// LoadFromEnv loads configuration from environment variables
func (c *Config) LoadFromEnv() {
	// Server config
	if port := os.Getenv("PORT"); port != "" {
		c.Server.Port = port
	}

	// LiveKit config
	if apiKey := os.Getenv("LIVEKIT_API_KEY"); apiKey != "" {
		c.LiveKit.APIKey = apiKey
	}
	if apiSecret := os.Getenv("LIVEKIT_API_SECRET"); apiSecret != "" {
		c.LiveKit.APISecret = apiSecret
	}
	if url := os.Getenv("LIVEKIT_URL"); url != "" {
		c.LiveKit.URL = url
	}

}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.LiveKit.APIKey == "" {
		return &ConfigError{Field: "LIVEKIT_API_KEY", Message: "API key is required"}
	}
	if c.LiveKit.APISecret == "" {
		return &ConfigError{Field: "LIVEKIT_API_SECRET", Message: "API secret is required"}
	}
	if c.LiveKit.URL == "" {
		return &ConfigError{Field: "LIVEKIT_URL", Message: "LiveKit URL is required"}
	}
	return nil
}

// ConfigError represents a configuration validation error
type ConfigError struct {
	Field   string
	Message string
}

func (e *ConfigError) Error() string {
	return e.Field + ": " + e.Message
}
