package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mutaremalcolm/pavos_invoice_app/backend/internal/config"
	"github.com/mutaremalcolm/pavos_invoice_app/backend/internal/platform"
)

// writeJSON sets the JSON content type, writes the status code, and encodes v.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// healthHandler is a liveness check: it reports that the process is up and
// serving requests, without touching any dependencies.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// pinger is satisfied by *pgxpool.Pool (and anything else with a context-aware Ping)
type pinger interface {
	Ping(ctx context.Context) error
}

// readyHandler is a readiness check: it reports whether the service can
// currently serve traffic, which depends on the database being reachable.
func readyHandler(db pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":   "not_ready",
				"database": "unavailable",
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"status":   "ready",
			"database": "available",
		})
	}
}

// newRouter builds the HTTP router with middleware and routes. It is used by
// both main and the tests so they exercise the same wiring.
func newRouter(db pinger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Liveness and readiness  endpoints
	r.Get("/health", healthHandler)
	r.Get("/ready", readyHandler(db))

	return r
}

func main() {
	// 1. Load configuration
	cfg := config.Load()

	// 2. Initialise logging
	logger := platform.NewLogger(cfg.Env)

	// 3. Initialise database connection pool
	ctx := context.Background()
	dbPool, err := platform.NewDBPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()
	logger.Info("connected to PostgreSQL")

	// 5. Start the HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      newRouter(dbPool),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Run server in a goroutine so that it doesn't block the graceful shutdown listener
	go func() {
		logger.Info("starting server", "port", cfg.Port, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// 6. Handle graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // Block until a termination signal is received

	logger.Info("shutting down server...")

	// Give active requests up to 10 seconds to finish
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("server exited cleanly")
}
