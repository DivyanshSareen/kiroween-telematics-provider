#!/bin/bash

# GPS Ping Generator Build Script

set -e

echo "Building GPS Ping Generator..."

# Navigate to the project directory
cd "$(dirname "$0")"

# Build the binary
go build -o bin/gps-ping-generator ./cmd/generator

echo "Build complete! Binary created at: bin/gps-ping-generator"
echo ""
echo "To run the generator, use:"
echo "  ./bin/gps-ping-generator -vehicle_id <id> -driver_id <id> -start_lat <lat> -start_lon <lon> -end_lat <lat> -end_lon <lon>"
echo ""
echo "Or run the example script:"
echo "  ./example-usage.sh"
