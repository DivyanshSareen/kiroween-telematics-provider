# Fleet Authentication Service

A comprehensive authentication and authorization service for the fleet management platform, supporting fleet managers and drivers with role-based access control.

## Features

- **User Authentication**: Secure login/logout for fleet managers and drivers
- **Role-Based Access Control**: Separate permissions for fleet managers and drivers
- **JWT Token Management**: Stateless authentication with token refresh
- **User Management**: Fleet managers can create and manage driver accounts
- **Audit Logging**: Comprehensive security event logging
- **Supabase Integration**: Leverages Supabase Auth for secure user management

## Architecture

The service follows a clean architecture pattern with the following components:

- **Models**: Data structures and business entities
- **Services**: Business logic and interfaces
- **Handlers**: HTTP request handlers
- **Middleware**: Authentication and authorization middleware
- **Client**: External service integrations (Supabase)
- **Config**: Configuration management

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Supabase project with Auth enabled
- PostgreSQL database

### Installation

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your environment variables
3. Install dependencies:
   ```bash
   go mod tidy
   ```

### Configuration

Set the following environment variables in your `.env` file:

```env
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=your-anon-key
SUPABASE_SERVICE_ROLE_KEY=your-service-role-key
JWT_SECRET=your-jwt-secret
DATABASE_URL=postgres://user:password@localhost:5432/fleet_db
PORT=8080
```

### Running the Service

```bash
go run cmd/server/main.go
```

The service will start on the configured port (default: 8080).

### Health Check

Check if the service is running:

```bash
curl http://localhost:8080/health
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register/fleet-manager` - Register a fleet manager
- `POST /api/v1/auth/register/driver` - Register a driver (internal use)
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh JWT token
- `POST /api/v1/auth/reset-password` - Request password reset

### User Management (Fleet Managers Only)
- `POST /api/v1/users/drivers` - Create driver account
- `GET /api/v1/users/drivers` - List fleet drivers
- `PUT /api/v1/users/drivers/{id}/deactivate` - Deactivate driver
- `PUT /api/v1/users/drivers/{id}/reset-password` - Reset driver password

### Audit
- `GET /api/v1/audit/events` - Query audit trail (admin only)

## Development

### Project Structure

```
fleet-auth-service/
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── client/          # External service clients
│   ├── config/          # Configuration management
│   ├── handler/         # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── models/          # Data models
│   ├── repository/      # Data access layer
│   └── service/         # Business logic
├── .env.example         # Environment variables template
├── go.mod              # Go module definition
└── README.md           # This file
```

### Testing

Run tests:
```bash
go test ./...
```

### Building

Build the service:
```bash
go build -o bin/fleet-auth-service cmd/server/main.go
```

## Integration

This service is designed to integrate with:

- **Fleet Dashboard API**: Provides authentication middleware
- **GPS Generator Service**: Authenticates driver GPS submissions
- **Supabase**: Handles user authentication and JWT tokens

## Security Considerations

- JWT tokens have short expiration times (15 minutes for access tokens)
- All authentication events are logged for audit purposes
- Fleet boundaries are strictly enforced to prevent cross-fleet access
- Password complexity requirements are enforced through Supabase
- Rate limiting should be implemented at the reverse proxy level

## License

This project is part of the fleet management platform.