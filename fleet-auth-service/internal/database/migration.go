package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// MigrationManager handles database migrations
type MigrationManager struct {
	db            *sql.DB
	migrationsDir string
}

// NewMigrationManager creates a new migration manager
func NewMigrationManager(db *sql.DB, migrationsDir string) *MigrationManager {
	return &MigrationManager{
		db:            db,
		migrationsDir: migrationsDir,
	}
}

// Migration represents a database migration
type Migration struct {
	Version   string
	Name      string
	Filename  string
	Applied   bool
	AppliedAt *time.Time
}

// Initialize creates the schema_migrations table if it doesn't exist
func (m *MigrationManager) Initialize() error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(20) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)
	`

	if _, err := m.db.Exec(query); err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	return nil
}

// GetMigrations returns all available migrations with their status
func (m *MigrationManager) GetMigrations() ([]Migration, error) {
	// Get migration files
	files, err := m.getMigrationFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to get migration files: %w", err)
	}

	// Get applied migrations
	applied, err := m.getAppliedMigrations()
	if err != nil {
		return nil, fmt.Errorf("failed to get applied migrations: %w", err)
	}

	var migrations []Migration
	for _, file := range files {
		version := m.getVersionFromFilename(file)
		name := m.getNameFromFilename(file)

		migration := Migration{
			Version:  version,
			Name:     name,
			Filename: file,
			Applied:  false,
		}

		if appliedMigration, exists := applied[version]; exists {
			migration.Applied = true
			migration.AppliedAt = appliedMigration.AppliedAt
		}

		migrations = append(migrations, migration)
	}

	return migrations, nil
}

// RunPendingMigrations executes all pending migrations
func (m *MigrationManager) RunPendingMigrations() error {
	if err := m.Initialize(); err != nil {
		return err
	}

	migrations, err := m.GetMigrations()
	if err != nil {
		return err
	}

	pendingCount := 0
	for _, migration := range migrations {
		if !migration.Applied {
			fmt.Printf("Running migration: %s - %s\n", migration.Version, migration.Name)

			if err := m.runMigration(migration); err != nil {
				return fmt.Errorf("failed to run migration %s: %w", migration.Filename, err)
			}

			if err := m.recordMigration(migration); err != nil {
				return fmt.Errorf("failed to record migration %s: %w", migration.Version, err)
			}

			fmt.Printf("✓ Migration %s completed successfully\n", migration.Version)
			pendingCount++
		}
	}

	if pendingCount == 0 {
		fmt.Println("No pending migrations found")
	} else {
		fmt.Printf("Successfully applied %d migrations\n", pendingCount)
	}

	return nil
}

// GetMigrationStatus returns the current migration status
func (m *MigrationManager) GetMigrationStatus() (map[string]interface{}, error) {
	migrations, err := m.GetMigrations()
	if err != nil {
		return nil, err
	}

	appliedCount := 0
	pendingCount := 0

	for _, migration := range migrations {
		if migration.Applied {
			appliedCount++
		} else {
			pendingCount++
		}
	}

	return map[string]interface{}{
		"total_migrations":   len(migrations),
		"applied_migrations": appliedCount,
		"pending_migrations": pendingCount,
		"migrations":         migrations,
	}, nil
}

// getMigrationFiles returns all SQL migration files
func (m *MigrationManager) getMigrationFiles() ([]string, error) {
	files, err := os.ReadDir(m.migrationsDir)
	if err != nil {
		return nil, err
	}

	var migrationFiles []string
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".sql" &&
			file.Name() != "run_migrations.sql" &&
			!strings.HasSuffix(file.Name(), "_down.sql") {
			migrationFiles = append(migrationFiles, file.Name())
		}
	}

	sort.Strings(migrationFiles)
	return migrationFiles, nil
}

// getAppliedMigrations returns all applied migrations
func (m *MigrationManager) getAppliedMigrations() (map[string]Migration, error) {
	query := "SELECT version, name, applied_at FROM schema_migrations ORDER BY version"
	rows, err := m.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]Migration)
	for rows.Next() {
		var migration Migration
		if err := rows.Scan(&migration.Version, &migration.Name, &migration.AppliedAt); err != nil {
			return nil, err
		}
		migration.Applied = true
		applied[migration.Version] = migration
	}

	return applied, nil
}

// getVersionFromFilename extracts version from filename
func (m *MigrationManager) getVersionFromFilename(filename string) string {
	if len(filename) >= 3 {
		return filename[:3]
	}
	return filename
}

// getNameFromFilename extracts name from filename
func (m *MigrationManager) getNameFromFilename(filename string) string {
	// Remove extension
	name := strings.TrimSuffix(filename, filepath.Ext(filename))

	// Remove version prefix (e.g., "001_")
	if len(name) > 4 && name[3] == '_' {
		return strings.ReplaceAll(name[4:], "_", " ")
	}

	return name
}

// runMigration executes a single migration file
func (m *MigrationManager) runMigration(migration Migration) error {
	filePath := filepath.Join(m.migrationsDir, migration.Filename)
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	_, err = m.db.Exec(string(content))
	return err
}

// recordMigration records a migration as applied
func (m *MigrationManager) recordMigration(migration Migration) error {
	query := "INSERT INTO schema_migrations (version, name) VALUES ($1, $2)"
	_, err := m.db.Exec(query, migration.Version, migration.Name)
	return err
}
