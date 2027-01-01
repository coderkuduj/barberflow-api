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
)

// WithTx begins a transaction, runs fn within it, and commits on success or
// rolls back on error or panic. The returned error is fn's error (or the
// commit error). Rollback is best-effort and never masks fn's error.
func WithTx(ctx context.Context, db *sql.DB, txOpts *sql.TxOptions, fn func(*sql.Tx) error) error {
	if db == nil {
		return fmt.Errorf("with tx: nil database")
	}
	tx, err := db.BeginTx(ctx, txOpts)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			if rbErr := tx.Rollback(); rbErr != nil && rbErr != sql.ErrTxDone {
				// Rollback after commit or fn failure; best-effort, do not
				// mask fn's error or the commit error.
			}
		}
	}()
	if err := fn(tx); err != nil {
		return err // deferred rollback runs
	}
	if err := tx.Commit(); err != nil {
		committed = false
		return fmt.Errorf("commit: %w", err)
	}
	committed = true
	return nil
}
