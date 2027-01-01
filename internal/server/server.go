// Package server implements the BarberFlow HTTP server.
//
// The server routes requests with Chi and binds HTTP timeouts (read, write,
// idle) from configuration so no handler can block indefinitely.
package server

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/swalihu/barberflow-api/internal/config"
	"github.com/swalihu/barberflow-api/internal/db"
	"github.com/swalihu/barberflow-api/internal/logging"
)

// Server is the BarberFlow HTTP server. It wraps an *http.Server with
// bounded timeouts and a Chi router.
type Server struct {
	*http.Server
	chi    *chi.Mux
	logger *logging.Logger
	pool   *db.Pool
}

// New builds an HTTP server with timeouts derived from config and registers
// the application routes. The db pool is used for the readiness check.
func New(cfg *config.Config, logger *logging.Logger, pool *db.Pool) *Server {
	r := chi.NewRouter()
	registerRoutes(r, pool)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: cfg.HTTPReadTimeout,
		ReadTimeout:       cfg.HTTPReadTimeout,
		WriteTimeout:      cfg.HTTPWriteTimeout,
		IdleTimeout:       cfg.HTTPIdleTimeout,
	}
	return &Server{Server: srv, chi: r, logger: logger, pool: pool}
}

// registerRoutes mounts the application routes on the Chi router.
func registerRoutes(r *chi.Mux, pool *db.Pool) {
	r.Get("/health/live", healthLive)
	r.Get("/health/ready", healthReady(pool))
}

// healthLive is the liveness endpoint. It returns success without contacting
// any dependency.
func healthLive(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// healthReady is the readiness endpoint. It returns success only when the
// database is reachable, distinguishing readiness from liveness.
func healthReady(pool *db.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		if err := pool.Ping(ctx); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"not ready","database":"unreachable"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	}
}

// Shutdown gracefully shuts down the server within the provided context.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.Server.Shutdown(ctx)
}
