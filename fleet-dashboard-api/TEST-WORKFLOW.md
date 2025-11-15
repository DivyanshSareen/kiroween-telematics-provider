# Test Workflow Visualization

## Quick Reference

```
Testing Workflow
================

1. START SERVER → go run cmd/server/main.go

2. CHECK DATA (Optional) → ./check-data.sh
   - Verifies server is running
   - Shows fleet statistics
   - Extracts sample IDs

3. QUICK TEST (During development) → ./quick-test.sh
   - Tests all 8 endpoints
   - Simple pass/fail output
   - Takes ~3 seconds

4. FULL TEST (Before commit) → ./test-api.sh
   - 23+ comprehensive tests
   - Field validation
   - Takes ~30 seconds

5. MANUAL TESTING (If needed) → curl commands
```

## When to Use Each Script

| Scenario | check-data.sh | quick-test.sh | test-api.sh |
|----------|---------------|---------------|-------------|
| First time setup | ✅ | ❌ | ❌ |
| During development | ❌ | ✅ | ❌ |
| Before commit | ❌ | ❌ | ✅ |
| CI/CD pipeline | ❌ | ❌ | ✅ |
| Debugging | ✅ | ❌ | ✅ |
| Finding IDs | ✅ | ❌ | ❌ |

## Common Workflows

### Development Loop
```bash
# Make code changes
# Save files
./quick-test.sh
# If pass: continue, if fail: debug
```

### Pre-Commit
```bash
./test-api.sh
# If all pass: commit and push
# If any fail: fix and retry
```

### First Time Setup
```bash
go run cmd/server/main.go &
./check-data.sh
export TEST_VEHICLE_ID=5
export TEST_TRIP_ID=123
./test-api.sh
```

### Debugging
```bash
./check-data.sh  # Get real IDs
export TEST_VEHICLE_ID=5
./test-api.sh    # See which tests fail
curl "http://localhost:8080/api/vehicles/5" | jq  # Manual test
```
