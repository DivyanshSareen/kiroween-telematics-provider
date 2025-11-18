# Fleet Auth Service - Basic Flow API Tests

## 1. Register Fleet Manager

```bash
curl -X POST http://localhost:8080/api/v1/auth/register/fleet-manager \
  -H "Content-Type: application/json" \
  -d '{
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
    "fleet_id": 560695363520650820,
    "full_name": "John Manager",
    "id": "6e2bb957-44db-477f-9e9d-306b60a8a22d",
    "role": "fleet_manager"
  }
}
```

---

## 2. Login Fleet Manager

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "manager@fleet.com",
    "password": "Manager123!"
  }'
```

**Response:**
```json
{
  "access_token": "eyJhbGci...",
  "refresh_token": "cdmgif6hph5n",
  "expires_in": 3600,
  "user": {
    "id": "6e2bb957-44db-477f-9e9d-306b60a8a22d",
    "email": "manager@fleet.com",
    "role": "fleet_manager",
    "fleet_id": 560695363520650816,
    "full_name": "John Manager",
    "is_active": true
  }
}
```

**Save the `access_token` for the next step!**

---

## 3. Register Driver (by Fleet Manager)

```bash
curl -X POST http://localhost:8080/api/v1/users/drivers \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_MANAGER_ACCESS_TOKEN" \
  -d '{
    "username": "driver003",
    "full_name": "Tom Driver",
    "phone_number": "+1234567890"
  }'
```

**Response:**
```json
{
  "message": "Driver account created successfully",
  "driver": {
    "id": "9c87b76b-b708-46ac-8102-b73d42595a9d",
    "username": "driver003",
    "full_name": "Tom Driver",
    "phone_number": "+1234567890",
    "role": "driver",
    "fleet_id": 560695363520650820,
    "vehicle_id": null
  },
  "temporary_password": "Cs2!Cs#MJIs$",
  "instructions": "Please provide this temporary password to the driver. They should change it upon first login."
}
```

**Save the `temporary_password` for driver login!**

---

## 4. Login Driver

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "driver003",
    "password": "Cs2!Cs#MJIs$"
  }'
```

**Response:**
```json
{
  "access_token": "eyJhbGci...",
  "refresh_token": "aoh2xff6by53",
  "expires_in": 3600,
  "user": {
    "id": "9c87b76b-b708-46ac-8102-b73d42595a9d",
    "email": "driver003@driver.fleet.local",
    "username": "driver003",
    "role": "driver",
    "fleet_id": 560695363520650816,
    "is_active": true
  }
}
```

**Save the `refresh_token` for the next step!**

---

## 5. Refresh Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "aoh2xff6by53"
  }'
```

**Response:**
```json
{
  "access_token": "eyJhbGci...",
  "refresh_token": "gx6gtonr4f4g",
  "expires_in": 3600,
  "user": {
    "id": "9c87b76b-b708-46ac-8102-b73d42595a9d",
    "email": "driver003@driver.fleet.local",
    "username": "driver003",
    "role": "driver",
    "fleet_id": 560695363520650816,
    "is_active": true
  }
}
```

---

## Notes

- **Fleet Manager** uses `email` to login
- **Driver** uses `username` to login
- Drivers are created by fleet managers with a temporary password
- The refresh token endpoint returns a new access token and a new refresh token
- All tokens expire in 3600 seconds (1 hour)

## Available Endpoints Summary

### Public Endpoints (No Authentication Required)
1. `POST /api/v1/auth/register/fleet-manager` - Register a new fleet manager
2. `POST /api/v1/auth/register/driver` - Register a new driver (for testing)
3. `POST /api/v1/auth/login` - Login (fleet manager or driver)
4. `POST /api/v1/auth/refresh` - Refresh access token

### Protected Endpoints (Requires Fleet Manager Authentication)
5. `POST /api/v1/users/drivers` - Create a driver account (fleet manager only)

### Health Check Endpoints
- `GET /health` - Basic health check
- `GET /api/v1/status` - API status and version
