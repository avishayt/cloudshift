package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/cloudshift/cloudshift/internal/cloudshift-api/service"
	"github.com/cloudshift/cloudshift/internal/cloudshift-api/transport"
	"github.com/cloudshift/cloudshift/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type Server struct {
	config     *Config
	logger     *zap.Logger
	store      *store.Store
	httpServer *http.Server
}

func NewServer(config *Config, logger *zap.Logger) (*Server, error) {
	// Initialize database store
	storeInstance, err := store.NewStore(config.Database.DSN(), logger)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize store: %w", err)
	}

	// Run database migrations
	if err := storeInstance.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	server := &Server{
		config: config,
		logger: logger,
		store:  storeInstance,
	}

	// Setup HTTP server
	server.setupHTTPServer()

	return server, nil
}

func (s *Server) setupHTTPServer() {
	router := chi.NewRouter()

	// Middleware
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(60 * time.Second))

	// CORS middleware for API access
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-CSRF-Token")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	// Initialize services
	orgStore := store.NewOrganizationStore(s.store.DB)
	healthService := service.NewHealthService(s.store)
	orgService := service.NewOrganizationService(orgStore, s.logger)

	// Initialize handlers
	healthHandler := transport.NewHealthHandler(healthService)
	orgHandler := transport.NewOrganizationHandler(orgService, s.logger)
	vcdHandler := transport.NewVCDHandler(s.logger, orgService)

	// Health check routes
	router.Get("/healthz", healthHandler.HealthCheck)
	router.Get("/health", healthHandler.HealthCheck)

	// VCD Discovery API routes
	router.Get("/api/versions", vcdHandler.GetAPIVersions)
	router.Route("/api/sessions", func(r chi.Router) {
		r.Post("/", vcdHandler.CreateSession)
		r.Get("/", vcdHandler.GetSession)
		r.Delete("/", vcdHandler.DeleteSession)
	})

	// Legacy XML session endpoint (singular)
	router.Get("/api/session", vcdHandler.GetSession)

	// Legacy XML organization list endpoint
	router.Get("/api/org/", vcdHandler.GetLegacyOrgList)

	// Legacy XML individual organization endpoint
	router.Get("/api/org/{orgName}", vcdHandler.GetLegacyOrg)

	// Organization VDC query endpoint
	router.Get("/api/org/{orgName}/vdcs/query", vcdHandler.GetOrgVDCQuery)

	// VCD Admin API endpoints
	router.Get("/api/admin/", vcdHandler.GetAdminAPI)
	router.Get("/api/admin/orgs", vcdHandler.GetAdminOrgs)
	router.Post("/api/admin/orgs", vcdHandler.CreateAdminOrg)
	router.Delete("/api/admin/org/{orgName}", vcdHandler.DeleteAdminOrg)

	// VCD Task endpoints
	router.Get("/api/task/{taskId}", vcdHandler.GetTask)

	// VCD CloudAPI routes
	router.Route("/cloudapi/1.0.0", func(r chi.Router) {
		// VCD sessions endpoints
		r.Post("/sessions", vcdHandler.CreateCloudAPISession)
		r.Post("/sessions/provider", vcdHandler.CreateProviderSession)
		r.Get("/sessions/current", vcdHandler.GetCurrentSession)

		// CloudAPI entities endpoint
		r.Get("/entities", vcdHandler.GetEntities)

		// Organization management
		r.Route("/orgs", func(r chi.Router) {
			r.Get("/", orgHandler.ListOrganizations)
			r.Post("/", orgHandler.CreateOrganization)
			r.Get("/{orgUrn}", orgHandler.GetOrganization)
			r.Put("/{orgUrn}", orgHandler.UpdateOrganization)
			r.Delete("/{orgUrn}", orgHandler.DeleteOrganization)

			// OIDC settings
			r.Get("/{orgUrn}/settings/oidc", orgHandler.GetOIDCSettings)
			r.Put("/{orgUrn}/settings/oidc", orgHandler.UpdateOIDCSettings)
		})
	})

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}

func (s *Server) Start() error {
	s.logger.Info("Starting CloudShift API server",
		zap.String("addr", s.httpServer.Addr),
		zap.String("version", "1.0.0"),
	)

	return s.httpServer.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	s.logger.Info("Stopping CloudShift API server")

	// Graceful shutdown
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown server: %w", err)
	}

	// Close database connections
	if s.store != nil {
		if sqlDB, err := s.store.DB.DB(); err == nil {
			sqlDB.Close()
		}
	}

	s.logger.Info("CloudShift API server stopped")
	return nil
}