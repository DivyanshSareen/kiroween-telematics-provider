#!/bin/bash

# Quick API Smoke Test
# Fast validation of all endpoints

BASE_URL="${API_BASE_URL:-http://localhost:8080}"
FLEET_ID="${TEST_FLEET_ID:-50001}"
VEHICLE_ID="${TEST_VEHICLE_ID:-12345}"
TRIP_ID="${TEST_TRIP_ID:-4585520253229274709}"

echo "🚀 Quick API Smoke Test"
echo "Base URL: $BASE_URL"
echo ""

# Check if jq is available
if ! command -v jq &> /dev/null; then
    echo "⚠️  Warning: jq not found. Install for better output formatting."
    echo "   macOS: brew install jq"
    echo ""
fi

# Test function
test() {
    local name="$1"
    local url="$2"
    
    printf "%-40s" "$name..."
    
    response=$(curl -s -w "\n%{http_code}" "$url" 2>/dev/null)
    http_code=$(echo "$response" | tail -n1)
    
    if [ "$http_code" = "200" ]; then
        echo "✓ PASS ($http_code)"
    else
        echo "✗ FAIL ($http_code)"
    fi
}

# Run tests
echo "Testing endpoints:"
echo ""

test "Health Check" "$BASE_URL/health"
test "Fleet Overview" "$BASE_URL/api/fleet/overview?fleet_id=$FLEET_ID"
test "Vehicle List" "$BASE_URL/api/vehicles?fleet_id=$FLEET_ID"
test "Vehicle Details" "$BASE_URL/api/vehicles/$VEHICLE_ID"
test "Trip Analytics" "$BASE_URL/api/trips/analytics?fleet_id=$FLEET_ID"
test "Recent Trips" "$BASE_URL/api/trips/recent?fleet_id=$FLEET_ID"
test "Trip Details" "$BASE_URL/api/trips/$TRIP_ID"
test "Driver Performance" "$BASE_URL/api/drivers/performance?fleet_id=$FLEET_ID"

echo ""
echo "✅ Quick test complete!"
echo ""
echo "For detailed testing, run: ./test-api.sh"
