// schema-status inspects the configured database without modifying its schema
// or data. Connection credentials are never printed.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"os"
	"strings"
	"time"
)

func main() {
	envFile := flag.String("env", ".env", "environment file to load")
	flag.Parse()
	if err := godotenv.Load(*envFile); err != nil && !os.IsNotExist(err) {
		fail("Could not read environment file")
	}
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		fail("DATABASE_URL is required for the schema inspection command")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		fail("DATABASE_URL is not a valid PostgreSQL connection configuration")
	}
	config.RuntimeParams["default_transaction_read_only"] = "on"
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	connection, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		fail("Could not connect to the configured database; verify connectivity and credentials")
	}
	defer connection.Close(context.Background())
	status := struct {
		ReadOnly          bool     `json:"read_only"`
		LoopbackTarget    bool     `json:"loopback_target"`
		MigrationTracking bool     `json:"migration_tracking"`
		Version           *int64   `json:"version"`
		Dirty             *bool    `json:"dirty"`
		Missing           []string `json:"missing_academy_tables"`
	}{ReadOnly: true, LoopbackTarget: config.Host == "localhost" || config.Host == "127.0.0.1" || config.Host == "::1", Missing: []string{}}
	var tracking bool
	if err := connection.QueryRow(ctx, "SELECT to_regclass('schema_migrations') IS NOT NULL").Scan(&tracking); err != nil {
		fail("Could not inspect migration tracking")
	}
	status.MigrationTracking = tracking
	if tracking {
		var version int64
		var dirty bool
		if err := connection.QueryRow(ctx, "SELECT version,dirty FROM schema_migrations LIMIT 1").Scan(&version, &dirty); err == nil {
			status.Version = &version
			status.Dirty = &dirty
		} else if err != pgx.ErrNoRows {
			fail("Could not read migration version")
		}
	}
	for _, table := range []string{"persons", "organisations", "competition_seasons", "age_categories", "competition_rules", "competition_entries", "role_grants", "safeguarding_relationships", "consent_records", "access_audits", "player_passports", "player_educations", "player_honours", "professional_profiles", "staff_appointments", "match_appointments", "account_access_requests", "match_publications"} {
		var exists bool
		if err := connection.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", table).Scan(&exists); err != nil {
			fail("Could not inspect academy schema")
		}
		if !exists {
			status.Missing = append(status.Missing, table)
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(status); err != nil {
		fail("Could not write schema status")
	}
}

func fail(message string) { fmt.Fprintln(os.Stderr, message); os.Exit(1) }
