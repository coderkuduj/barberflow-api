// Command migrate is the BarberFlow database migration CLI.
//
// Usage:
//
//	go run ./cmd/migrate [-dir db/migrations] [-target N] [-dsn "postgres://..."]
//
// Without -dsn the CLI lists available migrations and exits without applying
// anything, so it can be exercised without a database. With -dsn it applies
// pending migrations through the internal migrate package.
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/swalihu/barberflow-api/internal/db/migrate"
)

func main() {
	dir := flag.String("dir", "db/migrations", "directory containing migration files")
	target := flag.Int("target", 0, "migration target version (0 = apply all)")
	dsn := flag.String("dsn", "", "PostgreSQL data source name (required to apply migrations)")
	flag.Parse()

	if _, err := os.Stat(*dir); os.IsNotExist(err) {
		log.Fatalf("migrations directory %q does not exist", *dir)
	}

	migrations, err := migrate.LoadMigrations(*dir)
	if err != nil {
		log.Fatalf("load migrations: %v", err)
	}
	if len(migrations) == 0 {
		log.Fatalf("no migrations found in %q", *dir)
	}

	fmt.Printf("Found %d migration(s) in %q:\n", len(migrations), *dir)
	for _, m := range migrations {
		fmt.Printf("  %04d %s\n", m.ID, m.Name)
	}

	if *dsn == "" {
		fmt.Println("No -dsn provided; migrations not applied.")
		return
	}

	db, err := sql.Open("postgres", *dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := migrate.Migrate(db, migrations, *target); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	fmt.Println("Migrations applied successfully.")
}
