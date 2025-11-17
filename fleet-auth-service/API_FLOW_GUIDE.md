# Fleet Authentication Service - Complete API Flow Guide

## 🎯 System Overview

The Fleet Authentication Service provides secure authentication and authorization for your fleet management platform with two user types:
- **Fleet Managers**: Manage fleets via dashboard
- **Drivers**: Submit GPS data via mobile devices

---

## 📡 API Endpoints & Call Order

### **1. FLEET MANAGER REGISTRATION FLOW**

#### Step 1: Register Fleet Manager
```http
POST /api/v1/auth/register/fleet-manager
Content-Type: application/json

{
  "email": "manager@fleet.com",
  "password": "SecurePass123!",
  "fleet_id": "fleet-001",
  "full_name": "John Manager"
}
```

**Response (201 Created):**
```json
{
  "message": "Fleet manager registered successfully",
  "user": {
    "id": "uuid-123",
    "email": "manager@fleet.com",
    "role": "fleet_manager",
    "fleet_id": "fleet-001",
    "full_name": "John Manager"
  }
}
```

**What Happens:**
1. ✅ Validates email format and password strength
2. ✅ Creates user in Supabase Auth
3. ✅ Stores user metadata in database
4. ✅ Logs registration event in audit table
5. ✅ Returns user information

---

#### Step 2: Login as Fleet Manager
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "manager@fleet.com",
  "password": "SecurePass123!"
}
```

**Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 900,
  "user": {
    "id": "uuid-123",
    "email": "manager@fleet.com",
    "role": "fleet_manager",
    "fleet_id": "fleet-001",
    "is_active": true
  }
}
```

**What Happens:**
1. ✅ Validates credentials with Supabase Auth
2. ✅ Generates JWT access token (15 min expiry)
3. ✅ Generates refresh token (7 days expiry)
4. ✅ Logs successful login in audit table
5. ✅ Returns tokens and user info

**Token Contents:**
```json
{
  "user_id": "uuid-123",
  "role": "fleet_manager",
  "fleet_id": "fleet-001",
  "exp": 1234567890,
  "iat": 1234567000
}
```

---

### **2. DRIVER MANAGEMENT FLOW**

#### Step 3: Create Driver Account (Fleet Manager Only)
```http
POST /api/v1/users/drivers
Authorization: Bearer <fleet_manager_access_token>
Content-Type: application/json

{
  "username": "driver001",
  "full_name": "Mike Driver",
  "phone_number": "+1234567890",
  "vehicle_id": "vehicle-123"
}
```

**Response (201 Created):**
```json
{
  "message": "Driver account created successfully",
  "driver": {
    "id": "uuid-456",
    "username": "driver001",
    "full_name": "Mike Driver",
    "phone_number": "+1234567890",
    "vehicle_id": "vehicle-123",
    "fleet_id": "fleet-001",
    "role": "driver"
  },
  "temporary_password": "TempPass789!",
  "instructions": "Please provide this temporary password to the driver..."
}
```

**What Happens:**
1. ✅ Middleware validates JWT token
2. ✅ Checks user is fleet_manager role
3. ✅ Generates secure temporary password
4. ✅ Creates driver in Supabase Auth
5. ✅ Associates driver with manager's fleet
6. ✅ Logs account creation in audit table
7. ✅ Returns driver info + temp password

---

#### Step 4: List Fleet Drivers (Fleet Manager Only)
```http
GET /api/v1/users/drivers
Authorization: Bearer <fleet_manager_access_token>
```

**Response (200 OK):**
```json
{
  "drivers": [
    {
      "id": "uuid-456",
      "username": "driver001",
      "full_name": "Mike Driver",
      "phone_number": "+1234567890",
      "vehicle_id": "vehicle-123",
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "count": 1,
  "fleet_id": "fleet-001"
}
```

**What Happens:**
1. ✅ Middleware validates JWT token
2. ✅ Extracts fleet_id from token
3. ✅ Queries only drivers in manager's fleet
4. ✅ Returns filtered driver list

---

### **3. DRIVER AUTHENTICATION FLOW**

#### Step 5: Driver Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "driver001",
  "password": "TempPass789!"
}
```

**Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 900,
  "user": {
    "id": "uuid-456",
    "username": "driver001",
    "role": "driver",
    "fleet_id": "fleet-001",
    "vehicle_id": "vehicle-123",
    "is_active": true
  }
}
```

**What Happens:**
1. ✅ Validates username/password with Supabase
2. ✅ Generates JWT with driver role
3. ✅ Logs successful login
4. ✅ Returns tokens for GPS submission

---

### **4. PROTECTED API ACCESS**

#### Step 6: Access Protected Endpoint (with JWT)
```http
GET /api/v1/dashboard/fleets
Authorization: Bearer <access_token>
```

**Middleware Flow:**
```
1. Request arrives with JWT token
   ↓
2. Auth Middleware intercepts
   ↓
3. Validates JWT signature
   ↓
4. Checks token expiration
   ↓
5. Extracts user claims (user_id, role, fleet_id)
   ↓
6. Checks role permissions
   ↓
7. Adds user context to request
   ↓
8. Passes to handler OR returns 401/403
```

**Success Response (200 OK):**
```json
{
  "fleets": [...],
  "user_context": {
    "user_id": "uuid-123",
    "role": "fleet_manager",
    "fleet_id": "fleet-001"
  }
}
```

**Error Responses:**
- `401 Unauthorized` - Invalid/expired token
- `403 Forbidden` - Insufficient permissions
- `404 Not Found` - Resource doesn't exist

---

### **5. TOKEN REFRESH FLOW**

#### Step 7: Refresh Access Token
```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 900,
  "user": {...}
}
```

**What Happens:**
1. ✅ Validates refresh token with Supabase
2. ✅ Generates new access token
3. ✅ Optionally rotates refresh token
4. ✅ Returns new tokens

---

### **6. DRIVER MANAGEMENT OPERATIONS**

#### Deactivate Driver
```http
POST /api/v1/users/drivers/deactivate
Authorization: Bearer <fleet_manager_access_token>
Content-Type: application/json

{
  "driver_id": "uuid-456"
}
```

**Response (200 OK):**
```json
{
  "message": "Driver account deactivated successfully",
  "driver_id": "uuid-456"
}
```

---

#### Reset Driver Password
```http
POST /api/v1/users/drivers/reset-password
Authorization: Bearer <fleet_manager_access_token>
Content-Type: application/json

{
  "driver_id": "uuid-456"
}
```

**Response (200 OK):**
```json
{
  "message": "Driver password reset successfully",
  "driver_id": "uuid-456",
  "temporary_password": "NewTemp456!",
  "instructions": "Please provide this temporary password to the driver..."
}
```

---

### **7. PASSWORD RESET FLOW**

#### Request Password Reset
```http
POST /api/v1/auth/reset-password
Content-Type: application/json

{
  "email": "manager@fleet.com"
}
```

**Response (200 OK):**
```json
{
  "message": "If the email exists in our system, a password reset link has been sent"
}
```

**What Happens:**
1. ✅ Validates email format
2. ✅ Sends reset link via Supabase (if email exists)
3. ✅ Always returns success (prevents email enumeration)
4. ✅ Logs reset request in audit table

---

## 🔐 Security Features

### **JWT Token Structure**
```
Header:
{
  "alg": "HS256",
  "typ": "JWT"
}

Payload:
{
  "user_id": "uuid-123",
  "role": "fleet_manager",
  "fleet_id": "fleet-001",
  "exp": 1234567890,
  "iat": 1234567000,
  "iss": "fleet-auth-service",
  "aud": "fleet-management-platform"
}

Signature:
HMACSHA256(
  base64UrlEncode(header) + "." +
  base64UrlEncode(payload),
  JWT_SECRET
)
```

### **Fleet Boundary Enforcement**
- Fleet managers can ONLY see/manage drivers in their fleet
- Drivers can ONLY submit GPS data for their fleet
- Database queries automatically filter by fleet_id
- Middleware validates fleet_id in JWT matches resource

### **Audit Logging**
Every action is logged:
- ✅ Login attempts (success/failure)
- ✅ Registration events
- ✅ Driver account creation
- ✅ Password resets
- ✅ Account deactivations
- ✅ Authorization failures

---

## 📊 Complete Request Flow Diagram

```
┌─────────────┐
│   Client    │
│ (Dashboard/ │
│ GPS Device) │
└──────┬──────┘
       │
       │ 1. POST /auth/login
       │    {email, password}
       ▼
┌─────────────────┐
│  Auth Handler   │
│  (HTTP Layer)   │
└──────┬──────────┘
       │
       │ 2. Validate & Parse Request
       ▼
┌─────────────────┐
│  Auth Service   │
│ (Business Logic)│
└──────┬──────────┘
       │
       │ 3. Authenticate User
       ▼
┌─────────────────┐
│ Supabase Client │
│  (Auth Provider)│
└──────┬──────────┘
       │
       │ 4. Verify Credentials
       ▼
┌─────────────────┐
│   Database      │
│ (User Metadata) │
└──────┬──────────┘
       │
       │ 5. Get User Details
       ▼
┌─────────────────┐
│  Auth Service   │
│ (Generate JWT)  │
└──────┬──────────┘
       │
       │ 6. Create Tokens
       ▼
┌─────────────────┐
│  Audit Service  │
│  (Log Event)    │
└──────┬──────────┘
       │
       │ 7. Log Success
       ▼
┌─────────────────┐
│  Auth Handler   │
│ (Return Response│
└──────┬──────────┘
       │
       │ 8. Return JWT + User Info
       ▼
┌─────────────┐
│   Client    │
│ (Store Token│
└─────────────┘
```

---

## 🚀 Typical User Journeys

### **Journey 1: Fleet Manager Onboarding**
1. Register as fleet manager → Get account
2. Login → Receive JWT tokens
3. Create driver accounts → Get temp passwords
4. Distribute credentials to drivers
5. Monitor driver activity via dashboard

### **Journey 2: Driver Daily Use**
1. Login with username/password → Get JWT
2. GPS device stores token
3. Submit GPS pings with token in header
4. Token auto-refreshes every 15 minutes
5. Continue submitting data throughout shift

### **Journey 3: Driver Password Reset**
1. Driver forgets password
2. Fleet manager resets password → Gets new temp password
3. Manager gives temp password to driver
4. Driver logs in with temp password
5. Driver changes password (optional feature)

---

## 🔧 Error Handling

### **Common Error Responses**

**401 Unauthorized:**
```json
{
  "error": "Unauthorized",
  "code": "INVALID_CREDENTIALS",
  "message": "Invalid credentials",
  "details": ""
}
```

**403 Forbidden:**
```json
{
  "error": "Forbidden",
  "code": "INSUFFICIENT_PERMISSIONS",
  "message": "Only fleet managers can create driver accounts",
  "details": ""
}
```

**409 Conflict:**
```json
{
  "error": "Conflict",
  "code": "USER_EXISTS",
  "message": "User already exists",
  "details": ""
}
```

**500 Internal Server Error:**
```json
{
  "error": "Internal Server Error",
  "code": "REGISTRATION_FAILED",
  "message": "Registration failed",
  "details": "database connection error"
}
```

---

## 📝 Implementation Status

### ✅ Completed Tasks (9/9)
1. ✅ Authentication service foundation
2. ✅ Core authentication service
3. ✅ Authorization middleware
4. ✅ User management service
5. ✅ Audit logging service
6. ✅ API integration
7. ✅ HTTP handlers
8. ✅ Database schema
9. ✅ Environment & deployment setup

### 🎯 Ready for Production
- All core features implemented
- Security best practices applied
- Audit logging in place
- Database migrations ready
- Configuration management complete

---

## 🧪 Testing the System

### Quick Test Sequence:
```bash
# 1. Start the service
cd fleet-auth-service
go run cmd/server/main.go

# 2. Register fleet manager
curl -X POST http://localhost:8080/api/v1/auth/register/fleet-manager \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@fleet.com",
    "password": "SecurePass123!",
    "fleet_id": "test-fleet",
    "full_name": "Test Manager"
  }'

# 3. Login (make sure email confirmation is disabled in Supabase)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@fleet.com",
    "password": "SecurePass123!"
  }'

# 4. Use the access_token from response for protected endpoints
curl -X GET http://localhost:8080/api/v1/users/drivers \
  -H "Authorization: Bearer <your_access_token>"
```

**Note:** To disable email confirmation in Supabase:
1. Go to your Supabase Dashboard
2. Navigate to Authentication → Settings
3. Disable "Enable email confirmations"
```

---

This is your complete Fleet Authentication System! 🎉