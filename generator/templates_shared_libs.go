package generator

func (g *Generator) generateSharedLibs() error {
	if !g.useSharedLibs || g.sharedLibsOutputDir == "" {
		return nil
	}

	// Generate go.mod for shared-libs
	if err := g.generateSharedLibsGoMod(); err != nil {
		return err
	}

	// Generate middleware
	if err := g.generateSharedMiddleware(); err != nil {
		return err
	}

	// Generate telemetry
	if err := g.generateSharedTelemetry(); err != nil {
		return err
	}

	// Generate errors
	if err := g.generateSharedErrors(); err != nil {
		return err
	}

	// Generate types (if any shared types needed)
	if err := g.generateSharedTypes(); err != nil {
		return err
	}

	// Generate README
	if err := g.generateSharedLibsReadme(); err != nil {
		return err
	}

	return nil
}

func (g *Generator) generateSharedLibsGoMod() error {
	content := `module ` + g.sharedLibsModule + `

go ` + g.spec.Runtime.GoVersion + `

require (
	github.com/go-chi/chi/v5 v5.0.11
	github.com/golang-jwt/jwt/v5 v5.2.0
	go.mongodb.org/mongo-driver v1.13.1
	go.opentelemetry.io/otel v1.21.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.21.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.21.0
	go.opentelemetry.io/otel/sdk v1.21.0
	go.uber.org/zap v1.26.0
	golang.org/x/time v0.5.0
	github.com/prometheus/client_golang v1.18.0
)
`
	return g.writeSharedLibsFile("go.mod", content)
}

func (g *Generator) generateSharedMiddleware() error {
	// Pass spec plus shared libs module
	data := map[string]interface{}{
		"Service":         g.spec.Service,
		"RateLimits":      g.spec.RateLimits,
		"SharedLibsModule": g.sharedLibsModule,
	}
	content, err := g.executeTemplate(sharedMiddlewareTemplate, data)
	if err != nil {
		return err
	}
	return g.writeSharedLibsFile("middleware/middleware.go", content)
}

func (g *Generator) generateSharedTelemetry() error {
	content, err := g.executeTemplate(sharedTelemetryTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeSharedLibsFile("telemetry/telemetry.go", content)
}

func (g *Generator) generateSharedErrors() error {
	content, err := g.executeTemplate(sharedErrorsTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeSharedLibsFile("errors/errors.go", content)
}

func (g *Generator) generateSharedTypes() error {
	// Shared types - basic common types if needed
	content := `package types

// Shared types across microservices
// Add common types here that are used by multiple services
`
	return g.writeSharedLibsFile("types/types.go", content)
}

func (g *Generator) generateSharedLibsReadme() error {
	content := "# Shared Libraries\n\n" +
		"Common code shared across all microservices.\n\n" +
		"## Structure\n\n" +
		"- **middleware/** - Authentication, rate limiting, logging, tracing middleware\n" +
		"- **telemetry/** - Logging, tracing, and metrics setup\n" +
		"- **errors/** - Common error definitions\n" +
		"- **types/** - Shared types (if any)\n\n" +
		"## Usage\n\n" +
		"Import in your services:\n\n" +
		"```go\n" +
		"import (\n" +
		"\t\"" + g.sharedLibsModule + "/middleware\"\n" +
		"\t\"" + g.sharedLibsModule + "/telemetry\"\n" +
		"\t\"" + g.sharedLibsModule + "/errors\"\n" +
		")\n" +
		"```\n\n" +
		"## Setup\n\n" +
		"1. Initialize the module:\n" +
		"   ```bash\n" +
		"   cd shared-libs\n" +
		"   go mod tidy\n" +
		"   ```\n\n" +
		"2. In each service, add the shared library:\n" +
		"   ```bash\n" +
		"   cd ../<service-name>\n" +
		"   go get " + g.sharedLibsModule + "\n" +
		"   ```\n\n" +
		"## Development\n\n" +
		"When making changes to shared libraries:\n\n" +
		"1. Update code in `shared-libs/`\n" +
		"2. Commit and push to your repository\n" +
		"3. Update services: `go get -u " + g.sharedLibsModule + "@latest`\n" +
		"4. Or use local replace for development:\n" +
		"   ```go\n" +
		"   // In service go.mod\n" +
		"   replace " + g.sharedLibsModule + " => ../shared-libs\n" +
		"   ```\n"
	return g.writeSharedLibsFile("README.md", content)
}

// Shared library templates - adapted from service templates
const sharedMiddlewareTemplate = `package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/time/rate"

	"{{.SharedLibsModule}}/telemetry"
)

type contextKey string

const (
	CallerContextKey contextKey = "caller_context"
)

// CallerContext represents the authenticated caller
type CallerContext struct {
	Type   string
	ID     string
	Scopes []string
}

// Middleware holds middleware dependencies
type Middleware struct {
	logger     *zap.Logger
	tracer     trace.Tracer
	jwtSecret  []byte
	hmacSecret []byte
	rateLimiters map[string]*rate.Limiter
}

// New creates a new middleware instance
func New(logger *zap.Logger, tracer trace.Tracer, jwtSecret, hmacSecret string, rateLimits map[string]int) *Middleware {
	limiters := make(map[string]*rate.Limiter)
	if rateLimits != nil {
		for name, rpm := range rateLimits {
			limiters[name] = rate.NewLimiter(rate.Limit(rpm/60.0), rpm)
		}
	}
	
	return &Middleware{
		logger:     logger,
		tracer:     tracer,
		jwtSecret:  []byte(jwtSecret),
		hmacSecret: []byte(hmacSecret),
		rateLimiters: limiters,
	}
}

// Logging middleware logs HTTP requests
func (m *Middleware) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		telemetry.InFlightInc()
		defer telemetry.InFlightDec()

		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		duration := time.Since(start)
		
		m.logger.Info("http_request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", ww.Status()),
			zap.Duration("duration", duration),
			zap.String("remote_addr", r.RemoteAddr),
		)

		telemetry.RecordHTTPMetrics(r.Method, r.URL.Path, ww.Status(), duration)
	})
}

// Tracing middleware adds distributed tracing
func (m *Middleware) Tracing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ctx, span := m.tracer.Start(ctx, fmt.Sprintf("%s %s", r.Method, r.URL.Path))
		defer span.End()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RateLimit middleware enforces rate limiting
func (m *Middleware) RateLimit(limiterName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			limiter, ok := m.rateLimiters[limiterName]
			if !ok || limiter.Allow() {
				next.ServeHTTP(w, r)
				return
			}

			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		})
	}
}

// JWTAuth validates JWT tokens
func (m *Middleware) JWTAuth(requiredScopes []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing authorization header", http.StatusUnauthorized)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return m.jwtSecret, nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "Invalid token claims", http.StatusUnauthorized)
				return
			}

			userID, _ := claims["user_id"].(string)
			scopesInterface, _ := claims["scopes"].([]interface{})
			var scopes []string
			for _, s := range scopesInterface {
				if scope, ok := s.(string); ok {
					scopes = append(scopes, scope)
				}
			}

			if len(requiredScopes) > 0 && !hasRequiredScopes(scopes, requiredScopes) {
				http.Error(w, "Insufficient permissions", http.StatusForbidden)
				return
			}

			ctx := context.WithValue(r.Context(), CallerContextKey, &CallerContext{
				Type:   "public",
				ID:     userID,
				Scopes: scopes,
			})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// HMACAuth validates HMAC signatures for service-to-service auth
func (m *Middleware) HMACAuth(allowedServices []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			signature := r.Header.Get("X-Service-Signature")
			serviceName := r.Header.Get("X-Service-Name")

			if signature == "" || serviceName == "" {
				http.Error(w, "Missing service authentication headers", http.StatusUnauthorized)
				return
			}

			if len(allowedServices) > 0 && !contains(allowedServices, serviceName) {
				http.Error(w, "Service not authorized", http.StatusForbidden)
				return
			}

			payload := fmt.Sprintf("%s:%s:%s", r.Method, r.URL.Path, serviceName)
			expectedMAC := computeHMAC(payload, m.hmacSecret)

			if !hmac.Equal([]byte(signature), []byte(expectedMAC)) {
				http.Error(w, "Invalid signature", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), CallerContextKey, &CallerContext{
				Type:   "service",
				ID:     serviceName,
				Scopes: []string{},
			})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RateLimitByCaller applies rate limiting based on the caller type from context
// It checks if the caller is "service" (inter-service) or "public" (JWT) and applies the appropriate limit
func (m *Middleware) RateLimitByCaller(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get caller context to determine rate limiter
		caller, ok := GetCallerContext(r.Context())
		
		var limiterName string
		if ok && caller.Type == "service" {
			// Inter-service calls use service rate limiter
			limiterName = "service"
		} else {
			// Public calls (JWT) or unauthenticated use public rate limiter
			limiterName = "public"
		}

		limiter, ok := m.rateLimiters[limiterName]
		if !ok || limiter.Allow() {
			next.ServeHTTP(w, r)
			return
		}

		http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
	})
}

// Auth handles both HMAC (inter-service) and JWT (public) authentication
// It tries HMAC first, then falls back to JWT if HMAC is not present
func (m *Middleware) Auth(requiredScopes []string, allowedServices []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Try HMAC authentication first (for inter-service calls)
			signature := r.Header.Get("X-Service-Signature")
			serviceName := r.Header.Get("X-Service-Name")
			
			if signature != "" && serviceName != "" {
				// Check if service is allowed
				if len(allowedServices) > 0 && !contains(allowedServices, serviceName) {
					http.Error(w, "Service not authorized", http.StatusForbidden)
					return
				}

				// Verify HMAC signature
				payload := fmt.Sprintf("%s:%s:%s", r.Method, r.URL.Path, serviceName)
				expectedMAC := computeHMAC(payload, m.hmacSecret)

				if hmac.Equal([]byte(signature), []byte(expectedMAC)) {
					// HMAC authentication successful
					ctx := context.WithValue(r.Context(), CallerContextKey, &CallerContext{
						Type:   "service",
						ID:     serviceName,
						Scopes: []string{},
					})
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
				// HMAC failed, continue to JWT check
			}

			// Try JWT authentication (for public calls)
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing authorization header", http.StatusUnauthorized)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenString == authHeader {
				http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return m.jwtSecret, nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "Invalid token claims", http.StatusUnauthorized)
				return
			}

			// Extract user ID and scopes
			userID, _ := claims["user_id"].(string)
			scopesInterface, _ := claims["scopes"].([]interface{})
			var scopes []string
			for _, s := range scopesInterface {
				if scope, ok := s.(string); ok {
					scopes = append(scopes, scope)
				}
			}

			// Check required scopes (only for JWT/public auth, not for service auth)
			if len(requiredScopes) > 0 && !hasRequiredScopes(scopes, requiredScopes) {
				http.Error(w, "Insufficient permissions", http.StatusForbidden)
				return
			}

			// Set caller context
			ctx := context.WithValue(r.Context(), CallerContextKey, &CallerContext{
				Type:   "public",
				ID:     userID,
				Scopes: scopes,
			})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth allows requests with or without authentication
func (m *Middleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				return m.jwtSecret, nil
			})

			if err == nil && token.Valid {
				claims, _ := token.Claims.(jwt.MapClaims)
				userID, _ := claims["user_id"].(string)
				ctx := context.WithValue(r.Context(), CallerContextKey, &CallerContext{
					Type: "public",
					ID:   userID,
				})
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

// GetCallerContext retrieves caller context from request context
func GetCallerContext(ctx context.Context) (*CallerContext, bool) {
	caller, ok := ctx.Value(CallerContextKey).(*CallerContext)
	return caller, ok
}

// Helper functions
func hasRequiredScopes(userScopes, requiredScopes []string) bool {
	for _, required := range requiredScopes {
		found := false
		for _, userScope := range userScopes {
			if userScope == required || userScope == "admin" {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func computeHMAC(message string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}
`

const sharedTelemetryTemplate = `package telemetry

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/trace"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// Prometheus metrics
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	httpRequestsInFlight = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Current number of HTTP requests being served",
		},
	)
)

// Telemetry holds telemetry components
type Telemetry struct {
	Logger       *zap.Logger
	TracerProvider *sdktrace.TracerProvider
	Tracer       trace.Tracer
}

// Setup initializes telemetry (logging, tracing, metrics)
func Setup(ctx context.Context, serviceName, logLevel string) (*Telemetry, error) {
	logger, err := setupLogger(logLevel)
	if err != nil {
		return nil, fmt.Errorf("failed to setup logger: %w", err)
	}

	tp, err := setupTracing(ctx, serviceName)
	if err != nil {
		logger.Warn("failed to setup tracing", zap.Error(err))
		tp = sdktrace.NewTracerProvider()
	}

	tracer := tp.Tracer(serviceName)

	return &Telemetry{
		Logger:         logger,
		TracerProvider: tp,
		Tracer:         tracer,
	}, nil
}

// Close gracefully shuts down telemetry
func (t *Telemetry) Close(ctx context.Context) error {
	if err := t.TracerProvider.Shutdown(ctx); err != nil {
		t.Logger.Error("failed to shutdown tracer provider", zap.Error(err))
		return err
	}
	
	if err := t.Logger.Sync(); err != nil {
		return err
	}
	
	return nil
}

func setupLogger(logLevel string) (*zap.Logger, error) {
	level := zapcore.InfoLevel
	switch logLevel {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}

	config := zap.Config{
		Level:            zap.NewAtomicLevelAt(level),
		Development:      false,
		Encoding:         "json",
		EncoderConfig:    zap.NewProductionEncoderConfig(),
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stderr"},
	}

	return config.Build()
}

func setupTracing(ctx context.Context, serviceName string) (*sdktrace.TracerProvider, error) {
	otlpEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otlpEndpoint == "" {
		otlpEndpoint = "http://localhost:4318"
	}

	endpoint := otlpEndpoint
	if strings.HasPrefix(endpoint, "http://") {
		endpoint = strings.TrimPrefix(endpoint, "http://")
	} else if strings.HasPrefix(endpoint, "https://") {
		endpoint = strings.TrimPrefix(endpoint, "https://")
	}

	exporter, err := otlptrace.New(
		ctx,
		otlptracehttp.NewClient(
			otlptracehttp.WithEndpoint(endpoint),
			otlptracehttp.WithInsecure(),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create trace exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp, nil
}

// MetricsHandler returns a Prometheus metrics handler
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

// RecordHTTPMetrics records HTTP request metrics
func RecordHTTPMetrics(method, path string, status int, duration time.Duration) {
	httpRequestsTotal.WithLabelValues(method, path, fmt.Sprintf("%d", status)).Inc()
	httpRequestDuration.WithLabelValues(method, path).Observe(duration.Seconds())
}

// InFlightInc increments in-flight requests
func InFlightInc() {
	httpRequestsInFlight.Inc()
}

// InFlightDec decrements in-flight requests
func InFlightDec() {
	httpRequestsInFlight.Dec()
}
`

const sharedErrorsTemplate = `package errors

import (
	"fmt"
)

// AppError represents an application error
type AppError struct {
	Code      string
	Message   string
	Status    int
	Retryable bool
	Err       error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// Error constructors
{{range $name, $def := .Errors}}
func New{{$name | toTitle}}(message string, err error) *AppError {
	return &AppError{
		Code:      "{{$name}}",
		Message:   message,
		Status:    {{$def.Status}},
		Retryable: {{$def.Retryable}},
		Err:       err,
	}
}
{{end}}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Retryable
	}
	return false
}
`
