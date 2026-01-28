package generator

func (g *Generator) generateTelemetry() error {
	// If using shared libs, create a thin wrapper that imports from shared-libs
	if g.useSharedLibs {
		return g.generateTelemetryWrapper()
	}
	
	tmpl := `package telemetry

import (
	"context"
	"fmt"
	"net/http"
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
	// Setup logger
	logger, err := setupLogger(logLevel)
	if err != nil {
		return nil, fmt.Errorf("failed to setup logger: %w", err)
	}

	// Setup tracing
	tp, err := setupTracing(ctx, serviceName)
	if err != nil {
		logger.Warn("failed to setup tracing", zap.Error(err))
		tp = sdktrace.NewTracerProvider() // Use no-op provider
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
	// Create OTLP trace exporter using HTTP (instead of gRPC to reduce binary size)
	exporter, err := otlptrace.New(
		ctx,
		otlptracehttp.NewClient(
			otlptracehttp.WithInsecure(),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create trace exporter: %w", err)
	}

	// Create resource
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// Create tracer provider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	// Set global tracer provider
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

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("internal/telemetry/telemetry.go", content)
}

func (g *Generator) generateTelemetryWrapper() error {
	// Create a wrapper that re-exports from shared-libs
	content := `package telemetry

// Re-export from shared library
import shared "` + g.sharedLibsModule + `/telemetry"

// Re-export all types and functions
type Telemetry = shared.Telemetry

var (
	Setup            = shared.Setup
	Close            = (*shared.Telemetry).Close
	MetricsHandler   = shared.MetricsHandler
	RecordHTTPMetrics = shared.RecordHTTPMetrics
	InFlightInc      = shared.InFlightInc
	InFlightDec      = shared.InFlightDec
)
`
	return g.writeFile("internal/telemetry/telemetry.go", content)
}
