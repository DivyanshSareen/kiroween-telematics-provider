# API Routing Changes

## Overview

This document describes the routing changes made to the Fleet Dashboard API to align with the enhanced dashboard endpoints specification.

## Active Endpoints

The API now exposes exactly 8 endpoints (7 dashboard endpoints + 1 health check):

### Health Check (No Authentication)
- `GET /health` - Returns API health status and database connectivity

### Driver Endpoints (Fleet Manager Authentication Required)
- `GET /api/drivers` - List all drivers with pagination
  - Query params: `page` (optional, default: 1), `page_size` (optional, default: 20, max: 100)
  - Returns: Paginated list of drivers with basic information
  
- `GET /api/drivers/{id}` - Get detailed driver information
  - Path param: `id` (driver UUID)
  - Returns: Driver details including vehicle assignment, trip count, last location
  
- `GET /api/drivers/{id}/gps-tracking` - Get GPS tracking data for date range
  - Path param: `id` (driver UUID)
  - Query params: `start_date` (ISO 8601), `end_date` (ISO 8601)
  - Returns: GPS tracking points for the specified date range (max 5 days)

### Vehicle Endpoints (Fleet Manager Authentication Required)
- `GET /api/vehicles` - List all vehicles with pagination
  - Query params: `page` (optional, default: 1), `page_size` (optional, default: 20, max: 100)
  - Returns: Paginated list of vehicles with basic information
  
- `GET /api/vehicles/{id}` - Get detailed vehicle information
  - Path param: `id` (vehicle ID)
  - Returns: Vehicle details including driver assignment, trip count, last location

### Trip Endpoints (Fleet Manager Authentication Required)
- `GET /api/trips` - List all trips with pagination (sorted by most recent)
  - Query params: `page` (optional, default: 1), `page_size` (optional, default: 20, max: 100)
  - Returns: Paginated list of trips sorted by start_time descending
  
- `GET /api/trips/{id}` - Get detailed trip information including route
  - Path param: `id` (trip ID)
  - Returns: Complete trip details with metrics, route polyline, and location data

## Removed Endpoints

The following endpoints have been removed as they are not required by the frontend dashboard:

### Fleet Endpoints (Removed)
- ~~`GET /api/fleet/overview`~~ - Replaced by individual driver/vehicle/trip endpoints

### Trip Endpoints (Removed)
- ~~`GET /api/trips/analytics`~~ - Analytics functionality not needed by current frontend
- ~~`GET /api/trips/recent`~~ - Replaced by paginated `/api/trips` endpoint

## Authentication & Authorization

All endpoints except `/health` require:
1. **JWT Token**: Valid JWT token in `Authorization: Bearer <token>` header
2. **Fleet Manager Role**: User must have `fleet_manager` role in JWT claims
3. **Fleet Isolation**: All data is automatically filtered by `fleet_id` from JWT claims

### JWT Claims Structure
```json
{
  "user_id": "uuid-string",
  "role": "fleet_manager",
  "fleet_id": 123,
  "exp": 1234567890,
  "iat": 1234567890
}
```

### Error Responses
- `401 Unauthorized` - Missing or invalid JWT token
- `403 Forbidden` - User does not have fleet_manager role
- `404 Not Found` - Resource not found or belongs to different fleet

## Middleware Chain

All requests flow through the following middleware chain:

```
Request → CORS → Logging → Auth (JWT + Role) → Handler → Response
```

- **CORS Middleware**: Handles cross-origin requests based on configured allowed origins
- **Logging Middleware**: Logs all requests with method, path, and response time
- **Auth Middleware**: Validates JWT token, checks fleet_manager role, extracts fleet_id

## Implementation Details

### Route Registration Order
Routes are registered in the following order to ensure proper path matching:
1. Health check (exact match)
2. Driver list (exact match `/api/drivers`)
3. Driver details and GPS tracking (prefix match `/api/drivers/`)
4. Vehicle list (exact match `/api/vehicles`)
5. Vehicle details (prefix match `/api/vehicles/`)
6. Trip list (exact match `/api/trips`)
7. Trip details (prefix match `/api/trips/`)

### Path Routing Logic
For driver endpoints, a custom router function handles the distinction between:
- `/api/drivers/{id}` → Driver details
- `/api/drivers/{id}/gps-tracking` → GPS tracking

This is implemented by checking if the path contains `/gps-tracking` substring.

## Migration Notes

### For Frontend Developers
- Replace calls to `/api/fleet/overview` with individual endpoint calls
- Replace calls to `/api/trips/recent` with `/api/trips?page=1&page_size=N`
- Replace calls to `/api/trips/analytics` with client-side aggregation of trip data
- All endpoints now require fleet_manager JWT token (no more fleet_id query param)

### For Backend Developers
- Fleet repository and service are no longer initialized
- Fleet handler is no longer used
- All handlers now extract fleet_id from JWT claims instead of query parameters
- Pagination is now standardized across all list endpoints

## Testing

To test the API endpoints:

```bash
# Get JWT token from auth service
TOKEN="your-jwt-token-here"

# Test health check (no auth)
curl http://localhost:8080/health

# Test driver list
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/drivers?page=1&page_size=20"

# Test driver details
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/drivers/{driver-id}"

# Test GPS tracking
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/drivers/{driver-id}/gps-tracking?start_date=2024-01-01T00:00:00Z&end_date=2024-01-05T23:59:59Z"

# Test vehicle list
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/vehicles?page=1&page_size=20"

# Test vehicle details
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/vehicles/{vehicle-id}"

# Test trip list
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/trips?page=1&page_size=20"

# Test trip details
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/trips/{trip-id}"
```

## References

- Requirements: `.kiro/specs/enhanced-dashboard-endpoints/requirements.md`
- Design: `.kiro/specs/enhanced-dashboard-endpoints/design.md`
- Tasks: `.kiro/specs/enhanced-dashboard-endpoints/tasks.md`
