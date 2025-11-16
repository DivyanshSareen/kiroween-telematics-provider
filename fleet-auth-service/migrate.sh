#!/bin/bash

# Fleet Authentication Service Database Migration Script

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Check if DATABASE_URL is set
if [ -z "$DATABASE_URL" ]; then
    echo -e "${RED}Error: DATABASE_URL environment variable is not set${NC}"
    echo "Please set it in your .env file or export it directly"
    echo ""
    echo "Example:"
    echo "  DATABASE_URL=postgres://user:password@localhost:5432/fleet_db"
    exit 1
fi

# Default command is 'up'
COMMAND=${1:-up}

echo -e "${BLUE}Fleet Authentication Service - Database Migration Tool${NC}"
echo "======================================================"

case $COMMAND in
    "up")
        echo -e "${GREEN}Running database migrations...${NC}"
        go run cmd/migrate/main.go up
        ;;
    "status")
        echo -e "${BLUE}Checking migration status...${NC}"
        go run cmd/migrate/main.go status
        ;;
    "create")
        if [ -z "$2" ]; then
            echo -e "${RED}Usage: ./migrate.sh create <migration_name>${NC}"
            echo ""
            echo "Example:"
            echo "  ./migrate.sh create add_user_preferences"
            exit 1
        fi
        echo -e "${GREEN}Creating new migration: $2${NC}"
        go run cmd/migrate/main.go create $2
        ;;
    "health")
        echo -e "${BLUE}Checking database health...${NC}"
        go run cmd/migrate/main.go health
        ;;
    "psql")
        echo -e "${YELLOW}Running migrations using psql...${NC}"
        if command -v psql >/dev/null 2>&1; then
            psql "$DATABASE_URL" -f migrations/run_migrations.sql
        else
            echo -e "${RED}Error: psql command not found${NC}"
            echo "Please install PostgreSQL client tools or use 'up' command instead"
            exit 1
        fi
        ;;
    "reset")
        echo -e "${YELLOW}WARNING: This will drop all tables and re-run migrations${NC}"
        read -p "Are you sure? (y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            echo -e "${RED}Resetting database...${NC}"
            go run cmd/migrate/main.go reset
        else
            echo "Reset cancelled"
        fi
        ;;
    "help")
        echo -e "${BLUE}Fleet Authentication Service Migration Tool${NC}"
        echo ""
        echo "Usage: ./migrate.sh [command]"
        echo ""
        echo "Commands:"
        echo "  up      Run all pending migrations (default)"
        echo "  status  Show migration status with details"
        echo "  create  Create a new migration file"
        echo "  health  Check database connection and health"
        echo "  psql    Run migrations using psql directly"
        echo "  reset   Drop all tables and re-run migrations (DANGEROUS)"
        echo "  help    Show this help message"
        echo ""
        echo "Examples:"
        echo "  ./migrate.sh up"
        echo "  ./migrate.sh status"
        echo "  ./migrate.sh create add_user_preferences"
        echo "  ./migrate.sh health"
        echo ""
        echo "Environment Variables:"
        echo "  DATABASE_URL    PostgreSQL connection string (required)"
        echo ""
        ;;
    *)
        echo -e "${RED}Unknown command: $COMMAND${NC}"
        echo "Run './migrate.sh help' for usage information"
        exit 1
        ;;
esac