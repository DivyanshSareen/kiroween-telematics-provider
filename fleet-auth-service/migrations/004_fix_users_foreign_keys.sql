-- Migration: Fix users table foreign keys
-- Convert fleet_id and vehicle_id from VARCHAR to BIGINT and add FK constraints

-- Step 0: Drop views that depend on users table
DROP VIEW IF EXISTS driver_vehicles CASCADE;
DROP VIEW IF EXISTS driver_activity CASCADE;
DROP VIEW IF EXISTS security_events CASCADE;

-- Step 1: Convert users.fleet_id from VARCHAR to BIGINT
ALTER TABLE users ALTER COLUMN fleet_id TYPE BIGINT USING fleet_id::BIGINT;

-- Step 2: Add foreign key constraint for fleet_id
ALTER TABLE users ADD CONSTRAINT fk_users_fleet_id 
    FOREIGN KEY (fleet_id) REFERENCES fleets(id) ON DELETE RESTRICT;

-- Step 3: Create index for fleet_id lookups
CREATE INDEX idx_users_fleet_id_fk ON users(fleet_id);

-- Step 4: Convert users.vehicle_id from VARCHAR to BIGINT (nullable)
ALTER TABLE users ALTER COLUMN vehicle_id TYPE BIGINT USING 
    CASE 
        WHEN vehicle_id IS NULL OR vehicle_id = '' THEN NULL 
        ELSE vehicle_id::BIGINT 
    END;

-- Step 5: Add foreign key constraint for vehicle_id
ALTER TABLE users ADD CONSTRAINT fk_users_vehicle_id 
    FOREIGN KEY (vehicle_id) REFERENCES vehicles(id) ON DELETE SET NULL;

-- Step 6: Create index for vehicle_id lookups (partial index for non-null values)
CREATE INDEX idx_users_vehicle_id_fk ON users(vehicle_id) WHERE vehicle_id IS NOT NULL;

-- Step 7: Add composite index for common fleet queries
CREATE INDEX idx_users_fleet_role_active ON users(fleet_id, role, is_active);

-- Add comments for documentation
COMMENT ON CONSTRAINT fk_users_fleet_id ON users IS 'Ensures users belong to valid fleets';
COMMENT ON CONSTRAINT fk_users_vehicle_id ON users IS 'Ensures drivers are assigned to valid vehicles';
COMMENT ON INDEX idx_users_fleet_id_fk IS 'Index for fleet membership lookups';
COMMENT ON INDEX idx_users_vehicle_id_fk IS 'Index for vehicle assignment lookups';
COMMENT ON INDEX idx_users_fleet_role_active IS 'Composite index for fleet manager queries (list drivers in fleet)';

-- Step 8: Recreate views with correct types
CREATE OR REPLACE VIEW driver_vehicles AS
SELECT 
    u.id as user_id,
    u.username,
    u.full_name,
    u.fleet_id,
    v.id as vehicle_id,
    v.name as vehicle_name,
    v.make,
    v.model,
    v.year,
    v.vin
FROM users u
LEFT JOIN vehicles v ON u.id = v.user_id
WHERE u.role = 'driver' AND u.is_active = true;

COMMENT ON VIEW driver_vehicles IS 'Active drivers and their assigned vehicles';

CREATE OR REPLACE VIEW driver_activity AS
SELECT 
    u.id as user_id,
    u.username,
    u.full_name,
    u.fleet_id,
    COUNT(DISTINCT gp.id) as total_pings,
    COUNT(DISTINCT t.id) as total_trips,
    MAX(gp.timestamp) as last_ping_time,
    MAX(t.end_time) as last_trip_time
FROM users u
LEFT JOIN gps_pings gp ON u.id = gp.user_id
LEFT JOIN trips t ON u.id = t.user_id
WHERE u.role = 'driver'
GROUP BY u.id, u.username, u.full_name, u.fleet_id;

COMMENT ON VIEW driver_activity IS 'Driver activity summary with ping and trip counts';

CREATE OR REPLACE VIEW security_events AS
SELECT 
    ae.id,
    ae.user_id,
    u.email,
    u.username,
    u.role,
    u.fleet_id,
    ae.action,
    ae.resource,
    ae.outcome,
    ae.details,
    ae.ip_address,
    ae.timestamp
FROM audit_events ae
LEFT JOIN users u ON ae.user_id = u.id
ORDER BY ae.timestamp DESC;

COMMENT ON VIEW security_events IS 'Enriched view of audit events with user information for security monitoring';
