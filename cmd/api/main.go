// Command api is the entry point for the BarberFlow HTTP API service.
package main

import (
	"log"
	"net/http"
	"os"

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

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped unexpectedly", "err", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
