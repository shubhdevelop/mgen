package generator

func (g *Generator) generateConfig() error {
	tmpl := `package config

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
{{range .Env}}
	{{.Name | toCamel | toTitle}} string
{{end}}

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
		ServiceName: "{{.Service.Name}}",
		ServicePort: {{.Service.Port}},
		LogLevel:    "{{.Telemetry.Logging.Level}}",
		TracingEnabled: true,
		MetricsPath: "{{.Telemetry.Metrics.Path}}",
	}

	// Load environment variables
{{range .Env}}
	{{if .Required}}
	if cfg.{{.Name | toCamel | toTitle}} = os.Getenv("{{.Name}}"); cfg.{{.Name | toCamel | toTitle}} == "" {
		return nil, fmt.Errorf("required environment variable {{.Name}} is not set")
	}
	{{else}}
	cfg.{{.Name | toCamel | toTitle}} = os.Getenv("{{.Name}}")
	{{end}}
{{end}}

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
`

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/config/config.go", content)
}
