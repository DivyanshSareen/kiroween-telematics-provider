# Database Migrations

This directory contains SQL migration files for the Fleet Authentication System database schema.

## Files

- `001_create_users_table.sql` - Creates the users table with proper indexing and constraints
- `002_create_audit_events_table.sql` - Creates the audit_events table for security monitoring
- `run_migrations.sql` - Master script to run all migrations
- `README.md` - This documentation file

## Database Schema

### Users Table

The `users` table stores user information beyond what Supabase Auth provides:

- **Primary Key**: `id` (UUID from Supabase Auth)
- **Unique Constraints**: `email`, `username`
- **Role Constraint**: Must be 'fleet_manager' or 'driver'
- **Fleet Association**: All users must be associated with a fleet
- **Indexes**: Optimized for user lookups, role filtering, and fleet operations

### Audit Events Table

The `audit_events` table stores security events for monitoring and compliance:

- **Primary Key**: `id` (auto-generated UUID)
- **Foreign Key**: `user_id` references users table (nullable)
- **Outcome Constraint**: Must be 'success' or 'failure'
- **Indexes**: Optimized for security monitoring queries and time-based filtering

## Running Migrations

### Option 1: Using psql (Recommended)

```bash
# Connect to your database and run all migrations
psql $DATABASE_URL -f migrations/run_migrations.sql
```

### Option 2: Individual Migrations

```bash
# Run migrations individually
psql $DATABASE_URL -f migrations/001_create_users_table.sql
psql $DATABASE_URL -f migrations/002_create_audit_events_table.sql
```

### Option 3: Using Supabase CLI

If using Supabase locally:

```bash
# Copy migration files to Supabase migrations directory
cp migrations/*.sql supabase/migrations/
supabase db reset
```

## Verification

After running migrations, verify the setup:

```sql
-- Check tables exist
\dt

-- Check indexes
\di

-- Verify constraints
SELECT conname, contype FROM pg_constraint WHERE conrelid = 'users'::regclass;

-- Check migration tracking
SELECT * FROM schema_migrations ORDER BY applied_at;
```

## Security Features

### Fleet Boundary Enforcement

- Users table includes fleet_id for all users
- Indexes support efficient fleet-based queries
- Constraints prevent empty fleet associations

### Audit Trail

- Comprehensive logging of authentication events
- Optimized indexes for security monitoring
- Automatic cleanup function for old records
- Security events view for enriched monitoring

### Performance Optimization

- Strategic indexing for common query patterns
- Partial indexes for recent events
- Composite indexes for multi-column queries
- Automatic timestamp updates

## Maintenance

### Audit Log Cleanup

The system includes a cleanup function for old audit records:

```sql
-- Clean up audit events older than 365 days (default)
SELECT cleanup_old_audit_events();

-- Clean up audit events older than 90 days
SELECT cleanup_old_audit_events(90);
```

### Monitoring Queries

Use the `security_events` view for monitoring:

```sql
-- Recent failed login attempts
SELECT * FROM security_events 
WHERE action = 'login_failed' 
AND timestamp >= NOW() - INTERVAL '24 hours'
ORDER BY timestamp DESC;

-- User activity summary
SELECT user_id, email, COUNT(*) as event_count
FROM security_events 
WHERE timestamp >= NOW() - INTERVAL '7 days'
GROUP BY user_id, email
ORDER BY event_count DESC;
```