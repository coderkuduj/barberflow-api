// Command api is the entry point for the BarberFlow HTTP API service.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/swalihu/barberflow-api/internal/config"
	"github.com/swalihu/barberflow-api/internal/db"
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, db.DefaultConfig(dsnFromEnv(cfg)))
	if err != nil {
		logger.Error("database pool startup failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	srv := server.New(cfg, logger, pool)
	logger.Info("starting BarberFlow API", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)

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

func dsnFromEnv(cfg *config.Config) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)
}
