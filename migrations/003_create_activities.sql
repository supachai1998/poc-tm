-- Migration: 003_create_activities.sql
-- Description: Create activities table for core activity tracking
-- Created: 2025-11-07

BEGIN;

-- Table: activities
-- Purpose: Core table for tracking all activities with progress tracking
CREATE TABLE activities (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    routine_id UUID REFERENCES routines(id) ON DELETE SET NULL,
    parent_activity_id UUID REFERENCES activities(id),
    activity_name VARCHAR(255) NOT NULL,
    activity_type VARCHAR(50) NOT NULL, -- 'routine', 'live', 'escalation'

    -- Scheduling
    scheduled_start TIMESTAMP NOT NULL,
    scheduled_end TIMESTAMP NOT NULL,

    -- Status tracking
    status VARCHAR(50) DEFAULT 'pending', -- pending, in_progress, completed, failed, cancelled
    sla_status VARCHAR(50) DEFAULT 'on_time', -- on_time, warning, breached
    sla_deadline TIMESTAMP,

    -- Progress tracking (event-driven)
    total_events_count INT DEFAULT 0,
    completed_events_count INT DEFAULT 0,
    progress_percentage DECIMAL(5,2) DEFAULT 0.00, -- 0.00 to 100.00

    -- Assignment
    assigned_to VARCHAR(255),
    priority VARCHAR(20) DEFAULT 'normal',

    -- Metadata
    context JSONB DEFAULT '{}',

    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- Constraints
    CONSTRAINT chk_activity_type CHECK (activity_type IN ('routine', 'live', 'escalation')),
    CONSTRAINT chk_status CHECK (status IN ('pending', 'in_progress', 'completed', 'failed', 'cancelled')),
    CONSTRAINT chk_sla_status CHECK (sla_status IN ('on_time', 'warning', 'breached')),
    CONSTRAINT chk_priority CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
    CONSTRAINT chk_progress_range CHECK (progress_percentage >= 0 AND progress_percentage <= 100),
    CONSTRAINT chk_scheduled_dates CHECK (scheduled_end >= scheduled_start)
);

-- Add comments for documentation
COMMENT ON TABLE activities IS 'Core table for tracking all activities with event-driven progress';
COMMENT ON COLUMN activities.activity_type IS 'Type: routine (from schedule), live (from trigger), escalation (from parent)';
COMMENT ON COLUMN activities.total_events_count IS 'Total number of events mapped to this activity';
COMMENT ON COLUMN activities.completed_events_count IS 'Number of completed events';
COMMENT ON COLUMN activities.progress_percentage IS 'Calculated progress based on event completion (0-100)';

COMMIT;
