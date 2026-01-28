package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"mgen/config"
)

type Generator struct {
	spec                 *config.ServiceSpec
	outputDir            string   // base output (e.g. "microservices" or "./generated")
	serviceOutputDir     string   // where service code goes (outputDir or outputDir/serviceName)
	observabilityOutputDir string // where observability configs go (empty or outputDir/observability)
	sharedLibsOutputDir  string  // where shared libraries go (empty or outputDir/shared-libs)
	layout               string   // "flat" or "microservices"
	useSharedLibs        bool     // whether to generate/use shared libraries
	sharedLibsModule     string   // Go module path for shared libraries
	funcMap              template.FuncMap
}

func New(spec *config.ServiceSpec, outputDir string, layout string, useSharedLibs bool, sharedLibsModule string) *Generator {
	if layout == "" {
		layout = "flat"
	}
	serviceOut := outputDir
	observabilityOut := ""
	sharedLibsOut := ""
	if layout == "microservices" {
		serviceOut = filepath.Join(outputDir, spec.Service.Name)
		observabilityOut = filepath.Join(outputDir, "observability")
		if useSharedLibs {
			sharedLibsOut = filepath.Join(outputDir, "shared-libs")
		}
	} else if useSharedLibs {
		sharedLibsOut = filepath.Join(outputDir, "shared-libs")
	}
	g := &Generator{
		spec:                 spec,
		outputDir:            outputDir,
		serviceOutputDir:     serviceOut,
		observabilityOutputDir: observabilityOut,
		sharedLibsOutputDir:   sharedLibsOut,
		layout:               layout,
		useSharedLibs:        useSharedLibs,
		sharedLibsModule:     sharedLibsModule,
	}

	g.funcMap = template.FuncMap{
		"toLower":        strings.ToLower,
		"toUpper":        strings.ToUpper,
		"toTitle":        strings.Title,
		"toCamel":        toCamelCase,
		"toSnake":        toSnakeCase,
		"trimPrefix":     strings.TrimPrefix,
		"trimSuffix":     strings.TrimSuffix,
		"contains":       strings.Contains,
		"join":           strings.Join,
		"split":          strings.Split,
		"replace":        strings.ReplaceAll,
		"replaceHyphens": func(s string) string { return strings.ReplaceAll(s, "-", "_") },
		"goType":         g.goType,
		"mongoType":      g.mongoType,
		"validationTag":  g.validationTag,
		"routeParams":    g.extractRouteParams,
	}

	return g
}

func (g *Generator) Generate() error {
	// Create output directory structure
	if err := g.createDirectories(); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	// Generate all components
	generators := []struct {
		name string
		fn   func() error
	}{
		{"config", g.generateConfig},
		{"types", g.generateTypes},
		{"errors", g.generateErrors},
		{"middleware", g.generateMiddleware},
		{"telemetry", g.generateTelemetry},
		{"go-mod", g.generateGoMod},
		{"repositories", g.generateRepositories},
		{"services", g.generateServices},
		{"handlers", g.generateHandlers},
		{"clients", g.generateClients},
		{"server", g.generateServer},
		{"main", g.generateMain},
		{"dockerfile", g.generateDockerfile},
		{"docker-compose", g.generateDockerCompose},
		{"dockerignore", g.generateDockerIgnore},
		{"air-config", g.generateAirConfig},
		{"env-template", g.generateEnvTemplate},
		{"observability-compose", g.generateObservabilityCompose},
		{"microservices-readme", g.generateMicroservicesReadme},
		{"shared-libs", g.generateSharedLibs},
		{"prometheus-config", g.generatePrometheusConfig},
		{"tempo-config", g.generateTempoConfig},
		{"promtail-config", g.generatePromtailConfig},
		{"grafana-datasources", g.generateGrafanaDatasources},
	}

	for _, gen := range generators {
		fmt.Printf("Generating %s...\n", gen.name)
		if err := gen.fn(); err != nil {
			return fmt.Errorf("failed to generate %s: %w", gen.name, err)
		}
	}

	return nil
}

func (g *Generator) createDirectories() error {
	base := g.serviceOutputDir
	dirs := []string{
		"cmd/server",
		"internal/config",
		"internal/types",
		"internal/errors",
		"internal/middleware",
		"internal/telemetry",
		"internal/repository",
		"internal/service",
		"internal/handler",
		"internal/client",
		"internal/server",
		"api",
	}
	for _, dir := range dirs {
		path := filepath.Join(base, dir)
		if err := os.MkdirAll(path, 0755); err != nil {
			return err
		}
	}
	if g.layout == "microservices" {
		if err := os.MkdirAll(filepath.Join(g.observabilityOutputDir, "grafana"), 0755); err != nil {
			return err
		}
	}
	if g.useSharedLibs && g.sharedLibsOutputDir != "" {
		sharedDirs := []string{
			"middleware",
			"telemetry",
			"errors",
			"types",
		}
		for _, dir := range sharedDirs {
			if err := os.MkdirAll(filepath.Join(g.sharedLibsOutputDir, dir), 0755); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeFile writes to the service output directory.
func (g *Generator) writeFile(path string, content string) error {
	fullPath := filepath.Join(g.serviceOutputDir, path)
	return os.WriteFile(fullPath, []byte(content), 0644)
}

// writeObservabilityFile writes to the observability output directory (microservices layout only).
func (g *Generator) writeObservabilityFile(path string, content string) error {
	if g.observabilityOutputDir == "" {
		return g.writeFile(path, content)
	}
	fullPath := filepath.Join(g.observabilityOutputDir, path)
	return os.WriteFile(fullPath, []byte(content), 0644)
}

// writeBaseFile writes to the base output directory (e.g. microservices/README.md).
func (g *Generator) writeBaseFile(path string, content string) error {
	fullPath := filepath.Join(g.outputDir, path)
	return os.WriteFile(fullPath, []byte(content), 0644)
}

// writeSharedLibsFile writes to the shared libraries output directory.
func (g *Generator) writeSharedLibsFile(path string, content string) error {
	if g.sharedLibsOutputDir == "" {
		return fmt.Errorf("shared libraries not enabled")
	}
	fullPath := filepath.Join(g.sharedLibsOutputDir, path)
	return os.WriteFile(fullPath, []byte(content), 0644)
}

func (g *Generator) executeTemplate(tmpl string, data interface{}) (string, error) {
	t, err := template.New("gen").Funcs(g.funcMap).Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// Helper functions
func toCamelCase(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	words := strings.Fields(s)
	for i := 0; i < len(words); i++ {
		if i == 0 {
			words[i] = strings.ToLower(words[i])
		} else {
			words[i] = strings.Title(words[i])
		}
	}
	return strings.Join(words, "")
}

func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

func (g *Generator) goType(fieldType string) string {
	parts := strings.Split(fieldType, "|")
	baseType := parts[0]

	typeMap := map[string]string{
		"string":   "string",
		"int":      "int",
		"int64":    "int64",
		"float":    "float64",
		"bool":     "bool",
		"uuid":     "string",
		"time":     "time.Time",
		"email":    "string",
		"string[]": "[]string",
	}

	if strings.HasPrefix(baseType, "enum(") {
		return "string"
	}

	if goType, ok := typeMap[baseType]; ok {
		return goType
	}

	return baseType
}

func (g *Generator) mongoType(goType string) string {
	typeMap := map[string]string{
		"string":    "string",
		"int":       "int",
		"int64":     "int64",
		"float64":   "float64",
		"bool":      "bool",
		"time.Time": "primitive.DateTime",
		"[]string":  "[]string",
	}

	if mongoType, ok := typeMap[goType]; ok {
		return mongoType
	}

	return goType
}

func (g *Generator) validationTag(fieldType string) string {
	parts := strings.Split(fieldType, "|")
	var validations []string

	for _, part := range parts {
		switch {
		case part == "required":
			validations = append(validations, "required")
		case part == "optional":
			continue
		case part == "email":
			validations = append(validations, "email")
		case strings.HasPrefix(part, "min="):
			validations = append(validations, part)
		case strings.HasPrefix(part, "max="):
			validations = append(validations, part)
		}
	}

	if len(validations) == 0 {
		return ""
	}

	return fmt.Sprintf(`validate:"%s"`, strings.Join(validations, ","))
}

func (g *Generator) extractRouteParams(path string) []string {
	var params []string
	parts := strings.Split(path, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			param := strings.TrimPrefix(strings.TrimSuffix(part, "}"), "{")
			params = append(params, param)
		}
	}
	return params
}
