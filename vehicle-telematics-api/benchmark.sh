#!/bin/bash

# Vehicle Telematics API Benchmark Script

echo "Building benchmark tool..."
go build -o bin/benchmark cmd/benchmark/main.go

echo -e "\n========================================="
echo "Test 1: Single Requests (100 requests, 10 concurrent)"
echo "========================================="
./bin/benchmark -requests 100 -concurrent 10

echo -e "\n========================================="
echo "Test 2: Single Requests (1000 requests, 50 concurrent)"
echo "========================================="
./bin/benchmark -requests 1000 -concurrent 50

echo -e "\n========================================="
echo "Test 3: Batch Requests (100 batches of 10, 10 concurrent)"
echo "========================================="
./bin/benchmark -requests 100 -concurrent 10 -use-batch -batch 10

echo -e "\n========================================="
echo "Test 4: Batch Requests (100 batches of 50, 10 concurrent)"
echo "========================================="
./bin/benchmark -requests 100 -concurrent 10 -use-batch -batch 50

echo -e "\n========================================="
echo "Test 5: High Concurrency (500 requests, 100 concurrent)"
echo "========================================="
./bin/benchmark -requests 500 -concurrent 100

echo -e "\nAll benchmark tests completed!"
