-- Fleet Management Platform - Database Initialization Script
-- PostgreSQL 15+ with PostGIS extension
-- This script creates all tables, constraints, and indexes needed to run the platform

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis";

-- ============================================================================
-- TABLES
-- ============================================================================

-- Fleets table (must be created first due to foreign key dependencies)
CREATE TABLE IF NOT EXISTS fleets (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    owner_id UUID,
    created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NOW()
);

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR UNIQUE,
    username VARCHAR UNIQUE,
    role VARCHAR NOT NULL CHECK (role IN ('fleet_manager', 'driver')),
    fleet_id BIGINT NOT NULL REFERENCES fleets(id),
    full_name VARCHAR,
    phone_number VARCHAR,
    vehicle_id BIGINT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_fleet_id_not_empty CHECK (fleet_id::TEXT <> ''),
    CONSTRAINT chk_email_or_username CHECK (
        (role = 'fleet_manager' AND email IS NOT NULL) OR
        (role = 'driver' AND username IS NOT NULL)
    )
);

-- Add foreign key from fleets to users (circular dependency handled after creation)
ALTER TABLE fleets ADD CONSTRAINT fk_fleets_owner_id 
    FOREIGN KEY (owner_id) REFERENCES users(id);

-- Vehicles table
CREATE TABLE IF NOT EXISTS vehicles (
    id BIGSERIAL PRIMARY KEY,
    fleet_id BIGINT NOT NULL REFERENCES fleets(id),
    name VARCHAR NOT NULL,
    make VARCHAR NOT NULL,
    model VARCHAR NOT NULL,
    year INTEGER NOT NULL,
    vin VARCHAR NOT NULL UNIQUE,
    user_id UUID REFERENCES users(id),
    created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NOW()
);

-- Add foreign key from users to vehicles (circular dependency handled after creation)
ALTER TABLE users ADD CONSTRAINT fk_users_vehicle_id 
    FOREIGN KEY (vehicle_id) REFERENCES vehicles(id);

-- Trips table
CREATE TABLE IF NOT EXISTS trips (
    id BIGSERIAL PRIMARY KEY,
    vehicle_id BIGINT NOT NULL REFERENCES vehicles(id),
    fleet_id BIGINT NOT NULL REFERENCES fleets(id),
    user_id UUID NOT NULL REFERENCES users(id),
    start_time TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    end_time TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    duration_seconds INTEGER NOT NULL CHECK (duration_seconds > 0),
    route GEOMETRY(LINESTRING, 4326),
    start_location GEOMETRY(POINT, 4326),
    end_location GEOMETRY(POINT, 4326),
    distance_meters NUMERIC,
    max_speed_kmh NUMERIC,
    avg_speed_kmh NUMERIC,
    idle_time_seconds INTEGER DEFAULT 0,
    ping_count INTEGER NOT NULL CHECK (ping_count > 0),
    created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NOW(),
    CONSTRAINT valid_times CHECK (end_time > start_time)
);

-- GPS Pings table (high-volume table)
CREATE TABLE IF NOT EXISTS gps_pings (
    id BIGSERIAL PRIMARY KEY,
    vehicle_id BIGINT NOT NULL REFERENCES vehicles(id),
    user_id UUID NOT NULL REFERENCES users(id),
    latitude NUMERIC NOT NULL,
    longitude NUMERIC NOT NULL,
    timestamp TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    trip_id BIGINT REFERENCES trips(id),
    created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NOW()
);

-- Audit Events table
CREATE TABLE IF NOT EXISTS audit_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    action VARCHAR NOT NULL,
    resource VARCHAR,
    outcome VARCHAR NOT NULL CHECK (outcome IN ('success', 'failure')),
    details TEXT,
    ip_address INET,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Schema Migrations table (for tracking database versions)
CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR PRIMARY KEY,
    applied_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- ============================================================================
-- INDEXES FOR PERFORMANCE
-- ============================================================================

-- GPS Pings indexes (critical for performance on high-volume table)
CREATE INDEX IF NOT EXISTS idx_gps_pings_vehicle_timestamp 
    ON gps_pings(vehicle_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_gps_pings_trip_id 
    ON gps_pings(trip_id);
CREATE INDEX IF NOT EXISTS idx_gps_pings_user_id 
    ON gps_pings(user_id);

-- Trips indexes
CREATE INDEX IF NOT EXISTS idx_trips_vehicle_id 
    ON trips(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_trips_fleet_id 
    ON trips(fleet_id);
CREATE INDEX IF NOT EXISTS idx_trips_user_id 
    ON trips(user_id);
CREATE INDEX IF NOT EXISTS idx_trips_start_time 
    ON trips(start_time DESC);

-- Users indexes
CREATE INDEX IF NOT EXISTS idx_users_fleet_id 
    ON users(fleet_id);
CREATE INDEX IF NOT EXISTS idx_users_role 
    ON users(role);

-- Vehicles indexes
CREATE INDEX IF NOT EXISTS idx_vehicles_fleet_id 
    ON vehicles(fleet_id);
CREATE INDEX IF NOT EXISTS idx_vehicles_user_id 
    ON vehicles(user_id);

-- Audit Events indexes
CREATE INDEX IF NOT EXISTS idx_audit_events_user_id 
    ON audit_events(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_timestamp 
    ON audit_events(timestamp DESC);

-- ============================================================================
-- VIEWS (Optional - for convenience)
-- ============================================================================

-- Driver Vehicles View - Shows driver-vehicle assignments
CREATE OR REPLACE VIEW driver_vehicles AS
SELECT 
    u.id AS user_id,
    u.username,
    u.full_name,
    u.fleet_id,
    v.id AS vehicle_id,
    v.name AS vehicle_name,
    v.make,
    v.model,
    v.year,
    v.vin
FROM users u
LEFT JOIN vehicles v ON u.vehicle_id = v.id
WHERE u.role = 'driver';

-- Driver Activity View - Shows driver activity summary
CREATE OR REPLACE VIEW driver_activity AS
SELECT 
    u.id AS user_id,
    u.username,
    u.full_name,
    u.fleet_id,
    COUNT(DISTINCT gp.id) AS total_pings,
    COUNT(DISTINCT t.id) AS total_trips,
    MAX(gp.timestamp) AS last_ping_time,
    MAX(t.end_time) AS last_trip_time
FROM users u
LEFT JOIN gps_pings gp ON u.id = gp.user_id
LEFT JOIN trips t ON u.id = t.user_id
WHERE u.role = 'driver'
GROUP BY u.id, u.username, u.full_name, u.fleet_id;

-- Security Events View - Combines audit events with user details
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
LEFT JOIN users u ON ae.user_id = u.id;

-- ============================================================================
-- FUNCTIONS (Optional - for common operations)
-- ============================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to auto-update updated_at on users table
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Trigger to auto-update updated_at on trips table
DROP TRIGGER IF EXISTS update_trips_updated_at ON trips;
CREATE TRIGGER update_trips_updated_at
    BEFORE UPDATE ON trips
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- COMMENTS (Documentation)
-- ============================================================================

COMMENT ON TABLE fleets IS 'Fleet organizations that own vehicles and employ drivers';
COMMENT ON TABLE users IS 'User accounts with role-based access (fleet_manager or driver)';
COMMENT ON TABLE vehicles IS 'Fleet vehicles with make, model, and assignment information';
COMMENT ON TABLE gps_pings IS 'Raw GPS location data from vehicles (high-volume table)';
COMMENT ON TABLE trips IS 'Processed trip records with analytics and geospatial data';
COMMENT ON TABLE audit_events IS 'Security and compliance audit trail';
COMMENT ON TABLE schema_migrations IS 'Database migration version tracking';

-- ============================================================================
-- INITIAL MIGRATION RECORD
-- ============================================================================

INSERT INTO schema_migrations (version) 
VALUES ('001_initial_schema')
ON CONFLICT (version) DO NOTHING;

-- ============================================================================
-- COMPLETION
-- ============================================================================

-- Verify tables were created
DO $$
DECLARE
    table_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO table_count
    FROM information_schema.tables
    WHERE table_schema = 'public'
    AND table_type = 'BASE TABLE'
    AND table_name IN ('fleets', 'users', 'vehicles', 'gps_pings', 'trips', 'audit_events', 'schema_migrations');
    
    RAISE NOTICE 'Database initialization complete. Created % tables.', table_count;
END $$;
