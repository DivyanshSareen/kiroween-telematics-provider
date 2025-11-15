# API Testing Guide

This directory contains scripts to test the Fleet Dashboard API endpoints.

> 📖 **For detailed explanations of what each script does internally, see [TEST-SCRIPTS-GUIDE.md](TEST-SCRIPTS-GUIDE.md)**

## Prerequisites

- The API server must be running (`go run cmd/server/main.go`)
- `curl` command-line tool (pre-installed on macOS/Linux)
- `jq` for JSON formatting (optional but recommended)

Install jq on macOS:
```bash
brew install jq
```

## Test Scripts

### 1. Quick Smoke Test (`quick-test.sh`)

Fast validation of all endpoints with simple pass/fail output.

**Usage:**
```bash
./quick-test.sh
```

**Example Output:**
```
🚀 Quick API Smoke Test
Base URL: http://localhost:8080

Testing endpoints:

Health Check                            ✓ PASS (200)
Fleet Overview                          ✓ PASS (200)
Vehicle List                            ✓ PASS (200)
Vehicle Details                         ✓ PASS (200)
Trip Analytics                          ✓ PASS (200)
Recent Trips                            ✓ PASS (200)
Trip Details                            ✓ PASS (200)
Driver Performance                      ✓ PASS (200)

✅ Quick test complete!
```

### 2. Comprehensive Test Suite (`test-api.sh`)

Detailed testing with response validation, field checking, and error handling tests.

**Usage:**
```bash
./test-api.sh
```

**Features:**
- Tests all API endpoints with various parameter combinations
- Validates HTTP status codes
- Checks JSON response structure
- Verifies required fields are present
- Tests error handling (404, 400 responses)
- Provides detailed output with response previews
- Color-coded results

**Example Output:**
```
========================================
Fleet Dashboard API Test Suite
========================================

Base URL: http://localhost:8080
Fleet ID: 1
Vehicle ID: 1

========================================
1. Server Health Check
========================================

Testing: Health Check
URL: http://localhost:8080/health
✓ PASS - Health Check
Response preview:
{
  "status": "healthy",
  "database": "connected"
}

[... more tests ...]

========================================
Test Summary
========================================
Total Tests: 23
Passed: 23
Failed: 0

All tests passed! ✓
```

## Configuration

Both scripts support environment variables for customization:

```bash
# Set custom base URL
export API_BASE_URL=http://localhost:3000

# Set test IDs
export TEST_FLEET_ID=2
export TEST_VEHICLE_ID=5
export TEST_DRIVER_ID=3
export TEST_TRIP_ID=100

# Run tests
./test-api.sh
```

## Manual Testing with curl

You can also test endpoints manually using curl commands from the README.md.

### Examples:

```bash
# Test health endpoint
curl http://localhost:8080/health | jq

# Test fleet overview
curl "http://localhost:8080/api/fleet/overview?fleet_id=1" | jq

# Test with date range
curl "http://localhost:8080/api/trips/analytics?fleet_id=1&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z" | jq

# Test error handling
curl "http://localhost:8080/api/vehicles/999999" | jq
```

## Troubleshooting

### Server Not Running

If you get connection errors:
```
ERROR: Server is not responding at http://localhost:8080
```

Start the server:
```bash
go run cmd/server/main.go
```

### Invalid Test IDs

If tests fail with 404 errors, the test IDs may not exist in your database. Update them:

```bash
export TEST_VEHICLE_ID=1
export TEST_DRIVER_ID=1
export TEST_TRIP_ID=1
./test-api.sh
```

### Database Connection Issues

If the health check fails with database errors, verify your `.env` configuration:
- Check `DATABASE_URL` is correct
- Ensure database is accessible
- Verify credentials are valid

## CI/CD Integration

The test scripts can be integrated into CI/CD pipelines:

```bash
# Start server in background
go run cmd/server/main.go &
SERVER_PID=$!

# Wait for server to start
sleep 2

# Run tests
./test-api.sh

# Capture exit code
TEST_RESULT=$?

# Stop server
kill $SERVER_PID

# Exit with test result
exit $TEST_RESULT
```

## Test Coverage

The test suite covers:

- ✅ Health check endpoint
- ✅ Fleet overview (with/without date ranges)
- ✅ Vehicle list (pagination)
- ✅ Vehicle details (with trip history)
- ✅ Trip analytics (with date ranges)
- ✅ Recent trips (with filters)
- ✅ Trip details (with route data)
- ✅ Driver performance (with sorting)
- ✅ Error responses (404, 400)
- ✅ JSON response validation
- ✅ Required field verification
