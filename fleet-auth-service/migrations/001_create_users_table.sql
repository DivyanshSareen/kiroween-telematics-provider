-- Create users table for fleet authentication system
-- This table stores user information beyond what Supabase Auth provides

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE,
    username VARCHAR(100) UNIQUE,
    role VARCHAR(20) NOT NULL CHECK (role IN ('fleet_manager', 'driver')),
    fleet_id VARCHAR(100) NOT NULL,
    full_name VARCHAR(255),
    phone_number VARCHAR(20),
    vehicle_id VARCHAR(100),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for efficient user lookups
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_fleet_id ON users(fleet_id);
CREATE INDEX IF NOT EXISTS idx_users_fleet_role ON users(fleet_id, role);
CREATE INDEX IF NOT EXISTS idx_users_active ON users(is_active);

-- Create composite index for fleet manager operations
CREATE INDEX IF NOT EXISTS idx_users_fleet_active_role ON users(fleet_id, is_active, role);

-- Add constraints for fleet boundary enforcement
-- Ensure fleet managers and drivers are properly associated with fleets
ALTER TABLE users ADD CONSTRAINT chk_fleet_id_not_empty CHECK (fleet_id != '');

-- Add constraint to ensure either email or username is provided
ALTER TABLE users ADD CONSTRAINT chk_email_or_username CHECK (
    (role = 'fleet_manager' AND email IS NOT NULL) OR 
    (role = 'driver' AND username IS NOT NULL)
);

-- Create function to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger to automatically update updated_at
CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- Add comments for documentation
COMMENT ON TABLE users IS 'User information for fleet authentication system';
COMMENT ON COLUMN users.id IS 'UUID from Supabase Auth user';
COMMENT ON COLUMN users.email IS 'Email address for fleet managers';
COMMENT ON COLUMN users.username IS 'Username for drivers';
COMMENT ON COLUMN users.role IS 'User role: fleet_manager or driver';
COMMENT ON COLUMN users.fleet_id IS 'Fleet association for boundary enforcement';
COMMENT ON COLUMN users.full_name IS 'Full name of the user';
COMMENT ON COLUMN users.phone_number IS 'Contact phone number';
COMMENT ON COLUMN users.vehicle_id IS 'Associated vehicle ID for drivers';
COMMENT ON COLUMN users.is_active IS 'Account status flag';