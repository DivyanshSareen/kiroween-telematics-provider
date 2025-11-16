package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"

	_ "github.com/lib/pq"
)

func main() {
	// Get database URL from environment
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	// Connect to database
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	fmt.Println("Connected to database successfully")

	// Get command line argument
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {
	case "up":
		runMigrations(db)
	case "status":
		showMigrationStatus(db)
	case "create":
		if len(os.Args) < 3 {
			log.Fatal("Usage: go run main.go create <migration_name>")
		}
		createMigration(os.Args[2])
	default:
		fmt.Println("Usage:")
		fmt.Println("  go run main.go up      - Run all pending migrations")
		fmt.Println("  go run main.go status  - Show migration status")
		fmt.Println("  go run main.go create <name> - Create new migration file")
	}
}

func runMigrations(db *sql.DB) {
	// Create schema_migrations table if it doesn't exist
	createMigrationsTable(db)

	// Get migration files
	migrationFiles, err := getMigrationFiles()
	if err != nil {
		log.Fatalf("Failed to get migration files: %v", err)
	}

	// Get applied migrations
	appliedMigrations, err := getAppliedMigrations(db)
	if err != nil {
		log.Fatalf("Failed to get applied migrations: %v", err)
	}

	// Run pending migrations
	for _, file := range migrationFiles {
		version := getVersionFromFilename(file)
		if _, applied := appliedMigrations[version]; !applied {
			fmt.Printf("Running migration: %s\n", file)
			if err := runMigrationFile(db, file); err != nil {
				log.Fatalf("Failed to run migration %s: %v", file, err)
			}

			// Record migration as applied
			if err := recordMigration(db, version); err != nil {
				log.Fatalf("Failed to record migration %s: %v", version, err)
			}

			fmt.Printf("Migration %s completed successfully\n", file)
		} else {
			fmt.Printf("Migration %s already applied, skipping\n", file)
		}
	}

	fmt.Println("All migrations completed successfully")
}

func createMigrationsTable(db *sql.DB) {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(20) PRIMARY KEY,
			applied_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)
	`

	if _, err := db.Exec(query); err != nil {
		log.Fatalf("Failed to create schema_migrations table: %v", err)
	}
}

func getMigrationFiles() ([]string, error) {
	migrationsDir := "migrations"
	files, err := ioutil.ReadDir(migrationsDir)
	if err != nil {
		return nil, err
	}

	var migrationFiles []string
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".sql" && file.Name() != "run_migrations.sql" {
			migrationFiles = append(migrationFiles, file.Name())
		}
	}

	sort.Strings(migrationFiles)
	return migrationFiles, nil
}

func getAppliedMigrations(db *sql.DB) (map[string]bool, error) {
	query := "SELECT version FROM schema_migrations"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}

	return applied, nil
}

func getVersionFromFilename(filename string) string {
	// Extract version from filename like "001_create_users_table.sql"
	if len(filename) >= 3 {
		return filename[:3]
	}
	return filename
}

func runMigrationFile(db *sql.DB, filename string) error {
	filepath := filepath.Join("migrations", filename)
	content, err := ioutil.ReadFile(filepath)
	if err != nil {
		return err
	}

	_, err = db.Exec(string(content))
	return err
}

func recordMigration(db *sql.DB, version string) error {
	query := "INSERT INTO schema_migrations (version) VALUES ($1)"
	_, err := db.Exec(query, version)
	return err
}

func showMigrationStatus(db *sql.DB) {
	// Create migrations table if it doesn't exist
	createMigrationsTable(db)

	migrationFiles, err := getMigrationFiles()
	if err != nil {
		log.Fatalf("Failed to get migration files: %v", err)
	}

	appliedMigrations, err := getAppliedMigrations(db)
	if err != nil {
		log.Fatalf("Failed to get applied migrations: %v", err)
	}

	fmt.Println("Migration Status:")
	fmt.Println("================")

	for _, file := range migrationFiles {
		version := getVersionFromFilename(file)
		status := "PENDING"
		if _, applied := appliedMigrations[version]; applied {
			status = "APPLIED"
		}
		fmt.Printf("%-8s %s\n", status, file)
	}
}

func createMigration(name string) {
	// Get next migration number
	migrationFiles, err := getMigrationFiles()
	if err != nil {
		log.Fatalf("Failed to get migration files: %v", err)
	}

	nextNumber := 1
	if len(migrationFiles) > 0 {
		lastFile := migrationFiles[len(migrationFiles)-1]
		lastNumber := getVersionFromFilename(lastFile)
		fmt.Sscanf(lastNumber, "%d", &nextNumber)
		nextNumber++
	}

	filename := fmt.Sprintf("migrations/%03d_%s.sql", nextNumber, name)

	template := fmt.Sprintf(`-- Migration: %s
-- Created: %s

-- Add your SQL statements here

`, name, "now")

	if err := ioutil.WriteFile(filename, []byte(template), 0644); err != nil {
		log.Fatalf("Failed to create migration file: %v", err)
	}

	fmt.Printf("Created migration file: %s\n", filename)
}
