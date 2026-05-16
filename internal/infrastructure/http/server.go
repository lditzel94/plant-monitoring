package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/lditzel94/plant-monitoring/internal/infrastructure/config"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/observability"
)

// Server wraps HTTP server
type Server struct {
	server  *http.Server
	router  *chi.Mux
	logger  *observability.Logger
	metrics *observability.Metrics
	cfg     config.HTTPConfig
}

// NewServer creates a new HTTP server
func NewServer(
	cfg config.HTTPConfig,
	logger *observability.Logger,
	metrics *observability.Metrics,
) *Server {
	router := chi.NewRouter()

	// Middleware
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(60 * time.Second))

	// CORS
	if cfg.CORSEnabled {
		router.Use(cors.Handler(cors.Options{
			AllowedOrigins:   cfg.CORSOrigins,
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
			ExposedHeaders:   []string{"Link"},
			AllowCredentials: true,
			MaxAge:           300,
		}))
	}

	// Custom middleware for logging and metrics
	router.Use(loggingMiddleware(logger))
	router.Use(metricsMiddleware(metrics))

	s := &Server{
		router:  router,
		logger:  logger,
		metrics: metrics,
		cfg:     cfg,
	}

	// Setup routes
	s.setupRoutes()

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	s.server = &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return s
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.logger.Info("starting http server",
		observability.String("addr", s.server.Addr),
	)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
}

// Shutdown gracefully shuts down the HTTP server
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down http server")
	return s.server.Shutdown(ctx)
}

// Router returns the chi router for registering additional routes
func (s *Server) Router() *chi.Mux {
	return s.router
}

// setupRoutes configures server routes
func (s *Server) setupRoutes() {
	// Health check endpoints
	s.router.Get("/health/live", s.handleLiveness)
	s.router.Get("/health/ready", s.handleReadiness)


	// API v1 routes are registered by registerHTTPHandlers via dependency injection
}

// handleLiveness handles liveness probe
func (s *Server) handleLiveness(w http.ResponseWriter, r *http.Request) {
	RespondJSON(w, http.StatusOK, map[string]string{
		"status": "alive",
	})
}

// handleReadiness handles readiness probe
func (s *Server) handleReadiness(w http.ResponseWriter, r *http.Request) {
	// TODO: Check database, MQTT, and other dependencies
	RespondJSON(w, http.StatusOK, map[string]string{
		"status": "ready",
	})
}

