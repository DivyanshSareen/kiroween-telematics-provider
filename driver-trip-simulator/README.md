# Driver Trip Simulator

A Next.js web application that enables drivers to authenticate and simulate vehicle trips by sending GPS data to the vehicle telematics API. The application provides a simple interface for drivers to select from four predefined trip routes and visualize the GPS points being transmitted in real-time on a map.

## Features

- **Driver Authentication**: Secure login with JWT tokens and automatic token refresh
- **Predefined Trip Routes**: Four distinct trip routes, each assigned to one of the last four days
- **Interactive Map Visualization**: Real-time GPS data visualization using Leaflet
- **GPS Data Transmission**: Send complete trip data to the Vehicle Telematics API
- **Real-time Feedback**: Loading indicators, success messages, and error handling
- **Responsive Design**: Clean, mobile-friendly interface

## Prerequisites

- Node.js 18 or higher
- npm or yarn package manager
- Access to Fleet Auth Service API
- Access to Vehicle Telematics API

## Setup Instructions

### 1. Install Dependencies

```bash
npm install
```

### 2. Configure Environment Variables

Copy the `.env.example` file to `.env.local`:

```bash
cp .env.example .env.local
```

The `.env.local` file should contain:

```env
# Fleet Auth Service API URL
# Used for driver authentication (login, token refresh)
NEXT_PUBLIC_AUTH_API_URL=https://fleet-auth-service.onrender.com/api/v1

# Vehicle Telematics API URL
# Used for sending GPS data during trip simulation
NEXT_PUBLIC_TELEMATICS_API_URL=https://vehicle-telematics-api.onrender.com/api
```

**Note**: These environment variables are prefixed with `NEXT_PUBLIC_` to make them available in the browser. Update the URLs if you're using different API endpoints.

### 3. Run the Development Server

```bash
npm run dev
```

The application will be available at [http://localhost:3000](http://localhost:3000).

### 4. Build for Production

To create an optimized production build:

```bash
npm run build
npm start
```

The production server will run on [http://localhost:3000](http://localhost:3000).

## Usage Instructions

### Logging In

1. Navigate to the application URL
2. Enter your driver credentials (username and password)
3. Click "Login" to authenticate
4. Upon successful authentication, you'll be redirected to the trip simulator

### Simulating a Trip

1. **Select a Trip**: Choose one of the four available trip routes by clicking on a trip card
   - Each trip shows the assigned date, start/end locations, and number of GPS points
   - Trip 1: Yesterday
   - Trip 2: Two days ago
   - Trip 3: Three days ago
   - Trip 4: Four days ago

2. **Start Simulation**: Click the "Start Simulation" button
   - The application will adjust timestamps to the trip's assigned date
   - GPS data will be sent to the Vehicle Telematics API
   - A loading indicator will show during transmission

3. **View Results**: 
   - On success, GPS points will animate sequentially on the map
   - A success message will confirm the transmission
   - You can select and simulate another trip

4. **Logout**: Click the "Logout" button in the header to end your session

### Error Handling

- **Invalid Credentials**: An error message will display if login fails
- **Network Errors**: Connection issues will show an error with a retry option
- **API Errors**: Specific error messages from the API will be displayed
- **Token Expiration**: Tokens are automatically refreshed; if refresh fails, you'll be redirected to login

## Environment Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `NEXT_PUBLIC_AUTH_API_URL` | Fleet Auth Service API base URL | Yes | `https://fleet-auth-service.onrender.com/api/v1` |
| `NEXT_PUBLIC_TELEMATICS_API_URL` | Vehicle Telematics API base URL | Yes | `https://vehicle-telematics-api.onrender.com/api` |

## Testing

### Run All Tests

```bash
npm test
```

This runs both unit tests and property-based tests using Vitest.

### Test Coverage

The application includes:
- **Unit Tests**: Service layer functions, utilities, and component logic
- **Property-Based Tests**: Universal properties verified across random inputs using fast-check

## Technology Stack

- **Framework**: Next.js 16 with App Router
- **UI Library**: React 19
- **Styling**: Tailwind CSS 4
- **UI Components**: Radix UI primitives with shadcn/ui
- **Maps**: Leaflet with react-leaflet
- **State Management**: React Context API
- **Testing**: Vitest for unit tests, fast-check for property-based testing
- **Authentication**: JWT tokens with automatic refresh

## Project Structure

```
driver-trip-simulator/
├── app/                      # Next.js App Router pages
│   ├── (auth)/              # Authentication routes
│   │   └── login/           # Login page
│   ├── simulator/           # Simulator page (protected)
│   ├── layout.tsx           # Root layout
│   └── page.tsx             # Home page with redirect logic
├── components/              # React components
│   ├── auth/               # Authentication components
│   ├── simulator/          # Trip simulation components
│   ├── common/             # Shared components
│   └── ui/                 # Base UI components (shadcn/ui)
├── contexts/               # React Context providers
│   └── auth-context.jsx    # Authentication state management
├── lib/                    # Utility functions and services
│   ├── auth-service.js     # Authentication API calls
│   ├── telematics-service.js # GPS data transmission
│   ├── token-manager.js    # JWT token management
│   ├── trip-data.js        # Predefined trip routes
│   └── trip-service.js     # Trip data operations
└── public/                 # Static assets
```

## API Integration

### Fleet Auth Service

- **Base URL**: Configured via `NEXT_PUBLIC_AUTH_API_URL`
- **Endpoints**:
  - `POST /auth/login` - Driver authentication
  - `POST /auth/refresh` - Token refresh

### Vehicle Telematics API

- **Base URL**: Configured via `NEXT_PUBLIC_TELEMATICS_API_URL`
- **Endpoints**:
  - `POST /gps` - Submit GPS data (requires Authorization header)

## Troubleshooting

### Map Not Displaying

If the map doesn't render:
1. Check browser console for errors
2. Ensure Leaflet CSS is loaded
3. Verify GPS coordinates are valid
4. Try refreshing the page

### Authentication Issues

If you can't log in:
1. Verify the `NEXT_PUBLIC_AUTH_API_URL` is correct
2. Check that the Fleet Auth Service is running
3. Ensure your credentials are valid
4. Check browser console for network errors

### GPS Data Not Sending

If simulation fails:
1. Verify the `NEXT_PUBLIC_TELEMATICS_API_URL` is correct
2. Check that you're authenticated (valid token)
3. Ensure the Vehicle Telematics API is running
4. Check browser console for error details

## License

This project is part of the fleet management system.
