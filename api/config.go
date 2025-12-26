package api

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mystery-singer/sui-walrus-seal-0g-signer/core"
)

// Config holds server configuration
type Config struct {
	Port            int
	KeystorePath    string
	KeystorePassword string
	EncryptKeys     bool
	LogLevel        core.LogLevel
	StructuredLogging bool
	CORSOrigin      string
	APIKey          string
	RateLimitRPS    float64
	RateLimitBurst  int
	MaxBodyBytes    int64
}

// ValidateConfig validates the configuration
func ValidateConfig(cfg *Config) error {
	if cfg.Port <= 0 || cfg.Port > 65535 {
		return fmt.Errorf("invalid port: %d (must be 1-65535)", cfg.Port)
	}
	if cfg.KeystorePath == "" {
		return fmt.Errorf("keystore path is required")
	}
	if cfg.KeystorePassword == "" {
		return fmt.Errorf("keystore password is required")
	}
	if cfg.MaxBodyBytes <= 0 {
		return fmt.Errorf("max body bytes must be positive")
	}
	return nil
}

// LoadConfig loads configuration from environment variables and flags
func LoadConfig(port int, keystorePath, keystorePassword string, encryptKeys bool) (*Config, error) {
	cfg := &Config{
		Port:             port,
		KeystorePath:    keystorePath,
		KeystorePassword: keystorePassword,
		EncryptKeys:     encryptKeys,
	}

	// Log level
	logLevelStr := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	switch logLevelStr {
	case "debug":
		cfg.LogLevel = core.LogLevelDebug
	case "warn":
		cfg.LogLevel = core.LogLevelWarn
	case "error":
		cfg.LogLevel = core.LogLevelError
	default:
		cfg.LogLevel = core.LogLevelInfo
	}

	// Structured logging
	cfg.StructuredLogging = os.Getenv("STRUCTURED_LOGGING") == "true"

	// CORS origin
	cfg.CORSOrigin = strings.TrimSpace(os.Getenv("CORS_ORIGIN"))

	// API key
	cfg.APIKey = strings.TrimSpace(os.Getenv("API_KEY"))

	// Rate limiting
	if rpsStr := strings.TrimSpace(os.Getenv("RATE_LIMIT_RPS")); rpsStr != "" {
		if rps, err := strconv.ParseFloat(rpsStr, 64); err == nil && rps > 0 {
			cfg.RateLimitRPS = rps
		}
	}
	if burstStr := strings.TrimSpace(os.Getenv("RATE_LIMIT_BURST")); burstStr != "" {
		if burst, err := strconv.Atoi(burstStr); err == nil && burst > 0 {
			cfg.RateLimitBurst = burst
		}
	}

	// Max body bytes
	cfg.MaxBodyBytes = getMaxBodyBytes()

	// Validate configuration
	if err := ValidateConfig(cfg); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

