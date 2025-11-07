-- Migration: 008_create_indexes.sql
-- Description: Create performance indexes for all tables
-- Created: 2025-11-07

BEGIN;

-- ========================================
-- ROUTINES TABLE INDEXES
-- ========================================

-- Index for active routines lookup
CREATE INDEX idx_routines_active ON routines(is_active) WHERE is_active = true;

-- Index for routine name search
CREATE INDEX idx_routines_name ON routines(routine_name);

COMMENT ON INDEX idx_routines_active IS 'Fast lookup of active routines';
COMMENT ON INDEX idx_routines_name IS 'Index for routine name searches';

-- ========================================
-- ACTIVITIES TABLE INDEXES
-- ========================================

-- Composite index for scheduled activities by status
CREATE INDEX idx_activities_scheduled ON activities(scheduled_start, status);

-- Partial index for active activities (pending or in_progress)
CREATE INDEX idx_activities_status ON activities(status)
WHERE status IN ('pending', 'in_progress');

-- Partial index for in-progress activities with progress tracking
CREATE INDEX idx_activities_progress ON activities(progress_percentage)
WHERE status = 'in_progress';

-- Index for routine-based activities
CREATE INDEX idx_activities_routine_id ON activities(routine_id)
WHERE routine_id IS NOT NULL;

-- Index for activity type filtering
CREATE INDEX idx_activities_type ON activities(activity_type);

-- Index for assigned activities
CREATE INDEX idx_activities_assigned ON activities(assigned_to)
WHERE assigned_to IS NOT NULL;

-- Index for SLA breach monitoring
CREATE INDEX idx_activities_sla ON activities(sla_deadline, sla_status)
WHERE sla_deadline IS NOT NULL;

-- Index for parent-child relationships
CREATE INDEX idx_activities_parent ON activities(parent_activity_id)
WHERE parent_activity_id IS NOT NULL;

-- Composite index for scheduled date range queries
CREATE INDEX idx_activities_date_range ON activities(scheduled_start, scheduled_end);

COMMENT ON INDEX idx_activities_scheduled IS 'Composite index for scheduled activities queries';
COMMENT ON INDEX idx_activities_status IS 'Partial index for active activities';
COMMENT ON INDEX idx_activities_progress IS 'Index for progress tracking queries';
COMMENT ON INDEX idx_activities_sla IS 'Index for SLA monitoring and breach detection';

-- ========================================
-- EVENTS TABLE INDEXES
-- ========================================

-- Index for event status filtering
CREATE INDEX idx_events_status ON events(status);

-- Index for event creation time (for chronological queries)
CREATE INDEX idx_events_created ON events(created_at);

-- Index for event type filtering
CREATE INDEX idx_events_type ON events(event_type);

-- Index for performer lookups
CREATE INDEX idx_events_performer ON events(performer)
WHERE performer IS NOT NULL;

-- Index for location-based queries
CREATE INDEX idx_events_location ON events(location)
WHERE location IS NOT NULL;

-- Index for source tracking
CREATE INDEX idx_events_source ON events(source_type, source_id)
WHERE source_type IS NOT NULL;

-- Composite index for event lifecycle tracking
CREATE INDEX idx_events_lifecycle ON events(status, started_at, completed_at);

COMMENT ON INDEX idx_events_status IS 'Index for event status filtering';
COMMENT ON INDEX idx_events_created IS 'Index for chronological event queries';
COMMENT ON INDEX idx_events_type IS 'Index for event type filtering';
COMMENT ON INDEX idx_events_lifecycle IS 'Composite index for event lifecycle queries';

-- ========================================
-- ACTIVITY_EVENT_MAPPING TABLE INDEXES
-- ========================================

-- Index for activity-to-events lookups
CREATE INDEX idx_activity_event_activity ON activity_event_mapping(activity_id);

-- Index for event-to-activities lookups
CREATE INDEX idx_activity_event_event ON activity_event_mapping(event_id);

-- Composite index for bi-directional lookups
CREATE INDEX idx_activity_event_both ON activity_event_mapping(activity_id, event_id);

-- Index for required events filtering
CREATE INDEX idx_activity_event_required ON activity_event_mapping(activity_id, is_required)
WHERE is_required = true;

-- Index for sequential event processing
CREATE INDEX idx_activity_event_sequence ON activity_event_mapping(activity_id, sequence_order)
WHERE sequence_order IS NOT NULL;

COMMENT ON INDEX idx_activity_event_activity IS 'Index for finding all events of an activity';
COMMENT ON INDEX idx_activity_event_event IS 'Index for finding all activities of an event';
COMMENT ON INDEX idx_activity_event_both IS 'Composite index for bi-directional relationship queries';
COMMENT ON INDEX idx_activity_event_sequence IS 'Index for sequential event ordering';

-- ========================================
-- EVENT_HISTORY TABLE INDEXES
-- ========================================

-- Composite index for event history chronological queries
CREATE INDEX idx_event_history_event ON event_history(event_id, changed_at);

-- Index for history date range queries
CREATE INDEX idx_event_history_changed_at ON event_history(changed_at);

-- Index for user activity tracking
CREATE INDEX idx_event_history_changed_by ON event_history(changed_by)
WHERE changed_by IS NOT NULL;

COMMENT ON INDEX idx_event_history_event IS 'Index for retrieving event history chronologically';
COMMENT ON INDEX idx_event_history_changed_at IS 'Index for time-based history queries';

-- ========================================
-- ACTIVITY_HISTORY TABLE INDEXES
-- ========================================

-- Composite index for activity history chronological queries
CREATE INDEX idx_activity_history_activity ON activity_history(activity_id, changed_at);

-- Index for history date range queries
CREATE INDEX idx_activity_history_changed_at ON activity_history(changed_at);

-- Index for user activity tracking
CREATE INDEX idx_activity_history_changed_by ON activity_history(changed_by)
WHERE changed_by IS NOT NULL;

-- Partial index for event-triggered activity changes
CREATE INDEX idx_activity_history_trigger ON activity_history(trigger_event_id)
WHERE trigger_event_id IS NOT NULL;

COMMENT ON INDEX idx_activity_history_activity IS 'Index for retrieving activity history chronologically';
COMMENT ON INDEX idx_activity_history_trigger IS 'Index for event-triggered activity changes';

-- ========================================
-- LIVE_ACTIVITY_TRIGGERS TABLE INDEXES
-- ========================================

-- Partial index for active triggers
CREATE INDEX idx_live_triggers_active ON live_activity_triggers(is_active)
WHERE is_active = true;

-- Index for trigger type filtering
CREATE INDEX idx_live_triggers_type ON live_activity_triggers(trigger_type);

-- Index for trigger name search
CREATE INDEX idx_live_triggers_name ON live_activity_triggers(trigger_name);

-- GIN index for JSONB matching_rules queries
CREATE INDEX idx_live_triggers_rules ON live_activity_triggers USING GIN (matching_rules);

COMMENT ON INDEX idx_live_triggers_active IS 'Partial index for active triggers';
COMMENT ON INDEX idx_live_triggers_rules IS 'GIN index for efficient JSONB queries on matching rules';

COMMIT;
