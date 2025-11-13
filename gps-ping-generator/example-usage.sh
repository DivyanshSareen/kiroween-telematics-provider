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
echo "  Vehicle: Truck-01 (ID: 12345)"
echo "  Driver: John Smith (ID: 67890)"
echo ""

./bin/gps-ping-generator \
    -vehicle_id 12345 \
    -driver_id 67890 \
    -start_lat 37.7749 \
    -start_lon -122.4194 \
    -end_lat 37.8044 \
    -end_lon -122.2712

echo ""
echo "Example completed!"
echo ""
echo "To run with different parameters, use:"
echo "  ./bin/gps-ping-generator -vehicle_id <id> -driver_id <id> -start_lat <lat> -start_lon <lon> -end_lat <lat> -end_lon <lon>"
echo ""
echo "Additional examples:"
echo ""
echo "Example 2: Route from New York to Brooklyn (Van-02 / Jane Doe)"
echo "  ./bin/gps-ping-generator -vehicle_id 12346 -driver_id 67891 -start_lat 40.7128 -start_lon -74.0060 -end_lat 40.6782 -end_lon -73.9442"
echo ""
echo "Example 3: Route from Los Angeles to Santa Monica (Truck-03 / Mike Johnson)"
echo "  ./bin/gps-ping-generator -vehicle_id 12347 -driver_id 67892 -start_lat 34.0522 -start_lon -118.2437 -end_lat 34.0195 -end_lon -118.4912"
echo ""
echo "Example 4: Custom telematics API URL"
echo "  ./bin/gps-ping-generator -vehicle_id 12345 -driver_id 67890 -start_lat 37.7749 -start_lon -122.4194 -end_lat 37.8044 -end_lon -122.2712 -telematics_url http://api.example.com:8080"
