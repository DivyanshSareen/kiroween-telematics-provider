# Design Document

## Overview

The Driver Trip Simulator is a Next.js web application that provides a streamlined interface for drivers to authenticate and simulate vehicle trips. The application follows a similar architecture to the existing fleet-manager-dashboard but with a simplified feature set focused solely on driver authentication and trip simulation.

The application will:
- Use Next.js 16 with React 19 for the frontend framework
- Implement authentication using the existing Fleet Auth Service
- Store four predefined trip routes with fixed historical dates
- Send GPS data to the Vehicle Telematics API
- Visualize trips on an interactive map using Leaflet
- Provide real-time feedback during simulation

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Driver Trip Simulator                     │
│                      (Next.js App)                           │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   Auth       │  │    Trip      │  │     Map      │      │
│  │  Context     │  │   Service    │  │  Component   │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   Token      │  │  Telematics  │  │    Trip      │      │
│  │  Manager     │  │   Client     │  │    Data      │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│                                                               │
└─────────────────────────────────────────────────────────────┘
                          │                    │
                          ▼                    ▼
              ┌──────────────────┐  ┌──────────────────┐
              │  Fleet Auth      │  │  Vehicle         │
              │  Service API     │  │  Telematics API  │
              └──────────────────┘  └──────────────────┘
```

### Technology Stack

- **Framework**: Next.js 16 with App Router
- **UI Library**: React 19
- **Styling**: Tailwind CSS 4
- **UI Components**: Radix UI primitives with shadcn/ui
- **Maps**: Leaflet with react-leaflet
- **HTTP Client**: Fetch API
- **State Management**: React Context API
- **Authentication**: JWT tokens with automatic refresh

### Directory Structure

```
driver-trip-simulator/
├── app/
│   ├── (auth)/
│   │   └── login/
│   │       └── page.jsx
│   ├── simulator/
│   │   ├── layout.jsx
│   │   └── page.jsx
│   ├── layout.tsx
│   ├── page.tsx
│   └── globals.css
├── components/
│   ├── auth/
│   │   └── login-form.jsx
│   ├── simulator/
│   │   ├── trip-selector.jsx
│   │   ├── trip-card.jsx
│   │   └── simulation-map.jsx
│   ├── common/
│   │   ├── loading-spinner.jsx
│   │   ├── error-alert.jsx
│   │   └── success-alert.jsx
│   └── ui/
│       ├── button.tsx
│       ├── card.tsx
│       ├── input.tsx
│       └── alert.tsx
├── contexts/
│   └── auth-context.jsx
├── lib/
│   ├── auth-service.js
│   ├── telematics-service.js
│   ├── token-manager.js
│   ├── trip-data.js
│   └── utils.ts
└── public/
```

## Components and Interfaces

### Authentication Components

#### AuthContext
Manages global authentication state and provides methods for login, logout, and token refresh.

**Interface:**
```javascript
{
  user: {
    id: string,
    username: string,
    role: string,
    vehicle_id: string
  } | null,
  isAuthenticated: boolean,
  isLoading: boolean,
  login: (username: string, password: string) => Promise<void>,
  logout: () => void,
  refreshToken: () => Promise<void>
}
```

#### LoginForm Component
Renders the login form with username and password fields.

**Props:**
```javascript
{
  onSuccess?: () => void
}
```

### Trip Simulation Components

#### TripSelector Component
Displays the four available trip routes with their assigned dates and metadata.

**Props:**
```javascript
{
  onTripSelect: (trip: Trip) => void,
  selectedTrip: Trip | null
}
```

#### TripCard Component
Displays individual trip information including route name, date, and preview details.

**Props:**
```javascript
{
  trip: Trip,
  isSelected: boolean,
  onClick: () => void
}
```

#### SimulationMap Component
Renders an interactive map showing the selected trip route and animates GPS points.

**Props:**
```javascript
{
  gpsPoints: GPSPoint[],
  isSimulating: boolean,
  onSimulationComplete: () => void
}
```

### Service Layer

#### AuthService
Handles authentication API calls to the Fleet Auth Service.

**Methods:**
```javascript
{
  login: (username: string, password: string) => Promise<AuthResponse>,
  refresh: (refreshToken: string) => Promise<TokenResponse>
}
```

#### TelematicsService
Handles GPS data transmission to the Vehicle Telematics API.

**Methods:**
```javascript
{
  sendGPSData: (gpsPoints: GPSPoint[], accessToken: string) => Promise<void>
}
```

#### TokenManager
Manages JWT token storage and validation.

**Methods:**
```javascript
{
  setTokens: (accessToken: string, refreshToken: string) => void,
  getAccessToken: () => string | null,
  getRefreshToken: () => string | null,
  clearTokens: () => void,
  isTokenExpired: (token: string) => boolean,
  isTokenExpiringSoon: (token: string, thresholdMinutes: number) => boolean
}
```

## Data Models

### Trip Model
```typescript
interface Trip {
  id: number;
  name: string;
  description: string;
  daysAgo: number; // 1 for yesterday, 2 for 2 days ago, etc.
  gpsPoints: GPSPoint[];
  startLocation: string;
  endLocation: string;
}
```

### GPSPoint Model
```typescript
interface GPSPoint {
  latitude: number;
  longitude: number;
  timestamp: string; // ISO 8601 format
}
```

### AuthResponse Model
```typescript
interface AuthResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  user: {
    id: string;
    username: string;
    role: string;
    vehicle_id: string;
    is_active: boolean;
  };
}
```

### TokenResponse Model
```typescript
interface TokenResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
}
```

## Correct
ness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Trip selection loads correct GPS data

*For any* trip selection, loading the trip data should return the GPS point sequence that corresponds to that specific trip ID.

**Validates: Requirements 2.2**

### Property 2: Trip preview contains all required information

*For any* trip, the rendered preview should contain the assigned date, start location, end location, and number of GPS points.

**Validates: Requirements 2.3**

### Property 3: Trip selection enables simulation control

*For any* trip selection action, the simulation start control should transition from disabled to enabled state.

**Validates: Requirements 2.4**

### Property 4: Date assignment follows fixed pattern

*For any* trip with ID n (where n is 1-4), the assigned date should be exactly n days before the current date.

**Validates: Requirements 2.5**

### Property 5: GPS transmission includes all points

*For any* trip simulation, the API request payload should contain exactly the same number of GPS points as the selected trip's GPS point array.

**Validates: Requirements 3.1**

### Property 6: Authorization header is always present

*For any* GPS data transmission request, the HTTP headers should include an Authorization header with a Bearer token.

**Validates: Requirements 3.2**

### Property 7: Timestamp adjustment preserves time intervals

*For any* trip's GPS points, after adjusting timestamps to a new date, the time difference between consecutive points should remain identical to the original time differences.

**Validates: Requirements 3.3**

### Property 8: Map displays all GPS points

*For any* selected trip, the number of markers rendered on the map should equal the number of GPS points in that trip.

**Validates: Requirements 4.1**

### Property 9: GPS points appear in chronological order

*For any* set of GPS points displayed on the map, the markers should be ordered such that for any two consecutive markers, the timestamp of the later marker is greater than or equal to the timestamp of the earlier marker.

**Validates: Requirements 4.3**

### Property 10: Map bounds contain all GPS points

*For any* set of GPS points, the calculated map bounds should include all points such that every point's latitude and longitude falls within the bounds' min/max ranges.

**Validates: Requirements 4.5**

### Property 11: Authentication state changes trigger UI updates

*For any* authentication state transition (from authenticated to unauthenticated or vice versa), the UI should re-render to reflect the new state within one render cycle.

**Validates: Requirements 5.5**

### Property 12: Token refresh occurs before expiration

*For any* access token that is expiring within the threshold window, the automatic refresh mechanism should trigger a refresh request before the token becomes invalid.

**Validates: Requirements 1.4**

## Error Handling

### Authentication Errors

**Invalid Credentials**
- Display user-friendly error message
- Clear password field
- Keep username field populated
- Log error details for debugging

**Token Expiration**
- Automatically attempt token refresh
- If refresh fails, redirect to login
- Clear all stored tokens
- Display session expired message

**Network Errors**
- Display connection error message
- Provide retry option
- Log error for debugging

### Trip Simulation Errors

**API Errors**
- Parse error response from Vehicle Telematics API
- Display specific error message to user
- Maintain current UI state
- Allow user to retry simulation

**Network Errors**
- Display connection error message
- Provide retry button
- Keep trip selection intact
- Log error details

**Invalid GPS Data**
- Validate GPS points before transmission
- Display validation error if data is malformed
- Prevent API call with invalid data

### Map Rendering Errors

**Leaflet Initialization Errors**
- Catch map initialization failures
- Display fallback message
- Log error details
- Allow page refresh

**Invalid Coordinates**
- Validate latitude/longitude ranges
- Skip invalid points with warning
- Continue rendering valid points
- Log validation errors

## Testing Strategy

### Unit Testing

The application will use **Vitest** as the testing framework for unit tests. Unit tests will focus on:

**Service Layer Tests**
- Auth service login/refresh functions
- Telematics service GPS data transmission
- Token manager storage and validation
- Trip data timestamp adjustment logic

**Utility Function Tests**
- Date calculation for trip assignment
- Token expiration checking
- GPS point validation
- Coordinate bounds calculation

**Component Tests**
- Login form submission handling
- Trip card rendering with correct data
- Error alert display
- Success message display

### Property-Based Testing

The application will use **fast-check** as the property-based testing library for JavaScript/TypeScript. Property-based tests will verify universal properties across many randomly generated inputs.

**Configuration**
- Each property-based test will run a minimum of 100 iterations
- Tests will use appropriate generators for GPS coordinates, timestamps, and trip data
- Each test will be tagged with a comment referencing the design document property

**Property Test Coverage**

Each correctness property listed above will be implemented as a property-based test:

- **Property 1-12**: Each will have a corresponding fast-check test
- Tests will generate random valid inputs within appropriate ranges
- GPS coordinates will be constrained to valid latitude (-90 to 90) and longitude (-180 to 180) ranges
- Timestamps will be generated as valid ISO 8601 strings
- Trip IDs will be constrained to 1-4

**Test Tagging Format**
```javascript
// Feature: driver-trip-simulator, Property 7: Timestamp adjustment preserves time intervals
test.prop([fc.array(fc.record({...}))])('timestamp intervals preserved', ...)
```

### Integration Testing

Integration tests will verify the interaction between components and services:

**Authentication Flow**
- Login form → Auth service → Token storage → Navigation
- Token refresh → Token storage → API calls
- Logout → Token clearing → Navigation

**Trip Simulation Flow**
- Trip selection → GPS data loading → Timestamp adjustment → API transmission
- API response → UI feedback → Map animation

**Map Integration**
- Trip selection → GPS data → Map rendering → Bounds calculation
- Simulation start → Sequential marker display → Completion indicator

## Implementation Notes

### Trip Data Storage

The four predefined trips will be stored in a JavaScript module (`lib/trip-data.js`) as static data. Each trip will include:
- Unique ID (1-4)
- Descriptive name
- Description
- Days ago value (1-4)
- Array of GPS points with template timestamps
- Start and end location names

The timestamp adjustment will happen at runtime when a trip is selected, calculating the target date based on the current date minus the `daysAgo` value.

### Token Management

Token storage will use browser localStorage with the following keys:
- `driver_access_token`: JWT access token
- `driver_refresh_token`: JWT refresh token

The token manager will decode JWT tokens to check expiration without making API calls. Automatic refresh will trigger when a token is within 5 minutes of expiration.

### Map Implementation

The map will use Leaflet with react-leaflet components:
- `MapContainer` for the base map
- `TileLayer` using OpenStreetMap tiles
- `Marker` components for GPS points
- `Polyline` to connect GPS points showing the route
- Custom animation using React state and setTimeout for sequential marker display

### API Integration

**Fleet Auth Service**
- Base URL: `https://fleet-auth-service.onrender.com/api/v1`
- Login endpoint: `POST /auth/login`
- Refresh endpoint: `POST /auth/refresh`

**Vehicle Telematics API**
- Base URL: `https://vehicle-telematics-api.onrender.com/api`
- GPS endpoint: `POST /gps`
- Requires Authorization header with Bearer token

### Styling Approach

The application will reuse styling patterns from the fleet-manager-dashboard:
- Tailwind CSS for utility-first styling
- shadcn/ui components for consistent UI elements
- Radix UI primitives for accessible components
- Similar color scheme and layout patterns
- Responsive design for mobile and desktop

### Performance Considerations

**Lazy Loading**
- Map component loaded only when needed
- Leaflet library loaded dynamically

**Memoization**
- Trip data memoized to prevent recalculation
- Map bounds calculation cached per trip

**Optimistic UI Updates**
- Show loading states immediately
- Update UI before API responses when appropriate
- Provide instant feedback for user actions

## Security Considerations

### Token Security

- Store tokens in localStorage (acceptable for this use case)
- Never log tokens to console in production
- Clear tokens immediately on logout
- Validate token format before storage

### API Security

- Always include Authorization header for protected endpoints
- Validate API responses before processing
- Handle authentication errors gracefully
- Implement CSRF protection if needed

### Input Validation

- Validate username and password format
- Sanitize user inputs before display
- Validate GPS coordinates before transmission
- Check timestamp formats before API calls

## Deployment Considerations

### Environment Variables

```
NEXT_PUBLIC_AUTH_API_URL=https://fleet-auth-service.onrender.com/api/v1
NEXT_PUBLIC_TELEMATICS_API_URL=https://vehicle-telematics-api.onrender.com/api
```

### Build Configuration

- Next.js static export for simple hosting
- Environment variables injected at build time
- Optimize bundle size by code splitting
- Enable production optimizations

### Hosting Options

- Vercel (recommended for Next.js)
- Netlify
- Any static hosting service
- Can be deployed alongside fleet-manager-dashboard

## Future Enhancements

While not part of the initial implementation, these enhancements could be considered:

- Trip history showing previously simulated trips
- Custom trip creation with manual GPS point entry
- Real-time trip progress tracking
- Multiple vehicle support for drivers with multiple vehicles
- Trip statistics and analytics
- Export trip data functionality
