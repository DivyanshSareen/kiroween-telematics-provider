-- Fleet Authentication System Database Setup
-- Run this script to set up the complete database schema

-- Enable UUID extension if not already enabled
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Run migration 001: Create users table
\i 001_create_users_table.sql

-- Run migration 002: Create audit events table  
\i 002_create_audit_events_table.sql

-- Create migration tracking table
CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(20) PRIMARY KEY,
    applied_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Record applied migrations
INSERT INTO schema_migrations (version) VALUES ('001') ON CONFLICT DO NOTHING;
INSERT INTO schema_migrations (version) VALUES ('002') ON CONFLICT DO NOTHING;

-- Display summary
SELECT 'Migration Summary:' as status;
SELECT 'Users table created with indexes and constraints' as migration_001;
SELECT 'Audit events table created with indexes and monitoring views' as migration_002;
SELECT 'Schema migrations tracking table created' as tracking;

-- Display table information
SELECT 
    schemaname,
    tablename,
    tableowner
FROM pg_tables 
WHERE tablename IN ('users', 'audit_events', 'schema_migrations')
ORDER BY tablename;