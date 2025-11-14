#!/bin/bash

# Build script for Trip Insights Service

set -e

echo "Building Trip Insights Service..."

# Create bin directory if it doesn't exist
mkdir -p bin

# Build the binary
go build -o bin/trip-insights-service cmd/trip-insights-service/main.go

echo "Build complete: bin/trip-insights-service"
echo ""
echo "To run the service:"
echo "  ./bin/trip-insights-service"
echo ""
echo "To run in reprocessing mode:"
echo "  ./bin/trip-insights-service --reprocess --start-time=2024-01-01T00:00:00Z --end-time=2024-01-31T23:59:59Z"
