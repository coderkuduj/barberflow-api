// Package migrate provides migration tooling for BarberFlow.
//
// It reads numbered SQL migration files from a directory (NNNN_name.up.sql and
// NNNN_name.down.sql) and applies the up migrations in a transaction, recording
// each applied version in a schema_migrations table. Migrations are idempotent:
// already-applied migrations are skipped.
package migrate

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
)

// Migration is a single numbered up/down SQL migration pair.
type Migration struct {
	// ID is the numeric migration version.
	ID int
	// Name is the descriptive portion of the migration file name.
	Name string
	// Up is the SQL executed to apply the migration.
	Up string
	// Down is the SQL executed to revert the migration.
	Down string
}

var migrationFileRe = regexp.MustCompile(`^(\d+)_(.+)\.up\.sql$`)

// LoadMigrations reads all numbered up/down migration pairs from dir,
// ordered by version.
func LoadMigrations(dir string) ([]Migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations dir %q: %w", dir, err)
	}
	var migrations []Migration
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		matches := migrationFileRe.FindStringSubmatch(name)
		if matches == nil {
			continue
		}
		id, err := strconv.Atoi(matches[1])
		if err != nil {
			continue
		}
		upPath := filepath.Join(dir, name)
		downPath := filepath.Join(dir, matches[1]+"_"+matches[2]+".down.sql")
		upBytes, err := os.ReadFile(upPath)
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", name, err)
		}
		downBytes, err := os.ReadFile(downPath)
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", downPath, err)
		}
		migrations = append(migrations, Migration{
			ID:   id,
			Name: matches[2],
			Up:   string(upBytes),
			Down: string(downBytes),
		})
	}
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].ID < migrations[j].ID
	})
	return migrations, nil
}

// Migrate applies migrations up to target (all if target <= 0), skipping any
// already recorded in schema_migrations. Each migration runs in its own
// transaction alongside its version record.
func Migrate(db *sql.DB, migrations []Migration, target int) error {
	if err := ensureSchemaMigrationsTable(db); err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}
	appliedIDs, err := appliedMigrations(db)
	if err != nil {
		return fmt.Errorf("read applied migrations: %w", err)
	}
	applied := make(map[int]struct{}, len(appliedIDs))
	for _, id := range appliedIDs {
		applied[id] = struct{}{}
	}
	for _, m := range migrations {
		if target > 0 && m.ID > target {
			break
		}
		if _, done := applied[m.ID]; done {
			continue
		}
		if err := applyMigration(db, m); err != nil {
			return fmt.Errorf("apply migration %d (%s): %w", m.ID, m.Name, err)
		}
	}
	return nil
}

func ensureSchemaMigrationsTable(db *sql.DB) error {
	const create = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    BIGINT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`
	_, err := db.Exec(create)
	return err
}

func appliedMigrations(db *sql.DB) ([]int, error) {
	rows, err := db.Query(`SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		return nil, nil
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func applyMigration(db *sql.DB, m Migration) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(m.Up); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("migration up failed: %v; rollback failed: %v", err, rbErr)
		}
		return err
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES ($1)`, m.ID); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("record migration failed: %v; rollback failed: %v", err, rbErr)
		}
		return err
	}
	return tx.Commit()
}
