#!/bin/bash

# Vehicle Telematics API - Test Requests
# Make sure the server is running: go run cmd/server/main.go

BASE_URL="http://localhost:8080"

echo "========================================="
echo "1. Health Check"
echo "========================================="
curl -X GET "$BASE_URL/health"
echo -e "\n\n"

echo "========================================="
echo "2. Single GPS Ping (Valid)"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id": 12345,
    "driver_id": 67890,
    "latitude": 37.7749,
    "longitude": -122.4194,
    "timestamp": "2025-11-12T10:30:00Z"
  }'
echo -e "\n\n"

echo "========================================="
echo "3. Batch GPS Pings (Valid)"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "vehicle_id": 12345,
      "driver_id": 67890,
      "latitude": 37.7749,
      "longitude": -122.4194,
      "timestamp": "2025-11-12T10:30:00Z"
    },
    {
      "vehicle_id": 12346,
      "driver_id": 67891,
      "latitude": 37.7850,
      "longitude": -122.4294,
      "timestamp": "2025-11-12T10:31:00Z"
    },
    {
      "vehicle_id": 12347,
      "driver_id": 67892,
      "latitude": 37.7950,
      "longitude": -122.4394,
      "timestamp": "2025-11-12T10:32:00Z"
    }
  ]'
echo -e "\n\n"

echo "========================================="
echo "4. Missing Required Field (driver_id)"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id": 12345,
    "latitude": 37.7749,
    "longitude": -122.4194,
    "timestamp": "2025-11-12T10:30:00Z"
  }'
echo -e "\n\n"

echo "========================================="
echo "5. Invalid Latitude (Out of Range)"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id": 12345,
    "driver_id": 67890,
    "latitude": 95.0,
    "longitude": -122.4194,
    "timestamp": "2025-11-12T10:30:00Z"
  }'
echo -e "\n\n"

echo "========================================="
echo "6. Invalid Longitude (Out of Range)"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id": 12345,
    "driver_id": 67890,
    "latitude": 37.7749,
    "longitude": -200.0,
    "timestamp": "2025-11-12T10:30:00Z"
  }'
echo -e "\n\n"

echo "========================================="
echo "7. Invalid Vehicle ID (Negative)"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id": -1,
    "driver_id": 67890,
    "latitude": 37.7749,
    "longitude": -122.4194,
    "timestamp": "2025-11-12T10:30:00Z"
  }'
echo -e "\n\n"

echo "========================================="
echo "8. Malformed JSON"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '{"vehicle_id": 12345'
echo -e "\n\n"

echo "========================================="
echo "9. Empty Batch"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '[]'
echo -e "\n\n"

echo "========================================="
echo "10. Non-existent Vehicle/Driver (Foreign Key)"
echo "========================================="
curl -X POST "$BASE_URL/api/gps" \
  -H "Content-Type: application/json" \
  -d '{
    "vehicle_id": 99999,
    "driver_id": 99999,
    "latitude": 37.7749,
    "longitude": -122.4194,
    "timestamp": "2025-11-12T10:30:00Z"
  }'
echo -e "\n\n"

echo "========================================="
echo "All tests completed!"
echo "========================================="
