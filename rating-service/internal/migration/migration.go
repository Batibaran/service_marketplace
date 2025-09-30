// Package migration provides database schema migration functionality.
package migration

import (
	"database/sql"
	"fmt"
	"log/slog"
)

// Migration represents a single database migration.
type Migration struct {
	Version     int    // Unique version number for ordering
	Description string // Human-readable description of the migration
	UpQuery     string // SQL to apply the migration
	DownQuery   string // SQL to revert the migration (not currently used)
}

// Migrator manages database migration application.
type Migrator struct {
	db         *sql.DB
	migrations []Migration
}

// NewMigrator creates a new migrator instance.
func NewMigrator(db *sql.DB) *Migrator {
	return &Migrator{
		db:         db,
		migrations: getMigrations(),
	}
}

// createMigrationsTable creates the schema_migrations table if it doesn't exist.
func (m *Migrator) createMigrationsTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := m.db.Exec(query)
	return err
}

// getAppliedMigrations retrieves migrations that have already been applied.
func (m *Migrator) getAppliedMigrations() (map[int]bool, error) {
	applied := make(map[int]bool)

	rows, err := m.db.Query("SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}

	return applied, nil
}

// Up applies all pending migrations to the database.
func (m *Migrator) Up() error {
	if err := m.createMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	for _, migration := range m.migrations {
		if applied[migration.Version] {
			slog.Debug("Migration already applied, skipping",
				"version", migration.Version)
			continue
		}

		slog.Info("Applying migration",
			"version", migration.Version,
			"description", migration.Description)

		tx, err := m.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction for migration %d: %w", migration.Version, err)
		}

		if _, err := tx.Exec(migration.UpQuery); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %d: %w", migration.Version, err)
		}

		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", migration.Version); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration %d: %w", migration.Version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %d: %w", migration.Version, err)
		}

		slog.Info("Successfully applied migration", "version", migration.Version)
	}

	return nil
}

// getMigrations returns the list of available migrations.
func getMigrations() []Migration {
	return []Migration{
		{
			Version:     1,
			Description: "Create ratings table",
			UpQuery: `
				CREATE TABLE ratings (
					id VARCHAR(36) PRIMARY KEY,
					service_provider_id VARCHAR(36) NOT NULL,
					customer_id VARCHAR(36) NOT NULL,
					rating FLOAT NOT NULL CHECK (rating >= 1 AND rating <= 5),
					comment TEXT,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);

				CREATE INDEX idx_ratings_service_provider_id ON ratings(service_provider_id);
				CREATE INDEX idx_ratings_customer_id ON ratings(customer_id);
			`,
			DownQuery: `
				DROP INDEX IF EXISTS idx_ratings_customer_id;
				DROP INDEX IF EXISTS idx_ratings_service_provider_id;
				DROP TABLE IF EXISTS ratings;
			`,
		},
	}
}
