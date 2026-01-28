package generator

func (g *Generator) generateServer() error {
	tmpl := `package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"

	"{{.Service.Module}}/internal/config"
	"{{.Service.Module}}/internal/handler"
	"{{.Service.Module}}/internal/middleware"
	"{{.Service.Module}}/internal/repository"
	"{{.Service.Module}}/internal/service"
	"{{.Service.Module}}/internal/client"
	"{{.Service.Module}}/internal/telemetry"
)

// Server represents the HTTP server
type Server struct {
	config     *config.Config
	httpServer *http.Server
	telemetry  *telemetry.Telemetry
	mongoClient *mongo.Client
	logger     *zap.Logger
}

// New creates a new server instance
func New(cfg *config.Config, tel *telemetry.Telemetry) (*Server, error) {
	return &Server{
		config:    cfg,
		telemetry: tel,
		logger:    tel.Logger,
	}, nil
}

// Start starts the HTTP server
func (s *Server) Start() error {
	ctx := context.Background()

	// Connect to MongoDB
	if err := s.connectMongoDB(ctx); err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Initialize repositories
	{{range $repoName, $repo := .Repositories}}
	{{$repoName | toCamel | toLower}} := repository.New{{$repoName}}(s.mongoClient.Database("{{$.Service.Name | replace "-service" "" | toSnake}}"), s.logger)
	{{end}}

	// Initialize clients
	{{range $dep := .Dependencies}}
	billingclient := client.NewBillingClient(s.config.{{$dep.BaseURLEnv | toCamel | toTitle}}, s.config.ServiceAUTHSECRET, s.logger, s.telemetry.Tracer)
	{{end}}

	// Initialize services
	{{range $serviceName, $serviceDef := .Services}}
	{{$serviceName | toCamel | toLower}} := service.New{{$serviceName}}(s.logger{{range $use := $serviceDef.Uses}}, {{$use | toCamel | toLower}}{{end}})
	{{end}}

	// Initialize handlers
	{{range $serviceName, $serviceDef := .Services}}
	{{$serviceName | toCamel | toLower}}Handler := handler.New{{$serviceName}}Handler({{$serviceName | toCamel | toLower}}, s.logger)
	{{end}}

	// Setup middleware
	{{if .UseSharedLibs}}
	rateLimits := map[string]int{
	{{range $name, $limit := .RateLimits}}
		"{{$name}}": {{$limit.RequestsPerMinute}},
	{{end}}
	}
	mw := middleware.New(s.logger, s.telemetry.Tracer, s.config.JwtPUBLICKEY, s.config.ServiceAUTHSECRET, rateLimits)
	{{else}}
	mw := middleware.New(s.logger, s.telemetry.Tracer, s.config.JwtPUBLICKEY, s.config.ServiceAUTHSECRET)
	{{end}}

	// Setup router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(mw.Logging)
	r.Use(mw.Tracing)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout({{.Runtime.HTTP.TimeoutMs}} * time.Millisecond))

	// Metrics endpoint
	r.Handle("{{or .Telemetry.Metrics.Path "/metrics"}}", telemetry.MetricsHandler())

	// API routes
	r.Route("{{or .Runtime.HTTP.BasePath "/api/v1"}}", func(r chi.Router) {
{{range $route := .Routes}}
		{{if eq $route.Name "Health"}}
		r.Get("{{$route.Path}}", {{range $serviceName, $serviceDef := $.Services}}{{$serviceName | toCamel | toLower}}Handler{{end}}.Health)
		{{else}}
		r.{{$route.Method | toTitle | toLower | toTitle}}("{{$route.Path}}", s.route{{$route.Name}}(mw, {{range $serviceName, $serviceDef := $.Services}}{{$serviceName | toCamel | toLower}}Handler{{end}}))
		{{end}}
{{end}}
	})

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.config.ServicePort),
		Handler: r,
	}

	s.logger.Info("starting server", zap.Int("port", s.config.ServicePort))
	return s.httpServer.ListenAndServe()
}

// Stop gracefully stops the server
func (s *Server) Stop(ctx context.Context) error {
	s.logger.Info("shutting down server")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return err
	}

	if err := s.mongoClient.Disconnect(ctx); err != nil {
		return err
	}

	return s.telemetry.Close(ctx)
}

func (s *Server) connectMongoDB(ctx context.Context) error {
	clientOptions := options.Client().ApplyURI(s.config.DatabaseURL)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return err
	}

	// Ping the database
	if err := client.Ping(ctx, nil); err != nil {
		return err
	}

	s.mongoClient = client
	s.logger.Info("connected to MongoDB")
	return nil
}

// Route handlers with middleware
{{range $route := .Routes}}
{{if ne $route.Name "Health"}}
func (s *Server) route{{$route.Name}}(mw *middleware.Middleware, handler *handler.{{range $serviceName, $serviceDef := $.Services}}{{$serviceName}}{{end}}Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		{{$hasPublicAuth := false}}
		{{$hasServiceAuth := false}}
		{{$publicRequired := false}}
		{{$serviceRequired := false}}
		{{$publicScopes := ""}}
		{{$serviceAllowed := ""}}
		{{range $authType, $authReq := $route.Auth.Allow}}
			{{if eq $authType "public"}}
				{{$hasPublicAuth = true}}
				{{if $authReq.Required}}
					{{$publicRequired = true}}
				{{end}}
				{{range $scope := $authReq.Scopes}}
					{{$publicScopes = printf "%s\"%s\"," $publicScopes $scope}}
				{{end}}
			{{end}}
			{{if eq $authType "service"}}
				{{$hasServiceAuth = true}}
				{{if $authReq.Required}}
					{{$serviceRequired = true}}
				{{end}}
				{{range $svc := $authReq.Services}}
					{{$serviceAllowed = printf "%s\"%s\"," $serviceAllowed $svc}}
				{{end}}
			{{end}}
		{{end}}

		{{if or $publicRequired $serviceRequired}}
		// Apply authentication first - supports both HMAC (inter-service) and JWT (public)
		{{if $serviceAllowed}}
		mw.Auth([]string{ {{$publicScopes}} }, []string{ {{$serviceAllowed}} })(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		{{else}}
		mw.Auth([]string{ {{$publicScopes}} }, []string{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		{{end}}
			// Apply rate limiting based on caller type (service or public)
			mw.RateLimitByCaller(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handler.{{$route.Name}}(w, r)
			})).ServeHTTP(w, r)
		})).ServeHTTP(w, r)
		{{else}}
		// No authentication required, apply rate limiting
		mw.RateLimit("{{$route.RateLimit}}")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mw.OptionalAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handler.{{$route.Name}}(w, r)
			})).ServeHTTP(w, r)
		})).ServeHTTP(w, r)
		{{end}}
	}
}
{{end}}
{{end}}
`

	// Pass spec plus shared libs info
	data := map[string]interface{}{
		"Service":         g.spec.Service,
		"Runtime":         g.spec.Runtime,
		"Routes":          g.spec.Routes,
		"Repositories":    g.spec.Repositories,
		"Services":        g.spec.Services,
		"Dependencies":    g.spec.Dependencies,
		"RateLimits":      g.spec.RateLimits,
		"UseSharedLibs":   g.useSharedLibs,
		"SharedLibsModule": g.sharedLibsModule,
	}
	content, err := g.executeTemplate(tmpl, data)
	if err != nil {
		return err
	}

	return g.writeFile("internal/server/server.go", content)
}

func (g *Generator) generateMain() error {
	tmpl := `package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"{{.Service.Module}}/internal/config"
	"{{.Service.Module}}/internal/server"
	"{{.Service.Module}}/internal/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Setup telemetry
	tel, err := telemetry.Setup(ctx, cfg.ServiceName, cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("failed to setup telemetry: %w", err)
	}
	defer tel.Close(ctx)

	tel.Logger.Info("starting {{.Service.Name}}",
		zap.Int("port", cfg.ServicePort),
		zap.String("log_level", cfg.LogLevel),
	)

	// Create server
	srv, err := server.New(cfg, tel)
	if err != nil {
		return fmt.Errorf("failed to create server: %w", err)
	}

	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := srv.Start(); err != nil {
			errChan <- err
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return fmt.Errorf("server error: %w", err)
	case sig := <-sigChan:
		tel.Logger.Info("received signal", zap.String("signal", sig.String()))
	}

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Stop(shutdownCtx); err != nil {
		return fmt.Errorf("failed to stop server: %w", err)
	}

	tel.Logger.Info("server stopped gracefully")
	return nil
}
`

	content, err := g.executeTemplate(tmpl, g.spec)
	if err != nil {
		return err
	}

	return g.writeFile("cmd/server/main.go", content)
}
