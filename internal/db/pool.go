// Package db provides PostgreSQL connection pool management for BarberFlow.
//
// Open establishes a pool bounded by a startup timeout; Close releases it.
// All pool sizing and lifetime knobs are explicit so behavior is predictable
// under load and observable in health checks.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// Pool is a bounded PostgreSQL connection pool.
type Pool struct {
	db *sql.DB
}

// Config holds connection pool settings.
type Config struct {
	// DSN is the PostgreSQL data source name.
	DSN string
	// MaxOpenConns is the maximum number of open connections to the database.
	MaxOpenConns int
	// MaxIdleConns is the maximum number of idle connections in the pool.
	MaxIdleConns int
	// ConnMaxLifetime is the maximum amount of time a connection may be reused.
	ConnMaxLifetime time.Duration
	// StartupTimeout bounds the initial connectivity check at pool creation.
	StartupTimeout time.Duration
}

// DefaultConfig returns a sensible pool configuration for dsn.
func DefaultConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
		StartupTimeout:  10 * time.Second,
	}
}

// Open opens a connection pool to PostgreSQL and verifies connectivity within
// the startup timeout. The provided context bounds the startup attempt. On
// failure the pool is closed before returning so no connection leaks.
func Open(ctx context.Context, cfg Config) (*Pool, error) {
	pool, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	pool.SetMaxOpenConns(cfg.MaxOpenConns)
	pool.SetMaxIdleConns(cfg.MaxIdleConns)
	pool.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	pingCtx := ctx
	var cancel context.CancelFunc
	if cfg.StartupTimeout > 0 {
		pingCtx, cancel = context.WithTimeout(ctx, cfg.StartupTimeout)
		defer cancel()
	}
	if err := pool.PingContext(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pool startup ping: %w", err)
	}
	return &Pool{db: pool}, nil
}

// Close releases the connection pool. It is safe to call multiple times.
func (p *Pool) Close() error {
	if p == nil || p.db == nil {
		return nil
	}
	return p.db.Close()
}

// DB returns the underlying *sql.DB for advanced use.
func (p *Pool) DB() *sql.DB {
	return p.db
}

// Ping checks database connectivity within the given context. Used by the
// readiness check to distinguish a live process from one that can serve
// traffic because its database is reachable.
func (p *Pool) Ping(ctx context.Context) error {
	if p == nil || p.db == nil {
		return fmt.Errorf("pool not initialized")
	}
	return p.db.PingContext(ctx)
}
