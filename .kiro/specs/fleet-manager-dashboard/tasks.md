# Implementation Plan

- [x] 1. Initialize Next.js project with shadcn/ui
  - Create new Next.js 14+ project with App Router
  - Install and configure Tailwind CSS
  - Initialize shadcn/ui and install base components (button, card, input, dialog, alert)
  - Install additional dependencies (react-hook-form, lucide-react)
  - Set up project folder structure (app, components, lib, contexts, hooks)
  - _Requirements: 7.1, 7.2_

- [x] 2. Implement token management and API utilities
  - Create token-manager.js with functions to store, retrieve, and validate tokens in localStorage
  - Implement JWT expiration checking logic
  - Create api.js with fetch wrapper that adds Authorization headers
  - Implement error handling for 401 responses
  - _Requirements: 2.3, 5.1, 5.2_

- [x] 3. Create authentication services
  - Implement auth-service.js with register, login, and refresh functions
  - Create driver-service.js with createDriver function
  - Add proper error handling and response parsing
  - _Requirements: 1.2, 2.2, 3.3_

- [x] 4. Build authentication context and provider
  - Create auth-context.jsx with AuthProvider component
  - Implement state management for user, isAuthenticated, and isLoading
  - Add login, register, logout, and refreshToken methods
  - Implement automatic token refresh logic (check every minute, refresh if expiring within 5 minutes)
  - Create useAuth custom hook for easy context consumption
  - _Requirements: 2.3, 2.4, 5.1, 5.2, 5.3_

- [x] 5. Create registration page and form
  - Create app/(auth)/register/page.jsx with centered layout
  - Build register-form.jsx component with email, password, fleet_name, and full_name fields
  - Implement form validation (email format, password requirements)
  - Add password strength indicator
  - Display success message and redirect to login on successful registration
  - Show error messages from API
  - Add link to login page
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 7.3, 7.4_

- [x] 6. Create login page and form
  - Create app/(auth)/login/page.jsx with centered layout
  - Build login-form.jsx component with email and password fields
  - Implement form validation
  - Call login method from AuthContext on submit
  - Display loading state during authentication
  - Show error messages for failed login
  - Add link to registration page
  - _Requirements: 2.1, 2.2, 2.5, 7.3, 7.4_

- [x] 7. Build dashboard layout with header
  - Create app/dashboard/layout.jsx as protected route wrapper
  - Implement redirect to login if not authenticated
  - Build header.jsx component with app title, user name display, and logout button
  - Implement logout functionality that clears tokens and redirects
  - Style header with Tailwind (border-b, flex layout)
  - _Requirements: 2.6, 6.1, 6.2, 6.3, 6.4, 7.5_

- [x] 8. Create driver list and card components
  - Create app/dashboard/page.jsx as main dashboard view
  - Build driver-list.jsx component with grid layout
  - Implement driver-card.jsx using shadcn/ui Card component
  - Display driver information (username, full name, phone) with Lucide icons
  - Show assigned vehicle details in muted text
  - Add empty state message when no drivers exist
  - Implement local state to store created drivers
  - _Requirements: 4.1, 4.2, 4.3, 7.2, 7.3_

- [x] 9. Implement create driver dialog
  - Build create-driver-dialog.jsx using shadcn/ui Dialog component
  - Add form with username, full_name, and phone_number fields
  - Implement form validation (username format, phone format)
  - Call driverService.createDriver on submit
  - Display loading state during API call
  - Show success state with temporary password in large monospace font
  - Add copy-to-clipboard button for password
  - Display vehicle assignment details
  - Update driver list after successful creation
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.7, 7.3, 7.4_

- [x] 10. Add "Create Driver" button to dashboard
  - Add button at top of driver list to open create driver dialog
  - Use shadcn/ui Button component with primary styling
  - Position button prominently above driver grid
  - _Requirements: 3.1, 4.4_

- [x] 11. Implement automatic token refresh mechanism
  - Add useEffect in AuthProvider to check token expiration every minute
  - Call refreshToken method when token is expiring within 5 minutes
  - Handle refresh failures by logging out user
  - Update stored tokens with new values from refresh response
  - _Requirements: 5.1, 5.2, 5.3_

- [x] 12. Add loading and error states throughout app
  - Implement loading spinner component using Lucide Loader2 icon
  - Add loading states to all forms (disable buttons, show spinner)
  - Create error-alert.jsx component using shadcn/ui Alert
  - Display errors prominently in forms and pages
  - Add success alerts for successful operations
  - _Requirements: 7.3, 7.4_

- [x] 13. Style and polish the UI
  - Apply consistent spacing and padding throughout (p-4, p-6, space-y-4)
  - Ensure responsive grid layouts work on different screen sizes
  - Add hover effects to cards (hover:shadow-lg transition)
  - Verify color scheme consistency (primary, destructive, muted)
  - Test all interactive elements for visual feedback
  - Ensure proper contrast for accessibility
  - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5_
