// Package config also provides the migration runner setup.
// Kept here so main.go can call it without importing goose directly.
package config

import (
	"database/sql"
	"fmt"

	// goose is a SQL-first migration tool. Each migration is a plain .sql file
	// with "-- goose Up" and "-- goose Down" sections. No ORM, no magic.
	"github.com/pressly/goose/v3"

	// pgx is the Postgres driver. The blank import registers it with
	// Go's database/sql package so we can use "pgx" as the driver name.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// RunMigrations opens a DB connection and applies any pending migrations.
// It is called once at startup before the server begins serving requests.
func RunMigrations(databaseURL string) error {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open db for migrations: %w", err)
	}
	defer db.Close()

	// Tell goose where the migration files live.
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("goose set dialect: %w", err)
	}

	// "up" applies all migrations that haven't been applied yet.
	// goose tracks applied migrations in a "goose_db_version" table it creates.
	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	return nil
}
