# API Integration Fixes

## Issues Fixed

### 1. API Base URL Configuration ✅
**Problem**: All API requests were going to the auth service instead of the dashboard API.

**Solution**: 
- Created `.env.local` with separate URLs for auth and dashboard APIs
- Updated `lib/api.js` to route requests based on endpoint pattern:
  - `/auth/*` and `/users/*` → Auth Service
  - `/api/*` → Dashboard API

### 2. GPS Date Format ✅
**Problem**: Date inputs were sending `YYYY-MM-DD` format, but API expects RFC3339 (`YYYY-MM-DDTHH:MM:SSZ`).

**Solution**: Updated `DateRangeSelector` component to convert dates to RFC3339 format before sending to API.

### 3. Map fitBounds Error ✅
**Problem**: `map.fitBounds is not a function` error in tracking map.

**Solution**: Fixed `TrackingMap` component to properly import and use the `FitBounds` component instead of trying to dynamically import `useMap`.

### 4. Driver Table Vehicle Display ✅
**Problem**: Driver table showed "Unassigned" even when vehicle_id was present.

**Solution**: Updated `DriverTable` to display `Vehicle #{vehicle_id}` instead of looking for non-existent `vehicle_name` field (per OpenAPI schema, driver list only returns `vehicle_id`, not `vehicle_name`).

## API Response Format (from OpenAPI Schema)

### Driver List Response
```json
{
  "drivers": [
    {
      "id": "uuid",
      "name": "string",
      "phone_number": "string",
      "vehicle_id": 123,  // Note: vehicle_id only, no vehicle_name
      "is_active": true
    }
  ],
  "pagination": { ... }
}
```

### Driver Details Response
```json
{
  "id": "uuid",
  "name": "string",
  "phone_number": "string",
  "vehicle_id": 123,
  "vehicle_name": "Truck-001",  // vehicle_name IS included in details
  "is_active": true,
  "total_trips": 45,
  "last_location": {
    "latitude": 40.7128,
    "longitude": -74.0060,
    "timestamp": "2024-01-15T08:00:00Z"
  }
}
```

### Vehicle List Response
```json
{
  "vehicles": [
    {
      "id": 1,
      "name": "Truck-001",
      "vin": "1FTFW1E84MFA12345",
      "make": "Ford",
      "model": "F-150",
      "year": 2022,
      "driver_name": "John Doe"  // driver_name IS included in list
    }
  ],
  "pagination": { ... }
}
```

### Trip Details Response
```json
{
  "id": 123,
  "vehicle_id": 1,
  "vehicle_name": "Truck-001",
  "driver_id": "uuid",
  "driver_name": "John Doe",
  "start_time": "2024-01-15T08:00:00Z",
  "end_time": "2024-01-15T10:30:00Z",
  "duration_minutes": 150.0,
  "distance_km": 85.5,
  "max_speed_kmh": 95.2,
  "avg_speed_kmh": 34.2,
  "idle_time_minutes": 15.5,
  "start_location": {
    "latitude": 40.7128,
    "longitude": -74.0060
  },
  "end_location": {
    "latitude": 40.7589,
    "longitude": -73.9851
  },
  "route": [
    { "latitude": 40.7128, "longitude": -74.0060 },
    { "latitude": 40.7589, "longitude": -73.9851 }
  ]
}
```

### GPS Tracking Response
```json
{
  "driver_id": "uuid",
  "driver_name": "John Doe",
  "driver_phone": "+1-555-0123",
  "vehicle_id": 1,
  "vehicle_name": "Truck-001",
  "start_date": "2024-01-15T00:00:00Z",
  "end_date": "2024-01-20T23:59:59Z",
  "gps_points": [
    {
      "latitude": 40.7128,
      "longitude": -74.0060,
      "timestamp": "2024-01-15T08:00:00Z"
    }
  ]
}
```

## 5. Large Integer Precision Loss ✅
**Problem**: Trip IDs (and other large 64-bit integers) were being rounded off by JavaScript, causing detail views to fail.

**Example**: 
- API returns: `2556826512462841216`
- JavaScript converts to: `2556826512462841300` (precision lost!)

**Solution**: Updated `lib/api.js` to intercept JSON responses and convert all integers with 16+ digits to strings before parsing. This preserves the exact value.

**Technical Details**:
- JavaScript's `Number.MAX_SAFE_INTEGER` is `9007199254740991` (16 digits)
- Any integer larger than this loses precision when parsed as a number
- The fix uses regex to wrap large integers in quotes before JSON.parse()
- Pattern: `/:\s*(\d{16,})([,\}\]])/g` → `:"$1"$2`

## Debugging Tools Created

### 1. API Test Page
Navigate to `/dashboard/test-api` to test individual API endpoints and see responses.

### 2. Token Debug Page  
Navigate to `/dashboard/debug-token` to inspect your JWT token claims (fleet_id, role, etc.).

## Remaining Issues

If detail views still don't work, check:
1. JWT token has correct `fleet_id` claim (use `/dashboard/debug-token`)
2. Resources belong to the same fleet as the authenticated user
3. Backend CORS configuration
4. Network connectivity to Render deployment
