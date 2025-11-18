# Fleet Authentication Service - API Flow Guide

This guide demonstrates the complete authentication flow for the Fleet Authentication Service, including registration, login, driver creation, and token refresh.

## Base URL

```
https://fleet-auth-service.onrender.com
```

## API Flows

### 1. Fleet Manager Registration

Register a new fleet manager account. This creates both a user account and a fleet organization.

**Endpoint:** `POST /api/v1/auth/register/fleet-manager`

**Request:**
```bash
curl --location 'https://fleet-auth-service.onrender.com/api/v1/auth/register/fleet-manager' \
--header 'Content-Type: application/json' \
--data-raw '{
  "email": "manager@fleet.com",
  "password": "Manager123!",
  "fleet_name": "Test Fleet Co",
  "full_name": "John Manager"
}'
```

**Response:**
```json
{
  "message": "Fleet manager registered successfully",
  "user": {
    "email": "manager@fleet.com",
    "fleet_id": 686236201515453574,
    "full_name": "John Manager",
    "id": "b3b53fa5-6074-42ad-ac01-51207125f14a",
    "role": "fleet_manager"
  }
}
```

---

### 2. Fleet Manager Login

Authenticate as a fleet manager to receive access and refresh tokens.

**Endpoint:** `POST /api/v1/auth/login`

**Request:**
```bash
curl --location 'https://fleet-auth-service.onrender.com/api/v1/auth/login' \
--header 'Content-Type: application/json' \
--data-raw '{
  "email": "manager@fleet.com",
  "password": "Manager123!"
}'
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsImtpZCI6InQydE5reE8vemJHS09XdkkiLCJ0eXA...",
  "refresh_token": "yokeelkmz6hv",
  "expires_in": 3600,
  "user": {
    "id": "b3b53fa5-6074-42ad-ac01-51207125f14a",
    "email": "manager@fleet.com",
    "role": "fleet_manager",
    "fleet_id": 686236201515453568,
    "full_name": "John Manager",
    "is_active": true,
    "created_at": "0001-01-01T00:00:00Z",
    "updated_at": "0001-01-01T00:00:00Z"
  }
}
```

**Note:** Save the `access_token` for authenticated requests and `refresh_token` for token renewal.

---

### 3. Create Driver Account

Fleet managers can create driver accounts. This automatically assigns a placeholder vehicle to the driver.

**Endpoint:** `POST /api/v1/users/drivers`

**Authentication:** Required (Bearer token)

**Request:**
```bash
curl --location 'https://fleet-auth-service.onrender.com/api/v1/users/drivers' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsImtpZCI6InQydE5reE8vemJHS09XdkkiLCJ0eXAiOiJKV1QifQ...' \
--data '{
  "username": "driver003",
  "full_name": "Tom Driver",
  "phone_number": "+1234567890"
}'
```

**Response:**
```json
{
  "driver": {
    "fleet_id": 686236201515453574,
    "full_name": "Tom Driver",
    "id": "f0a26f41-d465-458d-81af-01ac6d0ecb58",
    "phone_number": "+1234567890",
    "role": "driver",
    "username": "driver003",
    "vehicle_id": 1117386398338240075
  },
  "instructions": "Please provide this temporary password to the driver. They should change it upon first login.",
  "message": "Driver account created successfully",
  "temporary_password": "Fq8%!JK8kwBT",
  "vehicle": {
    "id": 1117386398338240075,
    "make": "Generic",
    "model": "Placeholder",
    "name": "Dummy Vehicle - driver003",
    "vin": "DUMMY1763480611CY",
    "year": 2025
  }
}
```

**Important:** The `temporary_password` must be provided to the driver for their first login.

---

### 4. Driver Login

Drivers authenticate using their username and temporary password (or updated password).

**Endpoint:** `POST /api/v1/auth/login`

**Request:**
```bash
curl --location 'https://fleet-auth-service.onrender.com/api/v1/auth/login' \
--header 'Content-Type: application/json' \
--data '{
  "username": "driver003",
  "password": "Fq8%!JK8kwBT"
}'
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsImtpZCI6InQydE5reE8vemJHS09XdkkiLCJ0e5faWQiOiJjMzYwMDE2MC0zNDZjLTQzOGItOTQ5ZS0zZDkzMzBkMTRiYmIiLCJpc19hbm9ueW1vdXMiOmZhbHNlfQ...",
  "refresh_token": "54lkkp5xn44k",
  "expires_in": 3600,
  "user": {
    "id": "f0a26f41-d465-458d-81af-01ac6d0ecb58",
    "email": "driver003@driver.fleet.local",
    "username": "driver003",
    "role": "driver",
    "fleet_id": 686236201515453568,
    "is_active": true,
    "created_at": "0001-01-01T00:00:00Z",
    "updated_at": "0001-01-01T00:00:00Z"
  }
}
```

**Note:** Drivers receive an auto-generated email address in the format `{username}@driver.fleet.local`.

---

### 5. Refresh Access Token

Use the refresh token to obtain a new access token without re-authenticating.

**Endpoint:** `POST /api/v1/auth/refresh`

**Request:**
```bash
curl --location 'https://fleet-auth-service.onrender.com/api/v1/auth/refresh' \
--header 'Content-Type: application/json' \
--data '{
  "refresh_token": "54lkkp5xn44k"
}'
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsImtpZCI6InQydE5reE8vemJHS09XdkkiLCJ0eXAiOiJKV1QifQ...",
  "refresh_token": "4dfm5jnqrtph",
  "expires_in": 3600,
  "user": {
    "id": "f0a26f41-d465-458d-81af-01ac6d0ecb58",
    "email": "driver003@driver.fleet.local",
    "username": "driver003",
    "role": "driver",
    "fleet_id": 686236201515453568,
    "is_active": true,
    "created_at": "0001-01-01T00:00:00Z",
    "updated_at": "0001-01-01T00:00:00Z"
  }
}
```

**Note:** A new refresh token is issued with each refresh request. Always use the latest refresh token.

---

## Complete Workflow Example

### Scenario: Fleet Manager Creates and Manages a Driver

1. **Register Fleet Manager**
   - Create fleet manager account with fleet organization
   - Receive user ID and fleet ID

2. **Login as Fleet Manager**
   - Authenticate with email and password
   - Receive access token and refresh token
   - Token expires in 3600 seconds (1 hour)

3. **Create Driver Account**
   - Use fleet manager's access token
   - Provide driver details (username, full name, phone)
   - System auto-generates temporary password
   - System auto-assigns placeholder vehicle
   - Share temporary password with driver

4. **Driver First Login**
   - Driver authenticates with username and temporary password
   - Receive driver's access token and refresh token
   - Driver should change password on first login (future feature)

5. **Token Refresh (When Needed)**
   - Before access token expires, use refresh token
   - Receive new access token and refresh token
   - Continue making authenticated requests

---

## Authentication Headers

For all authenticated endpoints, include the access token in the Authorization header:

```
Authorization: Bearer {access_token}
```

---

## Token Lifecycle

- **Access Token:** Valid for 3600 seconds (1 hour)
- **Refresh Token:** Use to obtain new access token before expiration
- **Best Practice:** Refresh token proactively before access token expires

---

## User Roles

- **fleet_manager:** Can create drivers, manage fleet operations
- **driver:** Can access driver-specific features, assigned to vehicles

---

## Key Features

1. **Automatic Vehicle Assignment:** When a driver is created, a placeholder vehicle is automatically assigned
2. **Temporary Passwords:** System generates secure temporary passwords for new drivers
3. **Auto-generated Emails:** Drivers receive email addresses in format `{username}@driver.fleet.local`
4. **Fleet Isolation:** All users are scoped to their fleet organization via `fleet_id`
5. **Token Rotation:** New refresh tokens issued with each refresh request for enhanced security
