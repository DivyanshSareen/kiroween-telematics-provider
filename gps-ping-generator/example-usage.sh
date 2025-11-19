#!/bin/bash

# GPS Ping Generator Example Usage Script
# This script demonstrates how to run the GPS ping generator with sample parameters

set -e

# Build the binary if it doesn't exist
if [ ! -f "bin/gps-ping-generator" ]; then
    echo "Binary not found. Building..."
    ./build.sh
    echo ""
fi

echo "Running GPS Ping Generator with example parameters..."
echo ""
echo "Example 1: Route from San Francisco to Oakland"
echo "  Start: San Francisco (37.7749, -122.4194)"
echo "  End: Oakland (37.8044, -122.2712)"
echo "  Vehicle: Truck-01 (ID: 8165418446182294866)"
echo "  User: John Smith (ID: a783c24f-e7fb-4346-8e75-0b653879e159)"
echo ""

./bin/gps-ping-generator \
    -vehicle_id "8165418446182294866" \
    -user_id "a783c24f-e7fb-4346-8e75-0b653879e159" \
    -start_lat 37.7749 \
    -start_lon -122.4194 \
    -end_lat 37.8044 \
    -end_lon -122.2712

echo ""
echo "Example completed!"
echo ""
echo "To run with different parameters, use:"
echo "  ./bin/gps-ping-generator -vehicle_id <id> -user_id <id> -start_lat <lat> -start_lon <lon> -end_lat <lat> -end_lon <lon>"
echo ""
echo "Note: vehicle_id and user_id can be UUIDs or numeric IDs"
echo ""
echo "Additional examples:"
echo ""
echo "Example 2: Route from New York to Brooklyn (with UUID user_id)"
echo "  ./bin/gps-ping-generator -vehicle_id \"8165418446182294867\" -user_id \"b894d35f-f8fc-5b57-c6ag-442d94818c60\" -start_lat 40.7128 -start_lon -74.0060 -end_lat 40.6782 -end_lon -73.9442"
echo ""
echo "Example 3: Route from Los Angeles to Santa Monica"
echo "  ./bin/gps-ping-generator -vehicle_id \"8165418446182294868\" -user_id \"c905e46g-g9gd-6c68-d7bh-553e05929d71\" -start_lat 34.0522 -start_lon -118.2437 -end_lat 34.0195 -end_lon -118.4912"
echo ""
echo "Example 4: Custom telematics API URL with auth token"
echo "  ./bin/gps-ping-generator -vehicle_id \"8165418446182294866\" -user_id \"a783c24f-e7fb-4346-8e75-0b653879e159\" -start_lat 37.7749 -start_lon -122.4194 -end_lat 37.8044 -end_lon -122.2712 -telematics_url \"https://vehicle-telematics-api.onrender.com\" -auth_token \"your-jwt-token\""
