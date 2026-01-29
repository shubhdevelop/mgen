package server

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

	"github.com/shubhdevelop/simple-service/internal/config"
	"github.com/shubhdevelop/simple-service/internal/handler"
	"github.com/shubhdevelop/simple-service/internal/middleware"
	"github.com/shubhdevelop/simple-service/internal/repository"
	"github.com/shubhdevelop/simple-service/internal/service"
	"github.com/shubhdevelop/simple-service/internal/client"
	"github.com/shubhdevelop/simple-service/internal/telemetry"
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
	
	userrepository := repository.NewUserRepository(s.mongoClient.Database("simple-service-simple-servicessimple-serviceesimple-servicersimple-servicevsimple-serviceisimple-servicecsimple-serviceesimple-service"), s.logger)
	

	// Initialize clients
	
	billingclient := client.NewBillingClient(s.config.BillingSERVICEBASEURL, s.config.ServiceAUTHSECRET, s.logger, s.telemetry.Tracer)
	

	// Initialize services
	
	userservice := service.NewUserService(s.logger, userrepository, billingclient)
	

	// Initialize handlers
	
	userserviceHandler := handler.NewUserServiceHandler(userservice, s.logger)
	

	// Setup middleware
	
	rateLimits := map[string]int{
	
		"public": 600,
	
		"service": 10000,
	
	}
	mw := middleware.New(s.logger, s.telemetry.Tracer, s.config.JwtPUBLICKEY, s.config.ServiceAUTHSECRET, rateLimits)
	

	// Setup router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(mw.Logging)
	r.Use(mw.Tracing)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30000 * time.Millisecond))

	// Metrics endpoint
	r.Handle("/metrics", telemetry.MetricsHandler())

	// API routes
	r.Route("/api/v1", func(r chi.Router) {

		
		r.Post("/users", s.routeCreateUser(mw, userserviceHandler))
		

		
		r.Get("/users/{id}", s.routeGetUser(mw, userserviceHandler))
		

		
		r.Patch("/users/{id}", s.routeUpdateUser(mw, userserviceHandler))
		

		
		r.Get("/health", userserviceHandler.Health)
		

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


func (s *Server) routeCreateUser(mw *middleware.Middleware, handler *handler.UserServiceHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		
		
		
		
		
		
		
			
				
				
					
				
				
					
				
			
			
		

		
		// Apply authentication first - supports both HMAC (inter-service) and JWT (public)
		
		mw.Auth([]string{ "admin", }, []string{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
			// Apply rate limiting based on caller type (service or public)
			mw.RateLimitByCaller(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handler.CreateUser(w, r)
			})).ServeHTTP(w, r)
		})).ServeHTTP(w, r)
		
	}
}



func (s *Server) routeGetUser(mw *middleware.Middleware, handler *handler.UserServiceHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		
		
		
		
		
		
		
			
				
				
					
				
				
					
				
					
				
			
			
		
			
			
				
				
					
				
				
					
				
					
				
			
		

		
		// Apply authentication first - supports both HMAC (inter-service) and JWT (public)
		
		mw.Auth([]string{ "user","admin", }, []string{ "billing-service","order-service", })(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
			// Apply rate limiting based on caller type (service or public)
			mw.RateLimitByCaller(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handler.GetUser(w, r)
			})).ServeHTTP(w, r)
		})).ServeHTTP(w, r)
		
	}
}



func (s *Server) routeUpdateUser(mw *middleware.Middleware, handler *handler.UserServiceHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		
		
		
		
		
		
		
			
				
				
					
				
				
					
				
			
			
		

		
		// Apply authentication first - supports both HMAC (inter-service) and JWT (public)
		
		mw.Auth([]string{ "user", }, []string{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
			// Apply rate limiting based on caller type (service or public)
			mw.RateLimitByCaller(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handler.UpdateUser(w, r)
			})).ServeHTTP(w, r)
		})).ServeHTTP(w, r)
		
	}
}




