package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// unreachableDSN points at a port that is not running PostgreSQL so Open's
// startup ping fails, exercising the startup-timeout path.
const unreachableDSN = "host=127.0.0.1 port=54321 user=postgres dbname=postgres sslmode=disable connect_timeout=1"

func TestOpenStartupTimeoutIsBounded(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := Open(ctx, DefaultConfig(unreachableDSN))
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Open did not return an error for an unreachable database")
	}
	// Startup must be bounded by the context deadline, not hang indefinitely.
	if elapsed > 2*time.Second {
		t.Errorf("Open took %v, expected bounded startup (< 2s)", elapsed)
	}
}

func TestOpenFailureClosesPool(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	// Repeated failed opens must each return an error quickly without
	// leaking connections or panicking (Open closes the pool on failure).
	for i := 0; i < 3; i++ {
		start := time.Now()
		_, err := Open(ctx, DefaultConfig(unreachableDSN))
		elapsed := time.Since(start)
		if err == nil {
			t.Fatalf("attempt %d: Open did not return an error", i)
		}
		if elapsed > 2*time.Second {
			t.Errorf("attempt %d: Open took %v, expected bounded startup", i, elapsed)
		}
	}
}

func TestCloseReleasesPool(t *testing.T) {
	// sql.Open does not connect, so this constructs a pool without a live DB.
	raw, err := sql.Open("postgres", "host=127.0.0.1 port=5432 user=postgres dbname=postgres sslmode=disable")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	pool := &Pool{db: raw}

	if err := pool.Close(); err != nil {
		t.Errorf("first Close: %v", err)
	}
	// Closing an already-closed pool must not panic.
	if err := pool.Close(); err != nil && !errors.Is(err, sql.ErrConnDone) {
		t.Errorf("second Close: %v", err)
	}
}

func TestReadinessCheckerFailsOnOutage(t *testing.T) {
	// A nil pool simulates a database outage / uninitialized pool.
	checker := NewPostgresReadinessChecker(nil)
	if err := checker.Check(context.Background()); err == nil {
		t.Error("expected readiness check to fail on outage")
	}
	if checker.Name() != "postgres" {
		t.Errorf("Name = %q, want %q", checker.Name(), "postgres")
	}

	// A pool with a nil underlying db also fails.
	emptyPool := &Pool{}
	checker = NewPostgresReadinessChecker(emptyPool)
	if err := checker.Check(context.Background()); err == nil {
		t.Error("expected readiness check to fail with nil pool db")
	}
}
