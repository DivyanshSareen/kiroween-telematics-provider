# Implementation Plan

- [x] 1. Set up project structure and dependencies
  - Create Next.js 16 project with App Router
  - Install dependencies: Tailwind CSS, Radix UI, Leaflet, react-leaflet, fast-check
  - Configure Tailwind CSS and global styles
  - Set up environment variables for API URLs
  - Create directory structure for components, lib, and contexts
  - _Requirements: 6.3_

- [x] 2. Implement authentication infrastructure
- [x] 2.1 Create token manager utility
  - Write functions for storing, retrieving, and clearing tokens in localStorage
  - Implement token expiration checking by decoding JWT
  - Implement token expiring soon check with configurable threshold
  - _Requirements: 1.1, 1.4_

- [ ]* 2.2 Write property test for token expiration checking
  - **Property 12: Token refresh occurs before expiration**
  - **Validates: Requirements 1.4**

- [x] 2.3 Create auth service module
  - Implement login function that calls Fleet Auth Service
  - Implement refresh function that calls refresh token endpoint
  - Handle API errors and network failures
  - _Requirements: 1.1, 1.4_

- [ ]* 2.4 Write unit tests for auth service
  - Test login with valid credentials
  - Test login with invalid credentials
  - Test token refresh success and failure
  - _Requirements: 1.1, 1.3, 1.4, 1.5_

- [x] 2.5 Create AuthContext with React Context API
  - Implement authentication state management
  - Implement login, logout, and refreshToken methods
  - Add automatic token refresh mechanism with interval checking
  - Decode token to extract user information
  - _Requirements: 1.1, 1.2, 1.4, 1.5, 5.5_

- [ ]* 2.6 Write property test for authentication state updates
  - **Property 11: Authentication state changes trigger UI updates**
  - **Validates: Requirements 5.5**

- [x] 3. Create authentication UI components
- [x] 3.1 Build shadcn/ui base components
  - Create Button component with variants
  - Create Input component for form fields
  - Create Card component for layout
  - Create Alert component for messages
  - _Requirements: 6.3_

- [x] 3.2 Create LoginForm component
  - Build form with username and password fields
  - Implement form submission with validation
  - Display loading state during authentication
  - Show error messages for failed login
  - _Requirements: 1.1, 1.3_

- [x] 3.3 Create login page
  - Build login page layout using LoginForm
  - Add redirect logic after successful authentication
  - Style page consistent with fleet manager dashboard
  - _Requirements: 1.2, 6.1, 6.3_

- [x] 4. Implement trip data management
- [x] 4.1 Create trip data module
  - Define four predefined trips with GPS points
  - Include trip metadata (name, description, start/end locations)
  - Assign daysAgo values (1-4) to each trip
  - _Requirements: 2.1, 2.5_

- [ ]* 4.2 Write property test for date assignment
  - **Property 4: Date assignment follows fixed pattern**
  - **Validates: Requirements 2.5**

- [x] 4.3 Implement timestamp adjustment utility
  - Create function to adjust GPS point timestamps to target date
  - Preserve original time intervals between points
  - Return new array with adjusted timestamps
  - _Requirements: 3.3_

- [ ]* 4.4 Write property test for timestamp adjustment
  - **Property 7: Timestamp adjustment preserves time intervals**
  - **Validates: Requirements 3.3**

- [x] 4.5 Create trip service module
  - Implement function to get all trips
  - Implement function to get trip by ID
  - Implement function to prepare trip for simulation (adjust timestamps)
  - _Requirements: 2.2, 2.5, 3.3_

- [ ]* 4.6 Write property test for trip selection
  - **Property 1: Trip selection loads correct GPS data**
  - **Validates: Requirements 2.2**

- [x] 5. Create telematics service
- [x] 5.1 Implement GPS data transmission
  - Create function to send GPS points to Vehicle Telematics API
  - Include Authorization header with access token
  - Handle success and error responses
  - Handle network errors with appropriate messages
  - _Requirements: 3.1, 3.2, 3.4, 3.5, 3.6_

- [ ]* 5.2 Write property test for authorization header
  - **Property 6: Authorization header is always present**
  - **Validates: Requirements 3.2**

- [ ]* 5.3 Write property test for GPS transmission completeness
  - **Property 5: GPS transmission includes all points**
  - **Validates: Requirements 3.1**

- [x] 6. Build trip selection UI
- [x] 6.1 Create TripCard component
  - Display trip name and description
  - Show assigned date (calculated from daysAgo)
  - Display start location, end location, and GPS point count
  - Add visual indicator for selected state
  - Make card clickable for selection
  - _Requirements: 2.3_

- [ ]* 6.2 Write property test for trip preview information
  - **Property 2: Trip preview contains all required information**
  - **Validates: Requirements 2.3**

- [x] 6.3 Create TripSelector component
  - Display all four trip cards in a grid layout
  - Handle trip selection and update state
  - Enable simulation button when trip is selected
  - _Requirements: 2.1, 2.4_

- [ ]* 6.4 Write property test for simulation control enablement
  - **Property 3: Trip selection enables simulation control**
  - **Validates: Requirements 2.4**

- [x] 7. Implement map visualization
- [x] 7.1 Set up Leaflet map infrastructure
  - Create MapContainer with OpenStreetMap tiles
  - Configure map to be responsive
  - Add error handling for map initialization
  - _Requirements: 4.1_

- [x] 7.2 Create SimulationMap component
  - Display map with GPS points as markers
  - Draw polyline connecting GPS points
  - Calculate and apply map bounds to show entire route
  - _Requirements: 4.1, 4.5_

- [ ]* 7.3 Write property test for map bounds calculation
  - **Property 10: Map bounds contain all GPS points**
  - **Validates: Requirements 4.5**

- [ ]* 7.4 Write property test for GPS point display
  - **Property 8: Map displays all GPS points**
  - **Validates: Requirements 4.1**

- [x] 7.5 Implement GPS point animation
  - Add sequential marker display after simulation starts
  - Ensure markers appear in chronological order
  - Show completion indicator when all points are displayed
  - _Requirements: 4.2, 4.3, 4.4_

- [ ]* 7.6 Write property test for chronological ordering
  - **Property 9: GPS points appear in chronological order**
  - **Validates: Requirements 4.3**

- [x] 8. Create simulator page and integrate components
- [x] 8.1 Build simulator page layout
  - Create protected route that requires authentication
  - Add logout button in header
  - Integrate TripSelector component
  - Integrate SimulationMap component
  - Add simulation control button
  - _Requirements: 6.2, 6.4_

- [x] 8.2 Implement simulation flow
  - Handle simulation button click
  - Prepare trip data with timestamp adjustment
  - Call telematics service to send GPS data
  - Show loading indicator during transmission
  - Trigger map animation on success
  - Display success message when complete
  - _Requirements: 3.1, 3.3, 5.1, 5.2_

- [x] 8.3 Add error handling and feedback
  - Display error alerts for API failures
  - Display error alerts for network issues
  - Provide retry option on errors
  - Enable trip reselection after completion
  - _Requirements: 3.5, 3.6, 5.3, 5.4_

- [x] 9. Implement common UI components
- [x] 9.1 Create LoadingSpinner component
  - Build spinner with animation
  - Make it reusable across the app
  - _Requirements: 5.1_

- [x] 9.2 Create ErrorAlert component
  - Display error messages with details
  - Include dismiss functionality
  - Style consistently with design system
  - _Requirements: 1.3, 3.5, 3.6, 5.3_

- [x] 9.3 Create SuccessAlert component
  - Display success messages
  - Include dismiss functionality
  - Style consistently with design system
  - _Requirements: 5.2_

- [x] 10. Set up app routing and layout
- [x] 10.1 Configure app layout
  - Wrap app with AuthProvider
  - Set up global styles
  - Configure fonts and theme
  - _Requirements: 6.3_

- [x] 10.2 Create root page with redirect logic
  - Redirect authenticated users to simulator
  - Redirect unauthenticated users to login
  - _Requirements: 6.1, 6.2_

- [x] 10.3 Implement logout functionality
  - Clear tokens on logout
  - Redirect to login page
  - Update authentication state
  - _Requirements: 6.4, 6.5_

- [x] 11. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 12. Add environment configuration and documentation
- [x] 12.1 Create environment variable configuration
  - Set up .env.example with API URLs
  - Document required environment variables
  - Configure Next.js to use public environment variables
  - _Requirements: All_

- [x] 12.2 Write README documentation
  - Document setup instructions
  - Explain how to run the application
  - List environment variables
  - Provide usage instructions
  - _Requirements: All_

- [x] 13. Final testing and polish
- [x] 13.1 Test complete authentication flow
  - Test login with valid credentials
  - Test login with invalid credentials
  - Test automatic token refresh
  - Test logout functionality
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_

- [x] 13.2 Test complete simulation flow
  - Test trip selection for all four trips
  - Test GPS data transmission
  - Test map visualization and animation
  - Test error handling
  - Test success feedback
  - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 3.1, 3.2, 3.3, 3.4, 4.1, 4.2, 4.3, 4.4, 4.5, 5.1, 5.2_

- [x] 13.3 Verify responsive design
  - Test on mobile viewport
  - Test on tablet viewport
  - Test on desktop viewport
  - Ensure map is responsive
  - _Requirements: 6.3_

- [x] 14. Final Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.
