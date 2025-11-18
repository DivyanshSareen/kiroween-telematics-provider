# Fleet Manager Dashboard - Design Document

## Overview

The Fleet Manager Dashboard is a modern web application built with Next.js that provides an intuitive interface for fleet managers to register, authenticate, and manage driver accounts. The application integrates with the Fleet Authentication Service API and implements modern UI/UX patterns with automatic token management and responsive design.

### Technology Stack

- **Frontend Framework**: Next.js 14+ (App Router)
- **UI Component Library**: shadcn/ui for beautiful, accessible components
- **Styling**: Tailwind CSS
- **State Management**: React Context API for authentication state
- **HTTP Client**: Fetch API (native) for API communication
- **Form Management**: React Hook Form
- **Build Tool**: Next.js built-in (Turbopack)
- **Icons**: Lucide React

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────┐
│                  Browser (Client)                    │
│                                                      │
│  ┌────────────────────────────────────────────┐    │
│  │         React Application (SPA)             │    │
│  │                                              │    │
│  │  ┌──────────────┐  ┌──────────────────┐   │    │
│  │  │   UI Layer   │  │  State Management │   │    │
│  │  │  (Components)│  │   (Context API)   │   │    │
│  │  └──────────────┘  └──────────────────┘   │    │
│  │                                              │    │
│  │  ┌──────────────┐  ┌──────────────────┐   │    │
│  │  │ API Service  │  │  Local Storage   │   │    │
│  │  │   (Axios)    │  │  (Token Store)   │   │    │
│  │  └──────────────┘  └──────────────────┘   │    │
│  └────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────┘
                        │
                        │ HTTPS
                        ▼
┌─────────────────────────────────────────────────────┐
│      Fleet Authentication Service API                │
│      https://fleet-auth-service.onrender.com        │
└─────────────────────────────────────────────────────┘
```

### Application Structure

```
fleet-manager-dashboard/
├── public/
├── app/
│   ├── (auth)/
│   │   ├── login/
│   │   │   └── page.jsx
│   │   └── register/
│   │       └── page.jsx
│   ├── dashboard/
│   │   ├── layout.jsx
│   │   └── page.jsx
│   ├── layout.jsx
│   └── page.jsx
├── components/
│   ├── ui/              # shadcn/ui components
│   │   ├── button.jsx
│   │   ├── card.jsx
│   │   ├── input.jsx
│   │   ├── dialog.jsx
│   │   ├── alert.jsx
│   │   └── ...
│   ├── auth/
│   │   ├── login-form.jsx
│   │   └── register-form.jsx
│   ├── drivers/
│   │   ├── driver-list.jsx
│   │   ├── driver-card.jsx
│   │   └── create-driver-dialog.jsx
│   ├── layout/
│   │   └── header.jsx
│   └── common/
│       ├── loading-spinner.jsx
│       └── error-alert.jsx
├── contexts/
│   └── auth-context.jsx
├── lib/
│   ├── api.js
│   ├── auth-service.js
│   ├── driver-service.js
│   ├── token-manager.js
│   └── utils.js
├── hooks/
│   └── use-auth.js
├── package.json
├── next.config.js
├── tailwind.config.js
└── components.json      # shadcn/ui config
```

## Components and Interfaces

### 1. Authentication Context

Manages global authentication state and provides auth methods to all components.

```javascript
// AuthContext structure
const AuthContext = {
  user: null,              // User object or null
  isAuthenticated: false,  // Boolean
  isLoading: false,        // Boolean
  login: async (email, password) => {},
  register: async (data) => {},
  logout: () => {},
  refreshToken: async () => {}
}

// User object structure
const user = {
  id: '',
  email: '',
  role: 'fleet_manager',  // or 'driver'
  fleet_id: 0,
  full_name: '',
  is_active: true
}
```

**Key Responsibilities:**
- Store and manage user authentication state
- Handle login, register, and logout operations
- Automatically refresh tokens before expiration
- Provide authentication status to all components

### 2. Token Manager Utility

Handles secure storage and retrieval of authentication tokens.

```javascript
// Token Manager functions
const tokenManager = {
  setTokens: (accessToken, refreshToken) => {},
  getAccessToken: () => {},
  getRefreshToken: () => {},
  clearTokens: () => {},
  isTokenExpiringSoon: () => {}
}
```

**Implementation Details:**
- Store tokens in localStorage with keys: `access_token`, `refresh_token`
- Parse JWT to extract expiration time
- Check if token expires within 5 minutes
- Clear all tokens on logout

### 3. API Service Layer

Centralized fetch wrapper with authentication handling.

```javascript
// Base API configuration
const API_BASE_URL = 'https://fleet-auth-service.onrender.com/api/v1';

// Fetch wrapper with auth token
async function apiRequest(endpoint, options = {}) {
  const token = tokenManager.getAccessToken();
  
  const config = {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token && { Authorization: `Bearer ${token}` }),
      ...options.headers,
    },
  };

  const response = await fetch(`${API_BASE_URL}${endpoint}`, config);
  
  // Handle 401 errors
  if (response.status === 401) {
    // Attempt token refresh or redirect to login
  }
  
  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || 'API request failed');
  }
  
  return response.json();
}
```

### 4. Auth Service

Handles all authentication-related API calls.

```javascript
// Auth Service functions
const authService = {
  register: async (data) => {
    // data: { email, password, fleet_name, full_name }
    return apiRequest('/auth/register/fleet-manager', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },
  
  login: async (credentials) => {
    // credentials: { email, password }
    return apiRequest('/auth/login', {
      method: 'POST',
      body: JSON.stringify(credentials),
    });
  },
  
  refresh: async (refreshToken) => {
    return apiRequest('/auth/refresh', {
      method: 'POST',
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
  }
};

// Response structures
// LoginResponse: { access_token, refresh_token, expires_in, user }
// RegisterResponse: { message, user }
```

### 5. Driver Service

Handles driver management API calls.

```javascript
// Driver Service functions
const driverService = {
  createDriver: async (data) => {
    // data: { username, full_name, phone_number }
    return apiRequest('/users/drivers', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },
  
  listDrivers: async () => {
    // Note: This endpoint may need to be implemented in the backend
    // For now, we'll store created drivers in local state
    return [];
  }
};

// Response structures
// CreateDriverResponse: { message, driver, temporary_password, vehicle, instructions }
// Driver: { id, username, full_name, phone_number, role, fleet_id, vehicle_id }
// Vehicle: { id, name, make, model, year, vin }
```

### 6. UI Components

#### LoginForm Component (login-form.jsx)
- Uses shadcn/ui Input and Button components
- Email and password input fields
- Form validation with error messages
- Submit button with loading state
- Link to registration page
- Display API error messages using Alert component

#### RegisterForm Component (register-form.jsx)
- Uses shadcn/ui Input, Button components
- Email, password, fleet name, and full name fields
- Password strength indicator
- Form validation (email format, password requirements)
- Submit button with loading state
- Link to login page
- Success message with redirect

#### DriverList Component (driver-list.jsx)
- Grid layout using Tailwind CSS grid
- Each driver shows: username, full name, phone, vehicle info
- Empty state message when no drivers exist
- "Create Driver" button at the top using shadcn/ui Button
- Refresh automatically after driver creation

#### DriverCard Component (driver-card.jsx)
- Uses shadcn/ui Card component
- Displays driver information with icons from Lucide React
- Shows assigned vehicle details
- Hover effects using Tailwind

#### CreateDriverDialog Component (create-driver-dialog.jsx)
- Uses shadcn/ui Dialog component
- Username, full name, phone number inputs
- Form validation with React Hook Form
- Submit button with loading state
- Success state showing temporary password prominently
- Copy-to-clipboard button for password
- Vehicle assignment details display

#### Header Component (header.jsx)
- App title/logo on left
- User name and logout button on right
- Uses shadcn/ui Button for logout
- Responsive layout with Tailwind

#### Dashboard Layout (dashboard/layout.jsx)
- Next.js layout component
- Includes Header component
- Protected route logic (redirects if not authenticated)
- Main content area with proper spacing

## Data Models

### Authentication Flow Data

```javascript
// Stored in Context
const authState = {
  user: null,              // User object or null
  isAuthenticated: false,
  isLoading: false
}

// Stored in localStorage
const storedTokens = {
  access_token: '',
  refresh_token: ''
}
```

### Driver Management Data

```javascript
// In-memory state (stored in component state)
const driverState = {
  drivers: [],           // Array of driver objects
  isLoading: false,
  error: null
}
```

## Error Handling

### Error Types and Handling Strategy

1. **Network Errors**
   - Display: "Unable to connect to server. Please check your internet connection."
   - Action: Retry button

2. **Authentication Errors (401)**
   - Display: "Session expired. Please log in again."
   - Action: Redirect to login page, clear tokens

3. **Validation Errors (400)**
   - Display: Specific field errors from API response
   - Action: Highlight invalid fields

4. **Server Errors (500)**
   - Display: "Something went wrong. Please try again later."
   - Action: Retry button

5. **Token Refresh Failure**
   - Action: Automatic logout and redirect to login

### Error Display Component

```javascript
// ErrorAlert component props
const errorAlertProps = {
  message: '',           // Error message string
  variant: 'destructive', // or 'default'
  onClose: () => {}      // Optional close handler
}
```

Use shadcn/ui's Alert component for consistent error display across the app.

## Testing Strategy

### Unit Tests
- Token manager utility functions
- Form validation logic
- API service methods (mocked)
- Context state management

### Integration Tests
- Authentication flow (register → login → dashboard)
- Driver creation flow
- Token refresh mechanism
- Protected route access control

### Component Tests
- Form submission and validation
- Error message display
- Loading states
- User interactions (button clicks, form inputs)

### E2E Tests (Optional)
- Complete user journey: register → login → create driver → logout
- Token expiration and refresh
- Error scenarios

## UI/UX Design Specifications

### Color Scheme

Using shadcn/ui default theme with Tailwind CSS:

```javascript
// Primary colors (blue theme)
// - primary: hsl(221.2 83.2% 53.3%)
// - primary-foreground: hsl(210 40% 98%)

// Destructive (errors)
// - destructive: hsl(0 84.2% 60.2%)
// - destructive-foreground: hsl(210 40% 98%)

// Success (using green from Tailwind)
// - green-600: #16a34a

// Muted (secondary text)
// - muted: hsl(210 40% 96.1%)
// - muted-foreground: hsl(215.4 16.3% 46.9%)
```

### Layout Specifications

- **Header Height**: 64px
- **Content Max Width**: 1200px
- **Content Padding**: 24px
- **Card Spacing**: 16px gap in grid
- **Form Field Spacing**: 16px vertical margin
- **Button Height**: 40px (medium size)

### Responsive Breakpoints

- **Desktop**: 1024px and above (primary target)
- **Tablet**: 768px - 1023px (should work but not primary focus)
- **Mobile**: Below 768px (basic functionality)

### Typography

Using shadcn/ui typography with Tailwind:

- **Headings**: 
  - text-3xl (30px) for page titles
  - text-2xl (24px) for section titles
  - text-xl (20px) for card titles
- **Body**: text-base (16px) for regular text
- **Buttons**: text-sm (14px), medium weight
- **Font Family**: Default system fonts (Inter or similar)

### Component Styling

#### Login/Register Pages
- Centered shadcn/ui Card (max-width: 450px)
- White background with border
- Logo/title at top
- Form fields with proper spacing (space-y-4)
- Full-width Button component
- Link to alternate page at bottom

#### Dashboard Layout
- Header with border-b
- User info and logout Button aligned right
- Main content area with padding
- Page title with text-3xl

#### Driver List
- Grid layout (grid-cols-1 md:grid-cols-2 lg:grid-cols-3)
- shadcn/ui Card components
- Driver info with Lucide icons
- Vehicle info in text-muted-foreground
- Hover effect (hover:shadow-lg transition)

#### Create Driver Dialog
- shadcn/ui Dialog component centered
- Max-width: 600px
- Form with clear labels
- Success state shows password in font-mono text-2xl
- Copy button using Lucide Copy icon
- Clear call-to-action buttons

### Loading States

- **Page Load**: Full-page spinner using Lucide Loader2 icon with animate-spin
- **Form Submit**: Button shows Loader2 icon, disabled state
- **Data Fetch**: Simple loading text or skeleton (optional)

### Success/Error Feedback

- **Success**: shadcn/ui Alert with green styling, auto-dismiss after 5 seconds
- **Error**: Alert with variant="destructive" above form
- **Info**: Alert with default variant for informational messages

## Security Considerations

1. **Token Storage**: Use localStorage (acceptable for this use case)
2. **XSS Prevention**: React's built-in escaping, no dangerouslySetInnerHTML
3. **HTTPS Only**: All API calls over HTTPS
4. **Token Expiration**: Automatic refresh before expiration
5. **Logout on Auth Failure**: Clear tokens and redirect on 401
6. **Password Validation**: Enforce strong password requirements client-side
7. **No Sensitive Data in URL**: Use POST requests for credentials

## Performance Considerations

1. **Code Splitting**: Lazy load routes for faster initial load
2. **Memoization**: Use React.memo for expensive components
3. **Debouncing**: Debounce form validation
4. **Optimistic Updates**: Update UI before API confirmation where appropriate
5. **Caching**: Cache driver list in memory, refresh on create

## Accessibility

1. **Keyboard Navigation**: All interactive elements accessible via keyboard
2. **ARIA Labels**: Proper labels for screen readers
3. **Focus Management**: Clear focus indicators
4. **Color Contrast**: WCAG AA compliance for text
5. **Error Announcements**: Screen reader announcements for errors

## Future Enhancements (Out of Scope)

- Driver editing and deletion
- Vehicle management
- Fleet analytics dashboard
- Real-time notifications
- Mobile app version
- Multi-language support
- Dark mode theme
