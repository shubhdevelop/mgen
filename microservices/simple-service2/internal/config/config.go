package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	ServiceName string
	ServicePort int
	
	// Environment variables

	DatabaseURL string

	JwtPUBLICKEY string

	ServiceAUTHSECRET string

	BillingSERVICEBASEURL string


	// Telemetry
	LogLevel      string
	TracingEnabled bool
	MetricsPath    string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if file doesn't exist)
	_ = godotenv.Load()

	cfg := &Config{
		ServiceName: "simple-service2",
		ServicePort: 8081,
		LogLevel:    "info",
		TracingEnabled: true,
		MetricsPath: "/metrics",
	}

	// Load environment variables

	
	if cfg.DatabaseURL = os.Getenv("DATABASE_URL"); cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("required environment variable DATABASE_URL is not set")
	}
	

	
	if cfg.JwtPUBLICKEY = os.Getenv("JWT_PUBLIC_KEY"); cfg.JwtPUBLICKEY == "" {
		return nil, fmt.Errorf("required environment variable JWT_PUBLIC_KEY is not set")
	}
	

	
	if cfg.ServiceAUTHSECRET = os.Getenv("SERVICE_AUTH_SECRET"); cfg.ServiceAUTHSECRET == "" {
		return nil, fmt.Errorf("required environment variable SERVICE_AUTH_SECRET is not set")
	}
	

	
	if cfg.BillingSERVICEBASEURL = os.Getenv("BILLING_SERVICE_BASE_URL"); cfg.BillingSERVICEBASEURL == "" {
		return nil, fmt.Errorf("required environment variable BILLING_SERVICE_BASE_URL is not set")
	}
	


	// Override from environment if present
	if port := os.Getenv("PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.ServicePort = p
		}
	}

	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		cfg.LogLevel = logLevel
	}

	return cfg, nil
}
