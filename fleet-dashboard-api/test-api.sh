#!/bin/bash

# Fleet Dashboard API Test Script
# Tests all endpoints and validates responses

set -e

# Configuration
BASE_URL="${API_BASE_URL:-http://localhost:8080}"
FLEET_ID="${TEST_FLEET_ID:-50001}"
VEHICLE_ID="${TEST_VEHICLE_ID:-12345}"
DRIVER_ID="${TEST_DRIVER_ID:-67890}"
TRIP_ID="${TEST_TRIP_ID:-4585520253229274709}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test counters
TESTS_RUN=0
TESTS_PASSED=0
TESTS_FAILED=0

# Function to print section headers
print_header() {
    echo -e "\n${BLUE}========================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}========================================${NC}\n"
}

# Function to print test results
print_test() {
    local test_name="$1"
    local status="$2"
    local message="$3"
    
    TESTS_RUN=$((TESTS_RUN + 1))
    
    if [ "$status" = "PASS" ]; then
        echo -e "${GREEN}✓ PASS${NC} - $test_name"
        TESTS_PASSED=$((TESTS_PASSED + 1))
    else
        echo -e "${RED}✗ FAIL${NC} - $test_name"
        if [ -n "$message" ]; then
            echo -e "  ${RED}Error: $message${NC}"
        fi
        TESTS_FAILED=$((TESTS_FAILED + 1))
    fi
}

# Function to test an endpoint
test_endpoint() {
    local name="$1"
    local url="$2"
    local expected_status="${3:-200}"
    local check_json="${4:-true}"
    
    echo -e "${YELLOW}Testing:${NC} $name"
    echo -e "${YELLOW}URL:${NC} $url"
    
    # Make request and capture response
    response=$(curl -s -w "\n%{http_code}" "$url")
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    # Check HTTP status code
    if [ "$http_code" != "$expected_status" ]; then
        print_test "$name" "FAIL" "Expected status $expected_status, got $http_code"
        echo -e "${YELLOW}Response:${NC} $body\n"
        return 1
    fi
    
    # Check if response is valid JSON
    if [ "$check_json" = "true" ]; then
        if ! echo "$body" | jq empty 2>/dev/null; then
            print_test "$name" "FAIL" "Response is not valid JSON"
            echo -e "${YELLOW}Response:${NC} $body\n"
            return 1
        fi
    fi
    
    print_test "$name" "PASS"
    echo -e "${YELLOW}Response preview:${NC}"
    echo "$body" | jq -C '.' 2>/dev/null | head -20
    echo ""
    
    return 0
}

# Function to test endpoint with field validation
test_endpoint_with_fields() {
    local name="$1"
    local url="$2"
    local required_fields="$3"
    
    echo -e "${YELLOW}Testing:${NC} $name"
    echo -e "${YELLOW}URL:${NC} $url"
    
    response=$(curl -s -w "\n%{http_code}" "$url")
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    # Check HTTP status
    if [ "$http_code" != "200" ]; then
        print_test "$name" "FAIL" "Expected status 200, got $http_code"
        return 1
    fi
    
    # Validate JSON
    if ! echo "$body" | jq empty 2>/dev/null; then
        print_test "$name" "FAIL" "Response is not valid JSON"
        return 1
    fi
    
    # Check required fields
    local missing_fields=""
    for field in $required_fields; do
        if ! echo "$body" | jq -e "$field" >/dev/null 2>&1; then
            missing_fields="$missing_fields $field"
        fi
    done
    
    if [ -n "$missing_fields" ]; then
        print_test "$name" "FAIL" "Missing required fields:$missing_fields"
        return 1
    fi
    
    print_test "$name" "PASS"
    echo -e "${YELLOW}Response preview:${NC}"
    echo "$body" | jq -C '.' 2>/dev/null | head -20
    echo ""
    
    return 0
}

# Main test execution
main() {
    print_header "Fleet Dashboard API Test Suite"
    echo "Base URL: $BASE_URL"
    echo "Fleet ID: $FLEET_ID"
    echo "Vehicle ID: $VEHICLE_ID"
    echo "Driver ID: $DRIVER_ID"
    echo "Trip ID: $TRIP_ID"
    
    # Check if server is running
    print_header "1. Server Health Check"
    if ! curl -s -f "$BASE_URL/health" > /dev/null; then
        echo -e "${RED}ERROR: Server is not responding at $BASE_URL${NC}"
        echo "Please ensure the server is running with: go run cmd/server/main.go"
        exit 1
    fi
    
    test_endpoint_with_fields \
        "Health Check" \
        "$BASE_URL/health" \
        ".status"
    
    # Fleet Overview Tests
    print_header "2. Fleet Overview Endpoint"
    
    test_endpoint_with_fields \
        "Fleet Overview - Basic" \
        "$BASE_URL/api/fleet/overview?fleet_id=$FLEET_ID" \
        ".total_vehicles .active_vehicles .inactive_vehicles .active_drivers .total_trips"
    
    test_endpoint_with_fields \
        "Fleet Overview - With Date Range" \
        "$BASE_URL/api/fleet/overview?fleet_id=$FLEET_ID&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z" \
        ".total_vehicles .time_range.start_date .time_range.end_date"
    
    # Vehicle Tests
    print_header "3. Vehicle Endpoints"
    
    test_endpoint_with_fields \
        "Vehicle List - Default Pagination" \
        "$BASE_URL/api/vehicles?fleet_id=$FLEET_ID" \
        ".vehicles .pagination.page .pagination.page_size .pagination.total_items"
    
    test_endpoint_with_fields \
        "Vehicle List - Custom Pagination" \
        "$BASE_URL/api/vehicles?fleet_id=$FLEET_ID&page=1&page_size=10" \
        ".vehicles .pagination"
    
    test_endpoint_with_fields \
        "Vehicle Details" \
        "$BASE_URL/api/vehicles/$VEHICLE_ID" \
        ".vehicle.id .vehicle.name .trip_history"
    
    test_endpoint_with_fields \
        "Vehicle Details - With Date Range" \
        "$BASE_URL/api/vehicles/$VEHICLE_ID?start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z" \
        ".vehicle .trip_history"
    
    # Trip Tests
    print_header "4. Trip Endpoints"
    
    test_endpoint_with_fields \
        "Trip Analytics" \
        "$BASE_URL/api/trips/analytics?fleet_id=$FLEET_ID" \
        ".total_distance_km .total_duration_hours .average_distance_km .trip_count"
    
    test_endpoint_with_fields \
        "Trip Analytics - With Date Range" \
        "$BASE_URL/api/trips/analytics?fleet_id=$FLEET_ID&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z" \
        ".time_range.start_date .time_range.end_date"
    
    test_endpoint \
        "Recent Trips - Default" \
        "$BASE_URL/api/trips/recent?fleet_id=$FLEET_ID"
    
    test_endpoint \
        "Recent Trips - With Limit" \
        "$BASE_URL/api/trips/recent?fleet_id=$FLEET_ID&limit=10"
    
    test_endpoint \
        "Recent Trips - Filter by Vehicle" \
        "$BASE_URL/api/trips/recent?fleet_id=$FLEET_ID&vehicle_id=$VEHICLE_ID&limit=5"
    
    test_endpoint \
        "Recent Trips - Filter by Driver" \
        "$BASE_URL/api/trips/recent?fleet_id=$FLEET_ID&driver_id=$DRIVER_ID&limit=5"
    
    test_endpoint_with_fields \
        "Trip Details" \
        "$BASE_URL/api/trips/$TRIP_ID" \
        ".id .vehicle_id .driver_id .start_time .end_time .distance_km .route"
    
    # Driver Tests
    print_header "5. Driver Performance Endpoint"
    
    test_endpoint \
        "Driver Performance - Default" \
        "$BASE_URL/api/drivers/performance?fleet_id=$FLEET_ID"
    
    test_endpoint \
        "Driver Performance - Sort by Distance" \
        "$BASE_URL/api/drivers/performance?fleet_id=$FLEET_ID&sort_by=distance&order=desc"
    
    test_endpoint \
        "Driver Performance - Sort by Average Speed" \
        "$BASE_URL/api/drivers/performance?fleet_id=$FLEET_ID&sort_by=avg_speed&order=asc"
    
    test_endpoint \
        "Driver Performance - With Date Range" \
        "$BASE_URL/api/drivers/performance?fleet_id=$FLEET_ID&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"
    
    # Error Handling Tests
    print_header "6. Error Handling Tests"
    
    test_endpoint \
        "Invalid Vehicle ID (404)" \
        "$BASE_URL/api/vehicles/999999" \
        "404"
    
    test_endpoint \
        "Invalid Trip ID (404)" \
        "$BASE_URL/api/trips/999999" \
        "404"
    
    test_endpoint \
        "Missing Fleet ID (400)" \
        "$BASE_URL/api/fleet/overview" \
        "400"
    
    test_endpoint \
        "Invalid Date Format (400)" \
        "$BASE_URL/api/fleet/overview?fleet_id=$FLEET_ID&start_date=invalid-date" \
        "400"
    
    # Summary
    print_header "Test Summary"
    echo -e "Total Tests: ${BLUE}$TESTS_RUN${NC}"
    echo -e "Passed: ${GREEN}$TESTS_PASSED${NC}"
    echo -e "Failed: ${RED}$TESTS_FAILED${NC}"
    
    if [ $TESTS_FAILED -eq 0 ]; then
        echo -e "\n${GREEN}All tests passed! ✓${NC}\n"
        exit 0
    else
        echo -e "\n${RED}Some tests failed. Please review the output above.${NC}\n"
        exit 1
    fi
}

# Run main function
main
