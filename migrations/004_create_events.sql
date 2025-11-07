-- Migration: 004_create_events.sql
-- Description: Create events table for individual trackable events
-- Created: 2025-11-07

BEGIN;

-- Table: events
-- Purpose: Individual events that contribute to activity completion
CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_name VARCHAR(255) NOT NULL,
    event_type VARCHAR(50) NOT NULL, -- 'scan', 'move', 'check', 'fill', etc.

    -- Event lifecycle
    status VARCHAR(50) DEFAULT 'to_do', -- to_do, in_progress, done
    started_at TIMESTAMP,
    completed_at TIMESTAMP,

    -- Event details
    performer VARCHAR(255), -- who performed this event
    location VARCHAR(255), -- where event happened
    quantity INT, -- for countable events
    metadata JSONB DEFAULT '{}', -- flexible event data

    -- Source tracking
    source_type VARCHAR(50), -- 'manual', 'scanner', 'system'
    source_id VARCHAR(255), -- external reference

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- Constraints
    CONSTRAINT chk_event_status CHECK (status IN ('to_do', 'in_progress', 'done')),
    CONSTRAINT chk_source_type CHECK (source_type IS NULL OR source_type IN ('manual', 'scanner', 'system')),
    CONSTRAINT chk_event_timestamps CHECK (completed_at IS NULL OR started_at IS NULL OR completed_at >= started_at)
);

-- Add comments for documentation
COMMENT ON TABLE events IS 'Individual events that contribute to activity completion';
COMMENT ON COLUMN events.event_type IS 'Type of event: scan, move, check, fill, etc.';
COMMENT ON COLUMN events.performer IS 'User or system that performed the event';
COMMENT ON COLUMN events.quantity IS 'Numeric quantity for countable events';
COMMENT ON COLUMN events.metadata IS 'Flexible JSONB field for event-specific data';
COMMENT ON COLUMN events.source_type IS 'How event was triggered: manual, scanner, or system';

COMMIT;
