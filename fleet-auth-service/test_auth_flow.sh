#!/bin/bash

# Test Fleet Auth Service Flow

BASE_URL="http://localhost:8080"

echo "=== Testing Fleet Auth Service ==="
echo ""

# Step 1: Register Fleet Manager
echo "1. Registering Fleet Manager..."
REGISTER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/register/fleet-manager" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testmanager@fleet.com",
    "password": "SecurePass123!",
    "fleet_name": "Test Fleet",
    "full_name": "Test Manager"
  }')

echo "Register Response:"
echo "$REGISTER_RESPONSE" | jq '.'
echo ""

# Step 2: Login as Fleet Manager
echo "2. Logging in as Fleet Manager..."
LOGIN_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "testmanager@fleet.com",
    "password": "SecurePass123!"
  }')

echo "Login Response:"
echo "$LOGIN_RESPONSE" | jq '.'
echo ""

# Extract access token
ACCESS_TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.access_token')

if [ "$ACCESS_TOKEN" == "null" ] || [ -z "$ACCESS_TOKEN" ]; then
  echo "ERROR: Failed to get access token"
  exit 1
fi

echo "Access Token: $ACCESS_TOKEN"
echo ""

# Step 3: Create Driver
echo "3. Creating Driver Account..."
DRIVER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/users/drivers" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testdriver001",
    "full_name": "Test Driver",
    "phone_number": "+1234567890",
    "vehicle_id": "vehicle-123"
  }')

echo "Driver Creation Response:"
echo "$DRIVER_RESPONSE" | jq '.'
echo ""

# Step 4: List Drivers
echo "4. Listing Drivers..."
LIST_RESPONSE=$(curl -s -X GET "$BASE_URL/api/v1/users/drivers" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

echo "List Drivers Response:"
echo "$LIST_RESPONSE" | jq '.'
echo ""

echo "=== Test Complete ==="
