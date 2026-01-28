package config

// ServiceSpec represents the complete service specification
type ServiceSpec struct {
	Version       string                 `yaml:"version"`
	Service       ServiceConfig          `yaml:"service"`
	Runtime       RuntimeConfig          `yaml:"runtime"`
	Telemetry     TelemetryConfig        `yaml:"telemetry"`
	Env           []EnvVar               `yaml:"env"`
	Auth          AuthConfig             `yaml:"auth"`
	Errors        map[string]ErrorDef    `yaml:"errors"`
	RateLimits    map[string]RateLimit   `yaml:"rate_limits"`
	Types         map[string]TypeDef     `yaml:"types"`
	Routes        []Route                `yaml:"routes"`
	Repositories  map[string]Repository  `yaml:"repositories"`
	Services      map[string]ServiceDef  `yaml:"services"`
	Dependencies  []Dependency           `yaml:"dependencies"`
	Clients       map[string]ClientGen   `yaml:"clients"`
}

type ServiceConfig struct {
	Name        string `yaml:"name"`
	Module      string `yaml:"module"`
	Description string `yaml:"description"`
	Port        int    `yaml:"port"`
}

type RuntimeConfig struct {
	Language  string     `yaml:"language"`
	GoVersion string     `yaml:"go_version"`
	HTTP      HTTPConfig `yaml:"http"`
}

type HTTPConfig struct {
	Framework  string `yaml:"framework"`
	BasePath   string `yaml:"base_path"`
	TimeoutMs  int    `yaml:"timeout_ms"`
}

type TelemetryConfig struct {
	Logging LoggingConfig `yaml:"logging"`
	Tracing TracingConfig `yaml:"tracing"`
	Metrics MetricsConfig `yaml:"metrics"`
}

type LoggingConfig struct {
	Provider string `yaml:"provider"`
	Level    string `yaml:"level"`
}

type TracingConfig struct {
	Provider    string `yaml:"provider"`
	Exporter    string `yaml:"exporter"`
	ServiceName string `yaml:"service_name"`
}

type MetricsConfig struct {
	Provider string `yaml:"provider"`
	Path     string `yaml:"path"`
}

type EnvVar struct {
	Name      string `yaml:"name"`
	Type      string `yaml:"type"`
	Required  bool   `yaml:"required"`
	Sensitive bool   `yaml:"sensitive"`
}

type AuthConfig struct {
	CallerContext CallerContextConfig    `yaml:"caller_context"`
	Strategies    map[string]AuthStrategy `yaml:"strategies"`
}

type CallerContextConfig struct {
	Fields map[string]string `yaml:"fields"`
}

type AuthStrategy struct {
	Type            string            `yaml:"type"`
	Header          string            `yaml:"header"`
	Scheme          string            `yaml:"scheme"`
	Issuer          string            `yaml:"issuer"`
	Claims          map[string]string `yaml:"claims"`
	SignatureHeader string            `yaml:"signature_header"`
	IdentityHeader  string            `yaml:"identity_header"`
	KeyEnv          string            `yaml:"key_env"`
}

type ErrorDef struct {
	Status    int  `yaml:"status"`
	Retryable bool `yaml:"retryable"`
}

type RateLimit struct {
	RequestsPerMinute int `yaml:"requests_per_minute"`
}

type TypeDef struct {
	Fields map[string]string `yaml:"fields"`
}

type Route struct {
	Name      string            `yaml:"name"`
	Method    string            `yaml:"method"`
	Path      string            `yaml:"path"`
	Auth      RouteAuth         `yaml:"auth"`
	RateLimit string            `yaml:"rate_limit"`
	Params    RouteParams       `yaml:"params"`
	Body      RouteBody         `yaml:"body"`
	Response  RouteResponse     `yaml:"response"`
	Errors    []string          `yaml:"errors"`
}

type RouteAuth struct {
	Allow map[string]AuthRequirement `yaml:"allow"`
}

type AuthRequirement struct {
	Required bool     `yaml:"required"`
	Scopes   []string `yaml:"scopes"`
	Services []string `yaml:"services"`
}

type RouteParams struct {
	Path  map[string]string `yaml:"path"`
	Query map[string]string `yaml:"query"`
}

type RouteBody struct {
	Type string `yaml:"type"`
}

type RouteResponse struct {
	Status int    `yaml:"status"`
	Type   string `yaml:"type"`
}

type Repository struct {
	Kind    string           `yaml:"kind"`
	Methods []RepositoryMethod `yaml:"methods"`
}

type RepositoryMethod struct {
	Name   string      `yaml:"name"`
	Input  interface{} `yaml:"input"`
	Output string      `yaml:"output"`
}

type ServiceDef struct {
	Uses    []string        `yaml:"uses"`
	Methods []ServiceMethod `yaml:"methods"`
}

type ServiceMethod struct {
	Name   string      `yaml:"name"`
	Input  interface{} `yaml:"input"`
	Output string      `yaml:"output"`
}

type Dependency struct {
	Service    string           `yaml:"service"`
	Client     string           `yaml:"client"`
	Auth       string           `yaml:"auth"`
	BaseURLEnv string           `yaml:"base_url_env"`
	TimeoutMs  int              `yaml:"timeout_ms"`
	Methods    []DependencyMethod `yaml:"methods"`
}

type DependencyMethod struct {
	Name     string            `yaml:"name"`
	Method   string            `yaml:"method"`
	Path     string            `yaml:"path"`
	Params   RouteParams       `yaml:"params"`
	Response DependencyResponse `yaml:"response"`
}

type DependencyResponse struct {
	Type string `yaml:"type"`
}

type ClientGen struct {
	Language string `yaml:"language"`
	Output   string `yaml:"output"`
	Style    string `yaml:"style"`
}
