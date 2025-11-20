# Design Document: Fleet Management Views

## Overview

This design document outlines the implementation of comprehensive fleet management views for the Fleet Manager Dashboard. The solution will integrate with the existing Fleet Dashboard API to provide fleet managers with complete visibility into vehicles, drivers, trips, and GPS tracking data through a modern, responsive Next.js application.

The implementation will follow Next.js 13+ App Router conventions, utilize existing UI components from shadcn/ui, integrate Leaflet for map visualizations, and maintain consistency with the existing authentication system. The design emphasizes reusable components, proper error handling, and a seamless user experience.

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                  Fleet Manager Dashboard                     │
│                     (Next.js App)                            │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │   Vehicles   │  │   Drivers    │  │    Trips     │     │
│  │    Pages     │  │    Pages     │  │    Pages     │     │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘     │
│         │                  │                  │              │
│  ┌──────▼──────────────────▼──────────────────▼───────┐    │
│  │           Service Layer (API Clients)              │    │
│  │  - vehicleService.js                               │    │
│  │  - driverService.js (existing)                     │    │
│  │  - tripService.js                                  │    │
│  │  - gpsService.js                                   │    │
│  └────────────────────────┬───────────────────────────┘    │
│                           │                                 │
│  ┌────────────────────────▼───────────────────────────┐    │
│  │         API Client (lib/api.js)                    │    │
│  │  - JWT token management                            │    │
│  │  - Request/response handling                       │    │
│  │  - Error handling                                  │    │
│  └────────────────────────┬───────────────────────────┘    │
│                           │                                 │
└───────────────────────────┼─────────────────────────────────┘
                            │
                            │ HTTP/REST
                            │
                ┌───────────▼──────────────┐
                │  Fleet Dashboard API     │
                │  (Go Backend Service)    │
                └──────────────────────────┘
```

### Component Architecture

The application will follow a layered architecture:

1. **Page Layer**: Next.js App Router pages that handle routing and layout
2. **Component Layer**: Reusable React components for UI elements
3. **Service Layer**: API client services that encapsulate backend communication
4. **Utility Layer**: Helper functions for formatting, validation, and map operations

### Technology Stack

- **Frontend Framework**: Next.js 13+ with App Router
- **UI Components**: shadcn/ui (existing), Tailwind CSS
- **Map Library**: Leaflet with react-leaflet
- **State Management**: React hooks (useState, useEffect)
- **HTTP Client**: Fetch API (via existing lib/api.js)
- **Authentication**: JWT tokens (existing token-manager.js)

## Components and Interfaces

### Page Components

#### 1. Vehicle List Page (`app/dashboard/vehicles/page.jsx`)
- Displays paginated table of vehicles
- Handles pagination state
- Provides navigation to vehicle details
- Shows loading and error states

#### 2. Vehicle Details Page (`app/dashboard/vehicles/[id]/page.jsx`)
- Displays complete vehicle information
- Shows assigned driver details
- Renders last known location on map (if available)
- Provides back navigation

#### 3. Driver List Page (`app/dashboard/drivers/page.jsx`)
- Displays paginated table of drivers
- Handles pagination state
- Provides navigation to driver details
- Shows loading and error states

#### 4. Driver Details Page (`app/dashboard/drivers/[id]/page.jsx`)
- Displays complete driver information
- Shows assigned vehicle details
- Renders last known location on map (if available)
- Provides back navigation

#### 5. Trip List Page (`app/dashboard/trips/page.jsx`)
- Displays paginated table of trips
- Handles pagination state
- Provides navigation to trip details
- Shows loading and error states

#### 6. Trip Details Page (`app/dashboard/trips/[id]/page.jsx`)
- Displays complete trip information and metrics
- Renders route polyline on map
- Shows start/end location markers
- Auto-fits map bounds to route
- Provides back navigation

#### 7. Driver GPS Tracking Page (`app/dashboard/drivers/[id]/tracking/page.jsx`)
- Displays date range selector
- Validates date range (max 5 days)
- Renders GPS pings as markers on map
- Shows polyline connecting pings
- Displays timestamp popups on marker click
- Handles empty data state

### Reusable Components

#### 1. VehicleTable (`components/vehicles/vehicle-table.jsx`)
```jsx
interface VehicleTableProps {
  vehicles: Vehicle[];
  onVehicleClick: (vehicleId: number) => void;
}
```
- Renders table with vehicle data
- Handles row click events
- Shows empty state when no vehicles

#### 2. DriverTable (`components/drivers/driver-table.jsx`)
```jsx
interface DriverTableProps {
  drivers: Driver[];
  onDriverClick: (driverId: string) => void;
}
```
- Renders table with driver data
- Handles row click events
- Shows empty state when no drivers

#### 3. TripTable (`components/trips/trip-table.jsx`)
```jsx
interface TripTableProps {
  trips: Trip[];
  onTripClick: (tripId: number) => void;
}
```
- Renders table with trip data
- Formats timestamps and durations
- Handles row click events
- Shows empty state when no trips

#### 4. LocationMap (`components/maps/location-map.jsx`)
```jsx
interface LocationMapProps {
  latitude: number;
  longitude: number;
  markerLabel?: string;
  zoom?: number;
}
```
- Renders Leaflet map with single marker
- Centers on provided coordinates
- Displays optional marker label

#### 5. RouteMap (`components/maps/route-map.jsx`)
```jsx
interface RouteMapProps {
  route: Array<{latitude: number, longitude: number}>;
  startLocation: {latitude: number, longitude: number};
  endLocation: {latitude: number, longitude: number};
}
```
- Renders Leaflet map with route polyline
- Shows start/end markers
- Auto-fits bounds to show entire route

#### 6. TrackingMap (`components/maps/tracking-map.jsx`)
```jsx
interface TrackingMapProps {
  gpsPoints: Array<{
    latitude: number,
    longitude: number,
    timestamp: string
  }>;
}
```
- Renders Leaflet map with GPS ping markers
- Shows polyline connecting points
- Displays timestamp popup on marker click
- Auto-fits bounds to show all points

#### 7. Pagination (`components/common/pagination.jsx`)
```jsx
interface PaginationProps {
  currentPage: number;
  totalPages: number;
  onPageChange: (page: number) => void;
}
```
- Renders pagination controls
- Handles page navigation
- Disables buttons at boundaries

#### 8. DateRangeSelector (`components/common/date-range-selector.jsx`)
```jsx
interface DateRangeSelectorProps {
  onDateRangeChange: (startDate: string, endDate: string) => void;
  maxDays?: number;
}
```
- Renders date input fields
- Validates date range
- Emits validated date range

### Service Layer

#### 1. Vehicle Service (`lib/vehicle-service.js`)
```javascript
export const vehicleService = {
  // Get paginated list of vehicles
  async getVehicles(page = 1, pageSize = 20) {
    // Returns: { vehicles: Vehicle[], pagination: PaginationMeta }
  },
  
  // Get vehicle details by ID
  async getVehicleById(vehicleId) {
    // Returns: VehicleDetails
  }
};
```

#### 2. Driver Service (`lib/driver-service.js` - extend existing)
```javascript
export const driverService = {
  // Existing methods...
  
  // Get paginated list of drivers
  async getDrivers(page = 1, pageSize = 20) {
    // Returns: { drivers: Driver[], pagination: PaginationMeta }
  },
  
  // Get driver details by ID
  async getDriverById(driverId) {
    // Returns: DriverDetails
  }
};
```

#### 3. Trip Service (`lib/trip-service.js`)
```javascript
export const tripService = {
  // Get paginated list of trips
  async getTrips(page = 1, pageSize = 20) {
    // Returns: { trips: Trip[], pagination: PaginationMeta }
  },
  
  // Get trip details by ID
  async getTripById(tripId) {
    // Returns: TripDetails
  }
};
```

#### 4. GPS Service (`lib/gps-service.js`)
```javascript
export const gpsService = {
  // Get GPS tracking data for driver
  async getDriverTracking(driverId, startDate, endDate) {
    // Returns: GPSTrackingData
  }
};
```

## Data Models

### Vehicle
```typescript
interface Vehicle {
  id: number;
  name: string;
  vin: string;
  make: string;
  model: string;
  year: number;
  driver_name: string | null;
}
```

### VehicleDetails
```typescript
interface VehicleDetails {
  id: number;
  name: string;
  vin: string;
  make: string;
  model: string;
  year: number;
  driver_id: string | null;
  driver_name: string | null;
  driver_phone: string | null;
  total_trips: number;
  last_location: Location | null;
}
```

### Driver
```typescript
interface Driver {
  id: string;
  name: string;
  phone_number: string;
  vehicle_id: number | null;
  is_active: boolean;
}
```

### DriverDetails
```typescript
interface DriverDetails {
  id: string;
  name: string;
  phone_number: string;
  vehicle_id: number | null;
  vehicle_name: string | null;
  is_active: boolean;
  total_trips: number;
  last_location: Location | null;
}
```

### Trip
```typescript
interface Trip {
  id: number;
  vehicle_name: string;
  driver_name: string;
  start_time: string;
  end_time: string;
  duration_minutes: number;
  distance_km: number;
}
```

### TripDetails
```typescript
interface TripDetails {
  id: number;
  vehicle_id: number;
  vehicle_name: string;
  driver_id: string;
  driver_name: string;
  start_time: string;
  end_time: string;
  duration_minutes: number;
  distance_km: number;
  max_speed_kmh: number;
  avg_speed_kmh: number;
  idle_time_minutes: number;
  start_location: Location;
  end_location: Location;
  route: Location[];
}
```

### Location
```typescript
interface Location {
  latitude: number;
  longitude: number;
  timestamp?: string;
}
```

### GPSTrackingData
```typescript
interface GPSTrackingData {
  driver_id: string;
  driver_name: string;
  driver_phone: string;
  vehicle_id: number | null;
  vehicle_name: string | null;
  start_date: string;
  end_date: string;
  gps_points: Array<{
    latitude: number;
    longitude: number;
    timestamp: string;
  }>;
}
```

### PaginationMeta
```typescript
interface PaginationMeta {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
}
```


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Vehicle list displays all required fields
*For any* vehicle in the vehicle list, the rendered output should contain the vehicle name, VIN, make, model, year, and driver name (or null indicator).
**Validates: Requirements 1.2**

### Property 2: Vehicle list API calls include pagination
*For any* page number and page size within valid ranges, loading the vehicle list should result in a call to GET /api/vehicles with those pagination parameters.
**Validates: Requirements 1.3**

### Property 3: Vehicle pagination maintains state
*For any* valid page transition in the vehicle list, the page state should update to reflect the new page number and display the corresponding vehicles.
**Validates: Requirements 1.5**

### Property 4: Vehicle list navigation
*For any* vehicle in the vehicle list, clicking on that vehicle should navigate to the vehicle details view with the correct vehicle ID.
**Validates: Requirements 2.1, 10.1**

### Property 5: Vehicle details display all required fields
*For any* vehicle details response, the rendered output should contain all vehicle specifications, assigned driver information, total trips count, and last known GPS location (or null indicator).
**Validates: Requirements 2.2**

### Property 6: Vehicle details API calls use correct endpoint
*For any* vehicle ID, loading the vehicle details view should result in a call to GET /api/vehicles/{id} with that specific ID.
**Validates: Requirements 2.3**

### Property 7: Vehicle location map rendering
*For any* vehicle with a non-null last known location, the vehicle details view should render a Leaflet map with a marker at those coordinates.
**Validates: Requirements 2.4**

### Property 8: Driver list displays all required fields
*For any* driver in the driver list, the rendered output should contain the driver name, phone number, vehicle name (or null indicator), and active status.
**Validates: Requirements 3.2**

### Property 9: Driver list API calls include pagination
*For any* page number and page size within valid ranges, loading the driver list should result in a call to GET /api/drivers with those pagination parameters.
**Validates: Requirements 3.3, 9.4**

### Property 10: Driver pagination maintains state
*For any* valid page transition in the driver list, the page state should update to reflect the new page number and display the corresponding drivers.
**Validates: Requirements 3.5**

### Property 11: Driver list navigation
*For any* driver in the driver list, clicking on that driver should navigate to the driver details view with the correct driver ID.
**Validates: Requirements 4.1, 10.2**

### Property 12: Driver details display all required fields
*For any* driver details response, the rendered output should contain driver name, phone number, assigned vehicle information, total trips count, and last known GPS location (or null indicator).
**Validates: Requirements 4.2**

### Property 13: Driver details API calls use correct endpoint
*For any* driver ID, loading the driver details view should result in a call to GET /api/drivers/{id} with that specific ID.
**Validates: Requirements 4.3**

### Property 14: Driver location map rendering
*For any* driver with a non-null last known location, the driver details view should render a Leaflet map with a marker at those coordinates.
**Validates: Requirements 4.4**

### Property 15: Trip list displays all required fields
*For any* trip in the trip list, the rendered output should contain trip ID, vehicle name, driver name, start time, end time, duration, and distance.
**Validates: Requirements 5.2**

### Property 16: Trip list API calls include pagination
*For any* page number and page size within valid ranges, loading the trip list should result in a call to GET /api/trips with those pagination parameters.
**Validates: Requirements 5.3**

### Property 17: Timestamp formatting consistency
*For any* ISO 8601 timestamp string, the formatted output should be in a consistent human-readable format.
**Validates: Requirements 5.4**

### Property 18: Trip pagination maintains state
*For any* valid page transition in the trip list, the page state should update to reflect the new page number and display the corresponding trips.
**Validates: Requirements 5.5**

### Property 19: Trip list navigation
*For any* trip in the trip list, clicking on that trip should navigate to the trip details page with the correct trip ID.
**Validates: Requirements 6.1, 10.3**

### Property 20: Trip details display all required fields
*For any* trip details response, the rendered output should contain all trip metrics including vehicle name, driver name, start/end times, duration, distance, max speed, average speed, and idle time.
**Validates: Requirements 6.2**

### Property 21: Trip details API calls use correct endpoint
*For any* trip ID, loading the trip details page should result in a call to GET /api/trips/{id} with that specific ID.
**Validates: Requirements 6.3**

### Property 22: Trip route map rendering
*For any* trip with non-empty route data, the trip details page should render a Leaflet map with a polyline connecting all route points.
**Validates: Requirements 6.4**

### Property 23: Trip start/end markers rendering
*For any* trip with start and end locations, the trip details map should display markers at both locations.
**Validates: Requirements 6.5**

### Property 24: Trip map bounds auto-fit
*For any* trip route, the map bounds should be calculated to include all route points within the visible area.
**Validates: Requirements 6.6**

### Property 25: Date range validation
*For any* date range where the end date is more than 5 days after the start date, the validation should fail and prevent the API request.
**Validates: Requirements 7.2**

### Property 26: GPS tracking API calls use correct parameters
*For any* valid date range and driver ID, submitting the GPS tracking form should result in a call to GET /api/drivers/{id}/gps-tracking with those date parameters.
**Validates: Requirements 7.3**

### Property 27: GPS markers rendering
*For any* non-empty GPS tracking response, the tracking map should render a marker for each GPS ping at the correct coordinates.
**Validates: Requirements 7.4**

### Property 28: GPS polyline rendering
*For any* non-empty GPS tracking response, the tracking map should render a polyline connecting all GPS pings in chronological order.
**Validates: Requirements 7.5**

### Property 29: GPS marker popup content
*For any* GPS marker on the tracking map, clicking it should display a popup containing the timestamp of that GPS ping.
**Validates: Requirements 7.6**

### Property 30: API authentication header inclusion
*For any* API request to the Fleet Dashboard API, the request should include the JWT token in the Authorization header.
**Validates: Requirements 8.1**

### Property 31: API error message sanitization
*For any* API error response, the displayed error message should be user-friendly and not expose technical implementation details.
**Validates: Requirements 8.5**

### Property 32: Driver list refresh after creation
*For any* successful driver creation on the registration page, the driver list should refresh and include the newly created driver.
**Validates: Requirements 9.2**

### Property 33: Detail page navigation controls
*For any* detail page (vehicle, driver, or trip), the page should render a back button or breadcrumb navigation element.
**Validates: Requirements 10.4**

### Property 34: Authentication state persistence
*For any* navigation event within the application, the user's authentication state should remain unchanged.
**Validates: Requirements 10.5**

## Error Handling

### API Error Handling

The application will implement comprehensive error handling for all API interactions:

1. **401 Unauthorized**: Redirect to login page and clear stored tokens
2. **403 Forbidden**: Display error message indicating insufficient permissions
3. **404 Not Found**: Display error message indicating resource not found
4. **400 Bad Request**: Display validation error messages from API response
5. **500 Internal Server Error**: Display generic error message and log details
6. **Network Errors**: Display connectivity error message with retry option

### Error Handling Strategy

```javascript
// lib/api.js enhancement
async function handleApiError(error, response) {
  if (response?.status === 401) {
    // Clear tokens and redirect to login
    tokenManager.clearTokens();
    window.location.href = '/login';
    return;
  }
  
  if (response?.status === 403) {
    return {
      error: 'You do not have permission to access this resource.'
    };
  }
  
  if (response?.status === 404) {
    return {
      error: 'The requested resource was not found.'
    };
  }
  
  if (response?.status >= 400 && response?.status < 500) {
    const data = await response.json();
    return {
      error: data.error || 'An error occurred processing your request.'
    };
  }
  
  // 500+ or network errors
  return {
    error: 'An unexpected error occurred. Please try again later.'
  };
}
```

### UI Error States

Each page and component will implement appropriate error states:

- **Loading State**: Spinner or skeleton UI while data is being fetched
- **Error State**: Error message with optional retry button
- **Empty State**: Friendly message when no data is available
- **Validation Error**: Inline error messages for form validation

### Map Error Handling

Leaflet map components will handle errors gracefully:

- **Invalid Coordinates**: Display error message instead of map
- **Map Load Failure**: Show fallback message with coordinates as text
- **Empty Route Data**: Display message indicating no route available

## Testing Strategy

### Unit Testing

Unit tests will verify specific examples and edge cases:

1. **Component Rendering Tests**
   - Test that vehicle/driver/trip tables render with sample data
   - Test empty state rendering when no data is provided
   - Test null value handling (unassigned vehicles/drivers)
   - Test pagination controls at boundaries (first/last page)

2. **Service Layer Tests**
   - Test API client methods with mock responses
   - Test error handling for different HTTP status codes
   - Test token inclusion in request headers
   - Test pagination parameter construction

3. **Utility Function Tests**
   - Test timestamp formatting with various ISO 8601 formats
   - Test date range validation with edge cases
   - Test coordinate validation for map components

4. **Navigation Tests**
   - Test routing to detail pages with specific IDs
   - Test back navigation from detail pages
   - Test authentication state persistence across navigation

### Property-Based Testing

Property-based tests will verify universal properties across all inputs using fast-check library:

1. **Data Display Properties**
   - Property 1-2, 5, 8, 12, 15, 20: Test that all required fields are present in rendered output for randomly generated data
   - Property 17: Test timestamp formatting consistency across random timestamps

2. **API Integration Properties**
   - Property 2, 6, 9, 13, 16, 21, 26: Test correct API endpoint calls with random valid parameters
   - Property 30: Test JWT token inclusion across random API requests

3. **Navigation Properties**
   - Property 4, 11, 19: Test navigation to detail views with random IDs
   - Property 33-34: Test navigation controls and auth state across random navigation sequences

4. **Pagination Properties**
   - Property 3, 10, 18: Test pagination state updates across random page transitions

5. **Map Rendering Properties**
   - Property 7, 14, 22-24, 27-29: Test map rendering with random coordinate data
   - Property 25: Test date range validation with random date combinations

6. **Error Handling Properties**
   - Property 31: Test error message sanitization across random error responses

### Testing Configuration

- **Framework**: Jest with React Testing Library for unit tests
- **PBT Library**: fast-check for property-based tests
- **Minimum Iterations**: 100 runs per property-based test
- **Test Tagging**: Each property-based test will include a comment with the format:
  ```javascript
  // **Feature: fleet-management-views, Property 1: Vehicle list displays all required fields**
  ```

### Integration Testing

Integration tests will verify end-to-end workflows:

1. **Vehicle Management Flow**
   - Navigate to vehicles page → View vehicle list → Click vehicle → View details → See map

2. **Driver Management Flow**
   - Navigate to drivers page → View driver list → Click driver → View details → See map

3. **Trip Analysis Flow**
   - Navigate to trips page → View trip list → Click trip → View details → See route map

4. **GPS Tracking Flow**
   - Navigate to driver details → Click tracking link → Select date range → View GPS map

5. **Authentication Flow**
   - Login → Navigate to protected pages → Verify token in requests → Logout

### Manual Testing Checklist

- [ ] Verify responsive design on mobile, tablet, and desktop
- [ ] Test pagination with large datasets (100+ items)
- [ ] Test map interactions (zoom, pan, marker clicks)
- [ ] Test date range selector with various date combinations
- [ ] Verify error messages are user-friendly
- [ ] Test with slow network conditions
- [ ] Verify accessibility (keyboard navigation, screen readers)

## Implementation Notes

### Leaflet Integration

Install required packages:
```bash
npm install leaflet react-leaflet
npm install -D @types/leaflet
```

Leaflet CSS must be imported in the layout or page:
```javascript
import 'leaflet/dist/leaflet.css';
```

Fix Leaflet default marker icon issue in Next.js:
```javascript
import L from 'leaflet';
import icon from 'leaflet/dist/images/marker-icon.png';
import iconShadow from 'leaflet/dist/images/marker-shadow.png';

let DefaultIcon = L.icon({
  iconUrl: icon,
  shadowUrl: iconShadow,
  iconSize: [25, 41],
  iconAnchor: [12, 41]
});

L.Marker.prototype.options.icon = DefaultIcon;
```

### Map Components Best Practices

1. **Dynamic Imports**: Use Next.js dynamic imports with `ssr: false` for Leaflet components to avoid SSR issues
2. **Bounds Calculation**: Use Leaflet's `LatLngBounds` to calculate map bounds from coordinate arrays
3. **Marker Clustering**: Consider using marker clustering for GPS tracking with many points
4. **Performance**: Limit the number of GPS points rendered (e.g., sample every Nth point for large datasets)

### Pagination Implementation

Pagination state should be managed in URL query parameters for:
- Shareable URLs
- Browser back/forward navigation
- Page refresh persistence

Example:
```javascript
const router = useRouter();
const searchParams = useSearchParams();
const page = parseInt(searchParams.get('page') || '1');

const handlePageChange = (newPage) => {
  router.push(`/dashboard/vehicles?page=${newPage}`);
};
```

### Date Handling

Use native JavaScript Date objects and ISO 8601 format for API communication:
```javascript
const formatDateForApi = (date) => {
  return date.toISOString();
};

const formatDateForDisplay = (isoString) => {
  return new Date(isoString).toLocaleString();
};
```

### Authentication Integration

Leverage existing authentication infrastructure:
- Use `AuthContext` for authentication state
- Use `tokenManager` for JWT token storage and retrieval
- Use existing `api.js` client for authenticated requests

### Code Organization

Follow Next.js App Router conventions:
- Pages in `app/dashboard/` directory
- Reusable components in `components/` directory
- Service layer in `lib/` directory
- Shared utilities in `lib/utils.ts`

### Styling

Use existing Tailwind CSS classes and shadcn/ui components for consistency:
- Tables: Use shadcn/ui Table component
- Buttons: Use shadcn/ui Button component
- Cards: Use shadcn/ui Card component for detail views
- Forms: Use shadcn/ui Input and Label components

### Performance Considerations

1. **Lazy Loading**: Use React.lazy() for map components
2. **Memoization**: Use React.memo() for table row components
3. **Debouncing**: Debounce pagination and search inputs
4. **Caching**: Consider implementing client-side caching for frequently accessed data

### Accessibility

Ensure WCAG 2.1 AA compliance:
- Semantic HTML elements
- ARIA labels for interactive elements
- Keyboard navigation support
- Sufficient color contrast
- Focus indicators
- Screen reader announcements for dynamic content

## Future Enhancements

Potential future improvements not included in this initial implementation:

1. **Real-time Updates**: WebSocket integration for live GPS tracking
2. **Advanced Filtering**: Filter vehicles/drivers by status, date range, etc.
3. **Export Functionality**: Export trip data to CSV/PDF
4. **Bulk Operations**: Select multiple items for batch actions
5. **Search**: Full-text search across vehicles, drivers, and trips
6. **Sorting**: Client-side and server-side sorting for tables
7. **Edit Capabilities**: Inline editing for vehicle and driver information
8. **Analytics Dashboard**: Aggregate statistics and charts
9. **Notifications**: Alerts for specific events (e.g., speeding, idle time)
10. **Mobile App**: Native mobile application for on-the-go access
