# Fleet Dashboard API

A RESTful API service for fleet management dashboards, providing endpoints for vehicle monitoring, trip analytics, and driver performance tracking.

## Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL database (Supabase)
- Access to existing fleet management database with tables: fleets, vehicles, drivers, trips, gps_pings

### Installation

1. Clone the repository and navigate to the project directory:
```bash
cd fleet-dashboard-api
```

2. Install dependencies:
```bash
go mod download
```

3. Create a `.env` file based on `.env.example`:
```bash
cp .env.example .env
```

4. Update the `.env` file with your database credentials and configuration.

### Running the Application

```bash
go run cmd/server/main.go
```

The server will start on the port specified in your `.env` file (default: 8080).

### Building

```bash
go build -o bin/fleet-dashboard-api cmd/server/main.go
```

## Configuration

All configuration is managed through environment variables. See `.env.example` for available options:

- `PORT`: HTTP server port (default: 8080)
- `ENVIRONMENT`: Application environment (development/production)
- `DATABASE_URL`: PostgreSQL connection string
- `DB_MAX_CONNECTIONS`: Maximum database connections (default: 25)
- `DB_CONNECTION_TIMEOUT`: Database connection timeout (default: 10s)
- `ALLOWED_ORIGINS`: Comma-separated list of allowed CORS origins
- `DEFAULT_FLEET_ID`: Default fleet ID for development

## API Documentation

(To be added in subsequent tasks)

## Development

Project structure follows standard Go layout:

```
fleet-dashboard-api/
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── handler/         # HTTP handlers
│   ├── service/         # Business logic
│   ├── repository/      # Data access layer
│   ├── models/          # Domain models
│   └── middleware/      # HTTP middleware
├── .env.example         # Example environment variables
├── go.mod              # Go module definition
└── README.md           # This file
```

## License

See LICENSE file for details.
