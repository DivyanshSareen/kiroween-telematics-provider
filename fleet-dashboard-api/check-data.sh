#!/bin/bash

# Database Data Checker
# Helps verify that the database has the necessary data for testing

BASE_URL="${API_BASE_URL:-http://localhost:8080}"
FLEET_ID="${TEST_FLEET_ID:-50001}"

echo "🔍 Fleet Dashboard API - Data Checker"
echo "======================================"
echo ""

# Check if server is running
if ! curl -s -f "$BASE_URL/health" > /dev/null 2>&1; then
    echo "❌ Server is not running at $BASE_URL"
    echo "   Start it with: go run cmd/server/main.go"
    exit 1
fi

echo "✅ Server is running"
echo ""

# Check fleet overview
echo "📊 Checking Fleet Data (Fleet ID: $FLEET_ID)..."
response=$(curl -s "$BASE_URL/api/fleet/overview?fleet_id=$FLEET_ID")

if echo "$response" | jq -e '.error' > /dev/null 2>&1; then
    echo "❌ Error fetching fleet data:"
    echo "$response" | jq -r '.message'
    exit 1
fi

total_vehicles=$(echo "$response" | jq -r '.total_vehicles')
active_vehicles=$(echo "$response" | jq -r '.active_vehicles')
total_trips=$(echo "$response" | jq -r '.total_trips')
active_drivers=$(echo "$response" | jq -r '.active_drivers')

echo "   Total Vehicles: $total_vehicles"
echo "   Active Vehicles: $active_vehicles"
echo "   Active Drivers: $active_drivers"
echo "   Total Trips: $total_trips"
echo ""

# Check if we have data
if [ "$total_vehicles" = "0" ]; then
    echo "⚠️  Warning: No vehicles found in fleet $FLEET_ID"
    echo "   The API will work but return empty results"
    echo ""
fi

if [ "$total_trips" = "0" ]; then
    echo "⚠️  Warning: No trips found in fleet $FLEET_ID"
    echo "   Trip-related endpoints will return empty results"
    echo ""
fi

# Get sample IDs for testing
echo "🔑 Sample IDs for Testing:"
echo ""

# Get first vehicle
vehicles=$(curl -s "$BASE_URL/api/vehicles?fleet_id=$FLEET_ID&page=1&page_size=1")
if echo "$vehicles" | jq -e '.vehicles[0]' > /dev/null 2>&1; then
    vehicle_id=$(echo "$vehicles" | jq -r '.vehicles[0].id')
    vehicle_name=$(echo "$vehicles" | jq -r '.vehicles[0].name')
    echo "   Vehicle ID: $vehicle_id ($vehicle_name)"
    echo "   Test with: curl \"$BASE_URL/api/vehicles/$vehicle_id\""
else
    echo "   ⚠️  No vehicles available"
fi

# Get first trip
trips=$(curl -s "$BASE_URL/api/trips/recent?fleet_id=$FLEET_ID&limit=1")
if echo "$trips" | jq -e '.[0]' > /dev/null 2>&1; then
    trip_id=$(echo "$trips" | jq -r '.[0].id')
    echo "   Trip ID: $trip_id"
    echo "   Test with: curl \"$BASE_URL/api/trips/$trip_id\""
else
    echo "   ⚠️  No trips available"
fi

# Get first driver from performance
drivers=$(curl -s "$BASE_URL/api/drivers/performance?fleet_id=$FLEET_ID")
if echo "$drivers" | jq -e '.[0]' > /dev/null 2>&1; then
    driver_id=$(echo "$drivers" | jq -r '.[0].driver_id')
    driver_name=$(echo "$drivers" | jq -r '.[0].driver_name')
    echo "   Driver ID: $driver_id ($driver_name)"
    echo "   Test with: curl \"$BASE_URL/api/trips/recent?fleet_id=$FLEET_ID&driver_id=$driver_id\""
else
    echo "   ⚠️  No drivers available"
fi

echo ""
echo "💡 Tip: Export these IDs for testing:"
if [ -n "$vehicle_id" ]; then
    echo "   export TEST_VEHICLE_ID=$vehicle_id"
fi
if [ -n "$trip_id" ]; then
    echo "   export TEST_TRIP_ID=$trip_id"
fi
if [ -n "$driver_id" ]; then
    echo "   export TEST_DRIVER_ID=$driver_id"
fi

echo ""
echo "✅ Data check complete!"
echo ""
echo "Run tests with: ./test-api.sh"
