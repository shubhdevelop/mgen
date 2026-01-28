package generator

func (g *Generator) generateMiddleware() error {
	// If using shared libs, create a thin wrapper that imports from shared-libs
	if g.useSharedLibs {
		return g.generateMiddlewareWrapper()
	}
	
	tmpl := `package middleware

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

	"{{.Service.Module}}/internal/telemetry"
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
func New(logger *zap.Logger, tracer trace.Tracer, jwtSecret, hmacSecret string, rateLimits ...map[string]int) *Middleware {
	limiters := make(map[string]*rate.Limiter)
	if len(rateLimits) > 0 && rateLimits[0] != nil {
		for name, rpm := range rateLimits[0] {
			limiters[name] = rate.NewLimiter(rate.Limit(rpm/60.0), rpm)
		}
	} else {
		// Default rate limits from spec
{{range $name, $limit := .RateLimits}}
		limiters["{{$name}}"] = rate.NewLimiter(rate.Limit({{$limit.RequestsPerMinute}}/60.0), {{$limit.RequestsPerMinute}})
{{end}}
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

			// Extract user ID and scopes
			userID, _ := claims["user_id"].(string)
			scopesInterface, _ := claims["scopes"].([]interface{})
			var scopes []string
			for _, s := range scopesInterface {
				if scope, ok := s.(string); ok {
					scopes = append(scopes, scope)
				}
			}

			// Check required scopes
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

			// Check if service is allowed
			if len(allowedServices) > 0 && !contains(allowedServices, serviceName) {
				http.Error(w, "Service not authorized", http.StatusForbidden)
				return
			}

			// Verify HMAC signature
			payload := fmt.Sprintf("%s:%s:%s", r.Method, r.URL.Path, serviceName)
			expectedMAC := computeHMAC(payload, m.hmacSecret)

			if !hmac.Equal([]byte(signature), []byte(expectedMAC)) {
				http.Error(w, "Invalid signature", http.StatusUnauthorized)
				return
			}

			// Set caller context
			ctx := context.WithValue(r.Context(), CallerContextKey, &CallerContext{
				Type:   "service",
				ID:     serviceName,
				Scopes: []string{},
			})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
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
		// Try JWT auth first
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

		// No auth or invalid auth, proceed without context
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

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/middleware/middleware.go", content)
}

func (g *Generator) generateMiddlewareWrapper() error {
	// Create a wrapper that re-exports from shared-libs
	content := `package middleware

import (
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	
	shared "` + g.sharedLibsModule + `/middleware"
)

// Re-export all types and functions
type CallerContext = shared.CallerContext
type Middleware = shared.Middleware

var (
	CallerContextKey = shared.CallerContextKey
	GetCallerContext = shared.GetCallerContext
)

// New wraps shared.New with optional rate limits
func New(logger *zap.Logger, tracer trace.Tracer, jwtSecret, hmacSecret string, rateLimits ...map[string]int) *Middleware {
	var limits map[string]int
	if len(rateLimits) > 0 {
		limits = rateLimits[0]
	}
	return shared.New(logger, tracer, jwtSecret, hmacSecret, limits)
}
`
	return g.writeFile("internal/middleware/middleware.go", content)
}
