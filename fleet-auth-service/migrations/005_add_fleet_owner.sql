-- Migration: Add owner_id to fleets table
-- This links each fleet to the fleet manager who created it

-- Add owner_id column
ALTER TABLE fleets ADD COLUMN owner_id UUID;

-- Add foreign key constraint
ALTER TABLE fleets ADD CONSTRAINT fk_fleets_owner_id 
    FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE SET NULL;

-- Create index for owner lookups
CREATE INDEX idx_fleets_owner_id ON fleets(owner_id);

-- Add comment
COMMENT ON COLUMN fleets.owner_id IS 'Fleet manager who owns/created this fleet';
