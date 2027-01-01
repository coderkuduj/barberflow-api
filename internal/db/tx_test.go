package db

import (
	"context"
	"database/sql"
	"testing"
)

func TestWithTxNilDatabaseErrors(t *testing.T) {
	err := WithTx(context.Background(), nil, nil, func(tx *sql.Tx) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected error for nil database")
	}
}

func TestWithTxBeginTxErrorPropagated(t *testing.T) {
	// sql.Open does not connect; BeginTx attempts the connection and fails
	// against an unreachable address, exercising the begin-tx error path
	// without a live database.
	db, err := sql.Open("postgres", unreachableDSN)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	err = WithTx(context.Background(), db, nil, func(tx *sql.Tx) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected begin-tx error for unreachable database")
	}
}
