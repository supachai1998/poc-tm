-- Migration: 006_create_histories.sql
-- Description: Create history tables for audit trails of events and activities
-- Created: 2025-11-07

BEGIN;

-- Table: event_history
-- Purpose: Audit trail for event status changes
CREATE TABLE event_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_id UUID REFERENCES events(id) ON DELETE CASCADE,
    changed_at TIMESTAMP DEFAULT NOW(),
    changed_by VARCHAR(255),
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    notes TEXT,
    metadata JSONB DEFAULT '{}',

    -- Constraints
    CONSTRAINT chk_event_history_status CHECK (
        from_status IN ('to_do', 'in_progress', 'done') OR from_status IS NULL
    ),
    CONSTRAINT chk_event_history_to_status CHECK (
        to_status IN ('to_do', 'in_progress', 'done')
    )
);

-- Add comments for documentation
COMMENT ON TABLE event_history IS 'Audit trail for event status changes';
COMMENT ON COLUMN event_history.changed_by IS 'User or system that made the change';
COMMENT ON COLUMN event_history.from_status IS 'Previous status (NULL for initial creation)';
COMMENT ON COLUMN event_history.to_status IS 'New status after change';
COMMENT ON COLUMN event_history.metadata IS 'Additional context about the change';

-- Table: activity_history
-- Purpose: Enhanced audit trail for activity changes, including event-driven triggers
CREATE TABLE activity_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    activity_id UUID REFERENCES activities(id) ON DELETE CASCADE,
    changed_at TIMESTAMP DEFAULT NOW(),
    changed_by VARCHAR(255),
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    trigger_event_id UUID REFERENCES events(id), -- NEW: which event triggered this
    notes TEXT,
    metadata JSONB DEFAULT '{}',

    -- Constraints
    CONSTRAINT chk_activity_history_status CHECK (
        from_status IN ('pending', 'in_progress', 'completed', 'failed', 'cancelled') OR from_status IS NULL
    ),
    CONSTRAINT chk_activity_history_to_status CHECK (
        to_status IN ('pending', 'in_progress', 'completed', 'failed', 'cancelled')
    )
);

-- Add comments for documentation
COMMENT ON TABLE activity_history IS 'Audit trail for activity status changes with event tracking';
COMMENT ON COLUMN activity_history.changed_by IS 'User or system that made the change';
COMMENT ON COLUMN activity_history.from_status IS 'Previous status (NULL for initial creation)';
COMMENT ON COLUMN activity_history.to_status IS 'New status after change';
COMMENT ON COLUMN activity_history.trigger_event_id IS 'Event that triggered this activity change (if applicable)';
COMMENT ON COLUMN activity_history.metadata IS 'Additional context about the change';

COMMIT;
