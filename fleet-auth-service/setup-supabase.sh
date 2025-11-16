#!/bin/bash

# Fleet Authentication Service - Supabase Setup Script
# This script helps configure Supabase integration for the authentication service

set -e

echo "Fleet Authentication Service - Supabase Setup"
echo "=============================================="

# Check if .env file exists
if [ ! -f .env ]; then
    echo "Creating .env file from template..."
    cp .env.example .env
    echo "✓ Created .env file"
else
    echo "✓ .env file already exists"
fi

echo ""
echo "Supabase Configuration Steps:"
echo "1. Create a new Supabase project at https://supabase.com/dashboard"
echo "2. Go to Settings > API in your Supabase dashboard"
echo "3. Copy the following values to your .env file:"
echo ""
echo "   - Project URL (SUPABASE_URL)"
echo "   - anon/public key (SUPABASE_ANON_KEY)"
echo "   - service_role/secret key (SUPABASE_SERVICE_ROLE_KEY)"
echo ""
echo "4. Go to Settings > Database and copy the connection string to DATABASE_URL"
echo "5. Generate a secure JWT secret (minimum 32 characters) for JWT_SECRET"
echo ""

# Check if required environment variables are set
echo "Checking current configuration..."

# Source .env file
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Check each required variable
check_var() {
    local var_name=$1
    local var_value=${!var_name}
    
    if [ -z "$var_value" ] || [[ "$var_value" == *"your-"* ]]; then
        echo "❌ $var_name: Not configured"
        return 1
    else
        echo "✓ $var_name: Configured"
        return 0
    fi
}

echo ""
all_configured=true

check_var "SUPABASE_URL" || all_configured=false
check_var "SUPABASE_ANON_KEY" || all_configured=false
check_var "SUPABASE_SERVICE_ROLE_KEY" || all_configured=false
check_var "JWT_SECRET" || all_configured=false
check_var "DATABASE_URL" || all_configured=false

echo ""

if [ "$all_configured" = true ]; then
    echo "✅ All Supabase configuration is complete!"
    echo ""
    echo "Next steps:"
    echo "1. Run database migrations: ./migrate.sh up"
    echo "2. Start the authentication service: go run cmd/server/main.go"
else
    echo "⚠️  Please configure the missing environment variables in .env file"
    echo ""
    echo "You can generate a secure JWT secret with:"
    echo "openssl rand -base64 32"
    echo ""
    echo "After configuration, run this script again to verify setup."
fi

echo ""
echo "For more information, see the README.md file."