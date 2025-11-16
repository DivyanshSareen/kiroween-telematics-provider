#!/bin/bash

# Fleet Authentication Service - Database Configuration Validation Script

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}Fleet Authentication Service - Database Configuration Validation${NC}"
echo "=================================================================="

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
    echo -e "${GREEN}✓ Loaded environment variables from .env file${NC}"
else
    echo -e "${YELLOW}⚠ No .env file found, using system environment variables${NC}"
fi

echo ""
echo "Validating database configuration..."

# Check DATABASE_URL
if [ -z "$DATABASE_URL" ]; then
    echo -e "${RED}❌ DATABASE_URL is not set${NC}"
    echo "   Please set DATABASE_URL in your .env file"
    echo "   Example: DATABASE_URL=postgres://user:password@localhost:5432/fleet_db"
    exit 1
else
    echo -e "${GREEN}✓ DATABASE_URL is configured${NC}"
    
    # Parse DATABASE_URL to extract components
    if [[ $DATABASE_URL =~ postgres://([^:]+):([^@]+)@([^:]+):([0-9]+)/(.+) ]]; then
        DB_USER="${BASH_REMATCH[1]}"
        DB_HOST="${BASH_REMATCH[3]}"
        DB_PORT="${BASH_REMATCH[4]}"
        DB_NAME="${BASH_REMATCH[5]}"
        
        echo "   Host: $DB_HOST"
        echo "   Port: $DB_PORT"
        echo "   Database: $DB_NAME"
        echo "   User: $DB_USER"
    fi
fi

echo ""
echo "Testing database connection..."

# Test database connection using Go
if go run -c "
package main

import (
    \"database/sql\"
    \"fmt\"
    \"os\"
    _ \"github.com/lib/pq\"
)

func main() {
    db, err := sql.Open(\"postgres\", os.Getenv(\"DATABASE_URL\"))
    if err != nil {
        fmt.Printf(\"Failed to open connection: %v\n\", err)
        os.Exit(1)
    }
    defer db.Close()
    
    if err := db.Ping(); err != nil {
        fmt.Printf(\"Failed to ping database: %v\n\", err)
        os.Exit(1)
    }
    
    fmt.Println(\"Database connection successful\")
}
" 2>/dev/null; then
    echo -e "${GREEN}✓ Database connection successful${NC}"
else
    echo -e "${RED}❌ Database connection failed${NC}"
    echo "   Please check your DATABASE_URL and ensure the database server is running"
    exit 1
fi

echo ""
echo "Checking database schema..."

# Check if required tables exist
REQUIRED_TABLES=("users" "audit_events" "schema_migrations")
MISSING_TABLES=()

for table in "${REQUIRED_TABLES[@]}"; do
    if psql "$DATABASE_URL" -t -c "SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_schema = 'public' AND table_name = '$table');" 2>/dev/null | grep -q "t"; then
        echo -e "${GREEN}✓ Table '$table' exists${NC}"
    else
        echo -e "${YELLOW}⚠ Table '$table' does not exist${NC}"
        MISSING_TABLES+=("$table")
    fi
done

if [ ${#MISSING_TABLES[@]} -gt 0 ]; then
    echo ""
    echo -e "${YELLOW}Missing tables detected. Run migrations to create them:${NC}"
    echo "  ./migrate.sh up"
else
    echo ""
    echo -e "${GREEN}✅ All required tables exist${NC}"
fi

echo ""
echo "Database configuration validation complete!"

# Check migration status
echo ""
echo "Checking migration status..."
./migrate.sh status

echo ""
echo -e "${BLUE}Next steps:${NC}"
echo "1. If tables are missing, run: ./migrate.sh up"
echo "2. To check database health: ./migrate.sh health"
echo "3. To start the service: go run cmd/server/main.go"