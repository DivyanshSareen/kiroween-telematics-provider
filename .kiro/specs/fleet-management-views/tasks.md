# Implementation Plan

- [x] 1. Set up Leaflet and map infrastructure
  - Install leaflet and react-leaflet packages
  - Create map wrapper components with SSR handling
  - Fix Leaflet default marker icon issue for Next.js
  - Add Leaflet CSS imports
  - _Requirements: 2.4, 4.4, 6.4, 7.4_

- [x] 2. Create reusable map components
  - [x] 2.1 Implement LocationMap component for single marker display
    - Create component with latitude, longitude, and optional label props
    - Handle dynamic import with ssr: false
    - Center map on provided coordinates
    - _Requirements: 2.4, 4.4_

  - [ ]* 2.2 Write property test for LocationMap
    - **Property 7: Vehicle location map rendering**
    - **Property 14: Driver location map rendering**
    - **Validates: Requirements 2.4, 4.4**

  - [x] 2.3 Implement RouteMap component for trip routes
    - Create component with route array, start location, and end location props
    - Render polyline connecting route points
    - Add markers for start and end locations
    - Auto-fit map bounds to show entire route
    - _Requirements: 6.4, 6.5, 6.6_

  - [ ]* 2.4 Write property test for RouteMap
    - **Property 22: Trip route map rendering**
    - **Property 23: Trip start/end markers rendering**
    - **Property 24: Trip map bounds auto-fit**
    - **Validates: Requirements 6.4, 6.5, 6.6**

  - [x] 2.5 Implement TrackingMap component for GPS tracking
    - Create component with gpsPoints array prop
    - Render marker for each GPS ping
    - Show polyline connecting points chronologically
    - Display timestamp popup on marker click
    - Auto-fit bounds to show all points
    - _Requirements: 7.4, 7.5, 7.6_

  - [ ]* 2.6 Write property test for TrackingMap
    - **Property 27: GPS markers rendering**
    - **Property 28: GPS polyline rendering**
    - **Property 29: GPS marker popup content**
    - **Validates: Requirements 7.4, 7.5, 7.6**

- [x] 3. Create service layer for API integration
  - [x] 3.1 Implement vehicle service
    - Create vehicleService.getVehicles() for paginated list
    - Create vehicleService.getVehicleById() for details
    - Handle API errors and token inclusion
    - _Requirements: 1.3, 2.3_

  - [ ]* 3.2 Write property test for vehicle service
    - **Property 2: Vehicle list API calls include pagination**
    - **Property 6: Vehicle details API calls use correct endpoint**
    - **Validates: Requirements 1.3, 2.3**

  - [x] 3.3 Extend driver service with list and details methods
    - Add driverService.getDrivers() for paginated list
    - Add driverService.getDriverById() for details
    - Handle API errors and token inclusion
    - _Requirements: 3.3, 4.3_

  - [ ]* 3.4 Write property test for driver service
    - **Property 9: Driver list API calls include pagination**
    - **Property 13: Driver details API calls use correct endpoint**
    - **Validates: Requirements 3.3, 4.3**

  - [x] 3.5 Implement trip service
    - Create tripService.getTrips() for paginated list
    - Create tripService.getTripById() for details
    - Handle API errors and token inclusion
    - _Requirements: 5.3, 6.3_

  - [ ]* 3.6 Write property test for trip service
    - **Property 16: Trip list API calls include pagination**
    - **Property 21: Trip details API calls use correct endpoint**
    - **Validates: Requirements 5.3, 6.3**

  - [x] 3.7 Implement GPS service
    - Create gpsService.getDriverTracking() with date range parameters
    - Validate date range does not exceed 5 days
    - Handle API errors and token inclusion
    - _Requirements: 7.2, 7.3_

  - [ ]* 3.8 Write property test for GPS service
    - **Property 25: Date range validation**
    - **Property 26: GPS tracking API calls use correct parameters**
    - **Validates: Requirements 7.2, 7.3**

  - [x] 3.9 Enhance API error handling
    - Update lib/api.js with comprehensive error handling
    - Implement user-friendly error message sanitization
    - Handle 401, 403, 404, 400, 500 status codes
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_

  - [ ]* 3.10 Write property test for error handling
    - **Property 30: API authentication header inclusion**
    - **Property 31: API error message sanitization**
    - **Validates: Requirements 8.1, 8.5**

- [x] 4. Create reusable table and UI components
  - [x] 4.1 Implement VehicleTable component
    - Create table with columns for name, VIN, make, model, year, driver
    - Handle null driver names with empty state indicator
    - Emit click events for row selection
    - Show empty state when no vehicles
    - _Requirements: 1.2, 1.4_

  - [ ]* 4.2 Write property test for VehicleTable
    - **Property 1: Vehicle list displays all required fields**
    - **Validates: Requirements 1.2**

  - [x] 4.3 Implement DriverTable component
    - Create table with columns for name, phone, vehicle, active status
    - Handle null vehicle names with empty state indicator
    - Emit click events for row selection
    - Show empty state when no drivers
    - _Requirements: 3.2, 3.4_

  - [ ]* 4.4 Write property test for DriverTable
    - **Property 8: Driver list displays all required fields**
    - **Validates: Requirements 3.2**

  - [x] 4.5 Implement TripTable component
    - Create table with columns for ID, vehicle, driver, times, duration, distance
    - Format timestamps in human-readable format
    - Emit click events for row selection
    - Show empty state when no trips
    - _Requirements: 5.2, 5.4_

  - [ ]* 4.6 Write property test for TripTable
    - **Property 15: Trip list displays all required fields**
    - **Property 17: Timestamp formatting consistency**
    - **Validates: Requirements 5.2, 5.4**

  - [x] 4.7 Implement Pagination component
    - Create pagination controls with page numbers
    - Disable buttons at boundaries (first/last page)
    - Emit page change events
    - Display current page and total pages
    - _Requirements: 1.5, 3.5, 5.5_

  - [ ]* 4.8 Write property test for Pagination
    - **Property 3: Vehicle pagination maintains state**
    - **Property 10: Driver pagination maintains state**
    - **Property 18: Trip pagination maintains state**
    - **Validates: Requirements 1.5, 3.5, 5.5**

  - [x] 4.9 Implement DateRangeSelector component
    - Create date input fields for start and end dates
    - Validate date range does not exceed maxDays prop
    - Display validation errors
    - Emit validated date range
    - _Requirements: 7.1, 7.2, 7.8_

- [x] 5. Implement vehicle management pages
  - [x] 5.1 Create vehicle list page
    - Create app/dashboard/vehicles/page.jsx
    - Fetch vehicles with pagination from vehicleService
    - Render VehicleTable component
    - Implement pagination with URL query parameters
    - Handle loading and error states
    - Navigate to vehicle details on row click
    - _Requirements: 1.1, 1.2, 1.3, 1.5_

  - [ ]* 5.2 Write property test for vehicle list navigation
    - **Property 4: Vehicle list navigation**
    - **Validates: Requirements 2.1, 10.1**

  - [x] 5.3 Create vehicle details page
    - Create app/dashboard/vehicles/[id]/page.jsx
    - Fetch vehicle details from vehicleService
    - Display all vehicle specifications and metrics
    - Render LocationMap if last_location exists
    - Show message if no location data
    - Add back button navigation
    - Handle loading and error states
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 10.4_

  - [ ]* 5.4 Write property test for vehicle details display
    - **Property 5: Vehicle details display all required fields**
    - **Validates: Requirements 2.2**

- [x] 6. Implement driver management pages
  - [x] 6.1 Create driver list page
    - Create app/dashboard/drivers/page.jsx
    - Fetch drivers with pagination from driverService
    - Render DriverTable component
    - Implement pagination with URL query parameters
    - Handle loading and error states
    - Navigate to driver details on row click
    - _Requirements: 3.1, 3.2, 3.3, 3.5_

  - [ ]* 6.2 Write property test for driver list navigation
    - **Property 11: Driver list navigation**
    - **Validates: Requirements 4.1, 10.2**

  - [x] 6.3 Create driver details page
    - Create app/dashboard/drivers/[id]/page.jsx
    - Fetch driver details from driverService
    - Display all driver information and metrics
    - Render LocationMap if last_location exists
    - Show message if no location data
    - Add link to GPS tracking page
    - Add back button navigation
    - Handle loading and error states
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 10.4_

  - [ ]* 6.4 Write property test for driver details display
    - **Property 12: Driver details display all required fields**
    - **Validates: Requirements 4.2**

- [x] 7. Implement trip management pages
  - [x] 7.1 Create trip list page
    - Create app/dashboard/trips/page.jsx
    - Fetch trips with pagination from tripService
    - Render TripTable component
    - Implement pagination with URL query parameters
    - Handle loading and error states
    - Navigate to trip details on row click
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_

  - [ ]* 7.2 Write property test for trip list navigation
    - **Property 19: Trip list navigation**
    - **Validates: Requirements 6.1, 10.3**

  - [x] 7.3 Create trip details page
    - Create app/dashboard/trips/[id]/page.jsx
    - Fetch trip details from tripService
    - Display all trip metrics and information
    - Render RouteMap with route polyline and markers
    - Add back button navigation
    - Handle loading and error states
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 10.4_

  - [ ]* 7.4 Write property test for trip details display
    - **Property 20: Trip details display all required fields**
    - **Validates: Requirements 6.2**

- [x] 8. Implement GPS tracking page
  - [x] 8.1 Create driver GPS tracking page
    - Create app/dashboard/drivers/[id]/tracking/page.jsx
    - Render DateRangeSelector component
    - Fetch GPS tracking data from gpsService on form submit
    - Render TrackingMap with GPS points
    - Show message if no GPS data available
    - Handle date range validation errors
    - Add back button navigation
    - Handle loading and error states
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 10.4_

- [x] 9. Update driver registration page
  - [x] 9.1 Integrate driver list into registration page
    - Update app/(auth)/register/page.jsx
    - Add DriverList component below registration form
    - Fetch drivers from driverService on page load
    - Refresh driver list after successful driver creation
    - Handle empty state
    - _Requirements: 9.1, 9.2, 9.4, 9.5_

  - [ ]* 9.2 Write property test for driver list refresh
    - **Property 32: Driver list refresh after creation**
    - **Validates: Requirements 9.2**

- [x] 10. Add navigation and layout enhancements
  - [x] 10.1 Update dashboard navigation
    - Add navigation links for Vehicles, Drivers, and Trips to dashboard layout
    - Highlight active navigation item
    - Ensure responsive design
    - _Requirements: 10.1, 10.2, 10.3_

  - [ ]* 10.2 Write property test for navigation controls
    - **Property 33: Detail page navigation controls**
    - **Validates: Requirements 10.4**

  - [ ]* 10.3 Write property test for authentication persistence
    - **Property 34: Authentication state persistence**
    - **Validates: Requirements 10.5**

- [x] 11. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.
