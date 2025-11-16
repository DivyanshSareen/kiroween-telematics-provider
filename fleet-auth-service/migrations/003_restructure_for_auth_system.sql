-- Migration: Restructure database to use authentication system
-- This migration removes the old drivers table and connects everything to the users table

-- Step 1: Drop foreign key constraints that reference drivers table
ALTER TABLE vehicles DROP CONSTRAINT IF EXISTS vehicles_driver_id_fkey;
ALTER TABLE gps_pings DROP CONSTRAINT IF EXISTS gps_pings_driver_id_fkey;
ALTER TABLE trips DROP CONSTRAINT IF EXISTS trips_driver_id_fkey;

-- Step 2: Clear dummy data (since we're restructuring)
TRUNCATE TABLE gps_pings CASCADE;
TRUNCATE TABLE trips CASCADE;
TRUNCATE TABLE vehicles CASCADE;
TRUNCATE TABLE drivers CASCADE;

-- Step 3: Drop the old drivers table (replaced by users table)
DROP TABLE IF EXISTS drivers CASCADE;

-- Step 4: Modify vehicles table to use user_id instead of driver_id
ALTER TABLE vehicles DROP COLUMN IF EXISTS driver_id;
ALTER TABLE vehicles ADD COLUMN user_id UUID;
ALTER TABLE vehicles ADD CONSTRAINT fk_vehicles_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;
CREATE INDEX idx_vehicles_user_id ON vehicles(user_id);

-- Step 5: Modify gps_pings table to use user_id instead of driver_id
ALTER TABLE gps_pings DROP COLUMN IF EXISTS driver_id;
ALTER TABLE gps_pings ADD COLUMN user_id UUID NOT NULL;
ALTER TABLE gps_pings ADD CONSTRAINT fk_gps_pings_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
CREATE INDEX idx_gps_pings_user_id ON gps_pings(user_id);
CREATE INDEX idx_gps_pings_user_timestamp ON gps_pings(user_id, timestamp DESC);

-- Step 6: Modify trips table to use user_id instead of driver_id
ALTER TABLE trips DROP COLUMN IF EXISTS driver_id;
ALTER TABLE trips ADD COLUMN user_id UUID NOT NULL;
ALTER TABLE trips ADD CONSTRAINT fk_trips_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
CREATE INDEX idx_trips_user_id ON trips(user_id);
CREATE INDEX idx_trips_user_time ON trips(user_id, start_time DESC);

-- Step 7: Add audit_events foreign key to users (optional but recommended)
ALTER TABLE audit_events DROP CONSTRAINT IF EXISTS fk_audit_events_user_id;
ALTER TABLE audit_events ADD CONSTRAINT fk_audit_events_user_id 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;

-- Step 8: Update fleets table to use proper ID type if needed
-- Check if fleets.id should be VARCHAR to match users.fleet_id
-- (Keeping as-is for now, but you may want to standardize this)

-- Add comments for documentation
COMMENT ON COLUMN vehicles.user_id IS 'Driver assigned to this vehicle (references users table)';
COMMENT ON COLUMN gps_pings.user_id IS 'Driver who submitted this GPS ping (references users table)';
COMMENT ON COLUMN trips.user_id IS 'Driver who made this trip (references users table)';

-- Create view for driver vehicles (convenience)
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

-- Create view for driver activity (convenience)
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
