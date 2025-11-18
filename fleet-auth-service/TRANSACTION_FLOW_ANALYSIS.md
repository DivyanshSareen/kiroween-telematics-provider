# Transaction Flow Analysis - Fleet Auth Service

## Overview
This document outlines the transactional flow and rollback mechanisms for all registration endpoints in the Fleet Auth Service.

---

## 1. RegisterFleetManager (auth_service.go)

### Flow:
1. **Validate password complexity**
2. **Create user in Supabase Auth** ← First external operation
3. **Create fleet in database** ← Second external operation
4. **Update user metadata with fleet_id** ← Third external operation
5. **Insert user into users table** ← Fourth external operation
6. **Update fleet with owner_id** ← Fifth external operation (non-critical)

### Rollback Strategy:
✅ **IMPLEMENTED**

- **Step 3 fails** → Delete auth user (rollbackAuthUser)
- **Step 4 fails** → Delete fleet + Delete auth user
- **Step 5 fails** → Delete fleet + Delete auth user
- **Step 6 fails** → Log warning only (non-critical, user and fleet already exist)

### Code:
```go
// Rollback helpers
func (s *authService) rollbackAuthUser(userID uuid.UUID)
func (s *authService) rollbackFleet(fleetID int64)
```

---

## 2. RegisterDriver (auth_service.go)

### Flow:
1. **Validate password complexity**
2. **Create user in Supabase Auth** ← First external operation
3. **Insert user into users table** ← Second external operation

### Rollback Strategy:
✅ **IMPLEMENTED**

- **Step 3 fails** → Delete auth user (rollbackAuthUser)

### Code:
```go
_, _, err = s.supabaseClient.Client().From("users").Insert(userInsert, false, "", "", "").Execute()
if err != nil {
    // ROLLBACK: Delete the auth user since database insert failed
    s.rollbackAuthUser(authResp.User.ID)
    // ... error handling
}
```

---

## 3. CreateDriverAccount (user_management_service.go)

### Flow:
1. **Verify fleet manager exists and get fleet ID**
2. **Validate fleet manager role**
3. **Generate temporary password**
4. **Create user in Supabase Auth** ← First external operation
5. **Insert user into users table** ← Second external operation

### Rollback Strategy:
✅ **IMPLEMENTED**

- **Step 5 fails** → Delete auth user (rollbackAuthUser)

### Code:
```go
// Rollback helper added
func (s *userManagementService) rollbackAuthUser(userID uuid.UUID)

// Usage in CreateDriverAccount
_, _, err = s.supabaseClient.Client().From("users").Insert(userInsert, false, "", "", "").Execute()
if err != nil {
    // ROLLBACK: Delete the auth user since database insert failed
    s.rollbackAuthUser(authResp.User.ID)
    // ... error handling
}
```

---

## 4. DeactivateDriver (user_management_service.go)

### Flow:
1. **Verify fleet manager exists**
2. **Validate fleet manager role**
3. **Get driver and verify fleet ownership**
4. **Update user metadata in Supabase Auth** ← Only external operation

### Rollback Strategy:
✅ **NOT NEEDED**

- Single operation, no multi-step transaction
- If it fails, nothing has been changed

---

## 5. ResetDriverPassword (user_management_service.go)

### Flow:
1. **Verify fleet manager exists**
2. **Validate fleet manager role**
3. **Get driver and verify fleet ownership**
4. **Generate new temporary password**
5. **Update password in Supabase Auth** ← Only external operation

### Rollback Strategy:
✅ **NOT NEEDED**

- Single operation, no multi-step transaction
- If it fails, nothing has been changed

---

## Summary

### Endpoints with Rollback ✅
1. **RegisterFleetManager** - Multi-step rollback (auth user + fleet)
2. **RegisterDriver** - Single rollback (auth user)
3. **CreateDriverAccount** - Single rollback (auth user)

### Endpoints without Rollback (Not Needed) ✅
1. **DeactivateDriver** - Single operation
2. **ResetDriverPassword** - Single operation
3. **Login** - Read-only operation
4. **RefreshToken** - Single operation
5. **ResetPassword** - Single operation

---

## Rollback Implementation Details

### AdminDeleteUser Method
Uses Supabase's admin API to delete users:
```go
s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).AdminDeleteUser(types.AdminDeleteUserRequest{
    UserID: userID,
})
```

### Best Effort Cleanup
All rollback operations are "best effort" - if they fail, we log a warning but don't propagate the error. This prevents cascading failures during error recovery.

### Why This Approach?
- **Supabase doesn't support distributed transactions** across Auth and Database
- **Manual compensation** is the only option
- **Auth user creation is checked first** to fail fast on duplicate users
- **Database operations come after** so we can clean up auth users if DB fails

---

## Known Limitations

1. **No true ACID transactions** - Supabase Auth and PostgREST are separate systems
2. **Race conditions possible** - Between auth creation and DB insert, another process could see inconsistent state
3. **Rollback can fail** - If network fails during rollback, orphaned auth users may exist
4. **No retry logic** - Failed operations don't automatically retry

## Recommendations for Production

1. **Add idempotency keys** to prevent duplicate operations
2. **Implement background cleanup job** to find and remove orphaned auth users
3. **Add distributed tracing** to track transaction flows
4. **Consider event sourcing** for better audit trail and recovery
5. **Add circuit breakers** for external service calls
