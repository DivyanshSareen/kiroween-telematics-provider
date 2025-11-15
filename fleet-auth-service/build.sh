#!/bin/bash

# Build script for Fleet Authentication Service

echo "Building Fleet Authentication Service..."

# Create bin directory if it doesn't exist
mkdir -p bin

# Build the service
go build -o bin/fleet-auth-service cmd/server/main.go

if [ $? -eq 0 ]; then
    echo "Build successful! Binary created at bin/fleet-auth-service"
else
    echo "Build failed!"
    exit 1
fi