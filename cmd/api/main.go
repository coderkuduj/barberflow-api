// Command api is the entry point for the BarberFlow HTTP API service.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/swalihu/barberflow-api/internal/config"
	"github.com/swalihu/barberflow-api/internal/logging"
	"github.com/swalihu/barberflow-api/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	logger, err := logging.New(logging.Options{
		Level: cfg.LogLevel,
	})
	if err != nil {
		log.Fatalf("logging error: %v", err)
	}

	srv := server.New(cfg, logger)
	logger.Info("starting BarberFlow API", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)

	// Graceful shutdown: on SIGINT/SIGTERM, shut down the HTTP server within a
	// bounded timeout so in-flight work can drain.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		logger.Info("shutdown signal received, draining in-flight work")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown error", "err", err)
		}
	}()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped unexpectedly", "err", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
