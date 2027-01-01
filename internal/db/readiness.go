// Package db provides PostgreSQL connection pool management for BarberFlow.
//
// Open establishes a pool bounded by a startup timeout; Close releases it.
// All pool sizing and lifetime knobs are explicit so behavior is predictable
// under load and observable in health checks.
package db

import (
	"context"
	"fmt"
)

// Checker reports whether a dependency is reachable for readiness purposes.
// A nil error means the dependency is up; a non-nil error means it is down.
type Checker interface {
	// Check returns nil if the dependency is reachable, non-nil otherwise.
	Check(ctx context.Context) error
	// Name returns the dependency name for reporting.
	Name() string
}

// PostgresReadinessChecker checks PostgreSQL reachability through a pool.
type PostgresReadinessChecker struct {
	pool *Pool
}

// NewPostgresReadinessChecker builds a readiness checker for the given pool.
func NewPostgresReadinessChecker(pool *Pool) *PostgresReadinessChecker {
	return &PostgresReadinessChecker{pool: pool}
}

// Name returns the dependency name.
func (c *PostgresReadinessChecker) Name() string {
	return "postgres"
}

// Check returns nil if PostgreSQL is reachable, non-nil otherwise (outage).
func (c *PostgresReadinessChecker) Check(ctx context.Context) error {
	if c == nil || c.pool == nil {
		return fmt.Errorf("postgres: pool not initialized")
	}
	return c.pool.Ping(ctx)
}
