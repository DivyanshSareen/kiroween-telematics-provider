# Bug Fixes - PostGIS Point Type Handling

## Issue

The API was returning 500 Internal Server Error for the following endpoints:
- `GET /api/vehicles/{id}` - Vehicle details
- `GET /api/trips/recent` - Recent trips
- `GET /api/trips/{id}` - Trip details

## Root Cause

The database schema uses PostGIS `point` types for location data (`start_location` and `end_location`), but the repository queries were trying to select non-existent columns:
- `start_latitude`
- `start_longitude`
- `end_latitude`
- `end_longitude`

These columns don't exist in the database - the location data is stored as PostGIS geometry points.

## Solution

Updated all repository queries to extract latitude and longitude from PostGIS points using PostGIS functions:
- `ST_Y(t.start_location::geometry)` - extracts latitude from start_location
- `ST_X(t.start_location::geometry)` - extracts longitude from start_location
- `ST_Y(t.end_location::geometry)` - extracts latitude from end_location
- `ST_X(t.end_location::geometry)` - extracts longitude from end_location

## Files Modified

1. **fleet-dashboard-api/internal/repository/vehicle_repository.go**
   - Fixed `GetVehicleTripHistory()` query

2. **fleet-dashboard-api/internal/repository/trip_repository.go**
   - Fixed `GetTripByID()` query
   - Fixed `GetRecentTrips()` query

3. **Test Scripts**
   - Updated default test IDs to use actual data from Supabase:
     - `FLEET_ID=50001` (Downtown Delivery Fleet)
     - `VEHICLE_ID=12345` (Truck-01)
     - `DRIVER_ID=67890` (John Smith)
     - `TRIP_ID=4585520253229274709`

## How to Apply

1. The code has been fixed and compiled successfully
2. **Restart the API server** to apply the changes:
   ```bash
   # Stop the current server (Ctrl+C)
   # Then restart:
   go run cmd/server/main.go
   ```

3. Run the tests to verify:
   ```bash
   ./quick-test.sh
   ```

## Expected Test Results

After restarting the server, all tests should pass:
```
✓ PASS - Health Check
✓ PASS - Fleet Overview
✓ PASS - Vehicle List
✓ PASS - Vehicle Details
✓ PASS - Trip Analytics
✓ PASS - Recent Trips
✓ PASS - Trip Details
✓ PASS - Driver Performance
```

## Database Schema Reference

The trips table uses PostGIS geometry types:
```sql
start_location  point (PostGIS geometry)
end_location    point (PostGIS geometry)
```

Not separate latitude/longitude columns.
