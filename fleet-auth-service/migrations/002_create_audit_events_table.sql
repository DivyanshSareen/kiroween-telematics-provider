-- Create audit_events table for security monitoring and compliance
-- This table stores all authentication and authorization events

CREATE TABLE IF NOT EXISTS audit_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID,
    action VARCHAR(50) NOT NULL,
    resource VARCHAR(100),
    outcome VARCHAR(20) NOT NULL CHECK (outcome IN ('success', 'failure')),
    details TEXT,
    ip_address INET,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for efficient querying and security monitoring
CREATE INDEX IF NOT EXISTS idx_audit_events_user_id ON audit_events(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_action ON audit_events(action);
CREATE INDEX IF NOT EXISTS idx_audit_events_outcome ON audit_events(outcome);
CREATE INDEX IF NOT EXISTS idx_audit_events_timestamp ON audit_events(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_audit_events_resource ON audit_events(resource);

-- Create composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_audit_events_user_timestamp ON audit_events(user_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_audit_events_action_timestamp ON audit_events(action, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_audit_events_outcome_timestamp ON audit_events(outcome, timestamp DESC);

-- Create index for security monitoring queries (failed attempts)
CREATE INDEX IF NOT EXISTS idx_audit_events_failed_attempts ON audit_events(action, outcome, timestamp DESC) 
    WHERE outcome = 'failure';

-- Create index for user activity monitoring
CREATE INDEX IF NOT EXISTS idx_audit_events_user_activity ON audit_events(user_id, action, timestamp DESC);

-- Note: Partial index for recent events removed due to PostgreSQL immutability requirements
-- Regular timestamp index above will handle recent queries efficiently

-- Add foreign key constraint to users table (optional, allows orphaned records for deleted users)
-- ALTER TABLE audit_events ADD CONSTRAINT fk_audit_events_user_id 
--     FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;

-- Create function for automatic cleanup of old audit records (optional)
CREATE OR REPLACE FUNCTION cleanup_old_audit_events(retention_days INTEGER DEFAULT 365)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM audit_events 
    WHERE timestamp < NOW() - (retention_days || ' days')::INTERVAL;
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON TABLE audit_events IS 'Security audit events for authentication and authorization monitoring';
COMMENT ON COLUMN audit_events.id IS 'Unique identifier for the audit event';
COMMENT ON COLUMN audit_events.user_id IS 'User ID associated with the event (nullable for system events)';
COMMENT ON COLUMN audit_events.action IS 'Type of action performed (login, register, etc.)';
COMMENT ON COLUMN audit_events.resource IS 'Resource being accessed or modified';
COMMENT ON COLUMN audit_events.outcome IS 'Result of the action: success or failure';
COMMENT ON COLUMN audit_events.details IS 'Additional details about the event';
COMMENT ON COLUMN audit_events.ip_address IS 'IP address of the client making the request';
COMMENT ON COLUMN audit_events.timestamp IS 'When the event occurred';

-- Create view for common security monitoring queries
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