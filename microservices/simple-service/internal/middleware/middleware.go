package middleware

import (
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	
	shared "github.com/shubhamdevelop/shared-libs/middleware"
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
