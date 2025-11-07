-- Migration: 005_create_activity_event_mapping.sql
-- Description: Create junction table for many-to-many relationship between activities and events
-- Created: 2025-11-07

BEGIN;

-- Table: activity_event_mapping
-- Purpose: Many-to-many relationship between activities and events
CREATE TABLE activity_event_mapping (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    activity_id UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,

    -- Mapping details
    is_required BOOLEAN DEFAULT true, -- required for activity completion
    weight DECIMAL(5,2) DEFAULT 1.00, -- event weight in activity progress (0.00-100.00)
    sequence_order INT, -- optional ordering for sequential events

    -- Status sync
    contributes_to_start BOOLEAN DEFAULT false, -- event starts activity
    contributes_to_complete BOOLEAN DEFAULT true, -- event completes activity

    created_at TIMESTAMP DEFAULT NOW(),

    -- Unique constraint: one event can only be mapped once to same activity
    UNIQUE(activity_id, event_id),

    -- Constraints
    CONSTRAINT chk_weight_range CHECK (weight >= 0 AND weight <= 100)
);

-- Add comments for documentation
COMMENT ON TABLE activity_event_mapping IS 'Junction table for many-to-many relationship between activities and events';
COMMENT ON COLUMN activity_event_mapping.is_required IS 'Whether this event is required for activity completion';
COMMENT ON COLUMN activity_event_mapping.weight IS 'Event weight in progress calculation (sum of weights determines progress)';
COMMENT ON COLUMN activity_event_mapping.sequence_order IS 'Optional ordering for sequential event execution';
COMMENT ON COLUMN activity_event_mapping.contributes_to_start IS 'If true, event status change can start the activity';
COMMENT ON COLUMN activity_event_mapping.contributes_to_complete IS 'If true, event completion contributes to activity progress';

-- Table: live_activity_triggers
-- Purpose: Configuration for creating activities and their events from external triggers
CREATE TABLE live_activity_triggers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    trigger_name VARCHAR(255) NOT NULL,
    trigger_type VARCHAR(50) NOT NULL,
    matching_rules JSONB NOT NULL,

    -- Templates
    activity_template JSONB NOT NULL,
    events_template JSONB NOT NULL, -- template for creating events

    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Add comments for documentation
COMMENT ON TABLE live_activity_triggers IS 'Configuration for creating activities from external triggers';
COMMENT ON COLUMN live_activity_triggers.matching_rules IS 'JSONB rules to match incoming triggers';
COMMENT ON COLUMN live_activity_triggers.activity_template IS 'Template for creating the activity';
COMMENT ON COLUMN live_activity_triggers.events_template IS 'Array of event templates with weights and properties';

COMMIT;
