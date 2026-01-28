package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Parse reads and parses a multi-document YAML service specification file
func Parse(filename string) (*ServiceSpec, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return ParseBytes(data)
}

// ParseBytes parses a multi-document YAML byte array
func ParseBytes(data []byte) (*ServiceSpec, error) {
	spec := &ServiceSpec{
		Errors:       make(map[string]ErrorDef),
		RateLimits:   make(map[string]RateLimit),
		Types:        make(map[string]TypeDef),
		Repositories: make(map[string]Repository),
		Services:     make(map[string]ServiceDef),
		Clients:      make(map[string]ClientGen),
	}

	// Split by document separator
	documents := strings.Split(string(data), "\n---\n")

	for _, doc := range documents {
		doc = strings.TrimSpace(doc)
		if doc == "" || doc == "---" {
			continue
		}

		// Try to parse each document and merge into spec
		var temp map[string]interface{}
		if err := yaml.Unmarshal([]byte(doc), &temp); err != nil {
			return nil, fmt.Errorf("failed to parse document: %w", err)
		}

		// Merge the document into the spec based on its keys
		docBytes := []byte(doc)
		
		if _, ok := temp["service"]; ok {
			var partial struct {
				Version string        `yaml:"version"`
				Service ServiceConfig `yaml:"service"`
				Runtime RuntimeConfig `yaml:"runtime"`
			}
			if err := yaml.Unmarshal(docBytes, &partial); err == nil {
				spec.Version = partial.Version
				spec.Service = partial.Service
				spec.Runtime = partial.Runtime
			}
		}

		if _, ok := temp["telemetry"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Telemetry *TelemetryConfig `yaml:"telemetry"`
			}{&spec.Telemetry}); err != nil {
				return nil, fmt.Errorf("failed to parse telemetry: %w", err)
			}
		}

		if _, ok := temp["env"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Env *[]EnvVar `yaml:"env"`
			}{&spec.Env}); err != nil {
				return nil, fmt.Errorf("failed to parse env: %w", err)
			}
		}

		if _, ok := temp["auth"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Auth *AuthConfig `yaml:"auth"`
			}{&spec.Auth}); err != nil {
				return nil, fmt.Errorf("failed to parse auth: %w", err)
			}
		}

		if _, ok := temp["errors"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Errors map[string]ErrorDef `yaml:"errors"`
			}{spec.Errors}); err != nil {
				return nil, fmt.Errorf("failed to parse errors: %w", err)
			}
		}

		if _, ok := temp["rate_limits"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				RateLimits map[string]RateLimit `yaml:"rate_limits"`
			}{spec.RateLimits}); err != nil {
				return nil, fmt.Errorf("failed to parse rate_limits: %w", err)
			}
		}

		if _, ok := temp["types"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Types map[string]TypeDef `yaml:"types"`
			}{spec.Types}); err != nil {
				return nil, fmt.Errorf("failed to parse types: %w", err)
			}
		}

		if _, ok := temp["routes"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Routes *[]Route `yaml:"routes"`
			}{&spec.Routes}); err != nil {
				return nil, fmt.Errorf("failed to parse routes: %w", err)
			}
		}

		if _, ok := temp["repositories"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Repositories map[string]Repository `yaml:"repositories"`
			}{spec.Repositories}); err != nil {
				return nil, fmt.Errorf("failed to parse repositories: %w", err)
			}
		}

		if _, ok := temp["services"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Services map[string]ServiceDef `yaml:"services"`
			}{spec.Services}); err != nil {
				return nil, fmt.Errorf("failed to parse services: %w", err)
			}
		}

		if _, ok := temp["dependencies"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Dependencies *[]Dependency `yaml:"dependencies"`
			}{&spec.Dependencies}); err != nil {
				return nil, fmt.Errorf("failed to parse dependencies: %w", err)
			}
		}

		if _, ok := temp["clients"]; ok {
			if err := yaml.Unmarshal(docBytes, &struct {
				Clients map[string]ClientGen `yaml:"clients"`
			}{spec.Clients}); err != nil {
				return nil, fmt.Errorf("failed to parse clients: %w", err)
			}
		}
	}

	return spec, nil
}
