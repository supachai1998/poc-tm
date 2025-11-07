-- Migration: 007_create_triggers.sql
-- Description: Create database triggers for automatic progress calculation and audit logging
-- Created: 2025-11-07

BEGIN;

-- ========================================
-- FUNCTION: update_activity_progress
-- Purpose: Recalculate activity progress when events change status
-- ========================================
CREATE OR REPLACE FUNCTION update_activity_progress()
RETURNS TRIGGER AS $$
DECLARE
    v_activity_id UUID;
    v_total_weight DECIMAL;
    v_completed_weight DECIMAL;
    v_progress DECIMAL;
    v_total_count INT;
    v_completed_count INT;
BEGIN
    -- Get activity_id from the mapping table
    -- This function is called when events.status changes
    -- We need to find all activities linked to this event
    FOR v_activity_id IN
        SELECT DISTINCT activity_id
        FROM activity_event_mapping
        WHERE event_id = NEW.id
    LOOP
        -- Calculate total and completed weights for this activity
        SELECT
            COALESCE(SUM(aem.weight), 0),
            COALESCE(SUM(CASE WHEN e.status = 'done' THEN aem.weight ELSE 0 END), 0),
            COUNT(*),
            COUNT(CASE WHEN e.status = 'done' THEN 1 END)
        INTO v_total_weight, v_completed_weight, v_total_count, v_completed_count
        FROM activity_event_mapping aem
        JOIN events e ON e.id = aem.event_id
        WHERE aem.activity_id = v_activity_id;

        -- Calculate progress percentage
        IF v_total_weight > 0 THEN
            v_progress := (v_completed_weight / v_total_weight) * 100;
        ELSE
            v_progress := 0;
        END IF;

        -- Update activity with calculated progress
        UPDATE activities
        SET
            progress_percentage = ROUND(v_progress, 2),
            total_events_count = v_total_count,
            completed_events_count = v_completed_count,
            updated_at = NOW()
        WHERE id = v_activity_id;
    END LOOP;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION update_activity_progress() IS 'Automatically recalculates activity progress when event status changes';

-- ========================================
-- TRIGGER: trigger_update_activity_progress
-- Purpose: Fire on event status changes
-- ========================================
CREATE TRIGGER trigger_update_activity_progress
AFTER UPDATE OF status ON events
FOR EACH ROW
WHEN (OLD.status IS DISTINCT FROM NEW.status)
EXECUTE FUNCTION update_activity_progress();

COMMENT ON TRIGGER trigger_update_activity_progress ON events IS 'Recalculates activity progress when event status changes';

-- ========================================
-- FUNCTION: log_event_status_change
-- Purpose: Automatically log event status changes to event_history
-- ========================================
CREATE OR REPLACE FUNCTION log_event_status_change()
RETURNS TRIGGER AS $$
BEGIN
    -- Only log if status actually changed
    IF (TG_OP = 'UPDATE' AND OLD.status IS DISTINCT FROM NEW.status) OR TG_OP = 'INSERT' THEN
        INSERT INTO event_history (
            event_id,
            changed_at,
            changed_by,
            from_status,
            to_status,
            notes,
            metadata
        ) VALUES (
            NEW.id,
            NOW(),
            NEW.performer, -- Use performer as changed_by
            CASE WHEN TG_OP = 'INSERT' THEN NULL ELSE OLD.status END,
            NEW.status,
            CASE
                WHEN TG_OP = 'INSERT' THEN 'Event created'
                ELSE 'Status changed from ' || COALESCE(OLD.status, 'NULL') || ' to ' || NEW.status
            END,
            jsonb_build_object(
                'operation', TG_OP,
                'event_type', NEW.event_type,
                'location', NEW.location,
                'source_type', NEW.source_type
            )
        );
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION log_event_status_change() IS 'Automatically logs event status changes to event_history table';

-- ========================================
-- TRIGGER: trigger_log_event_status_change
-- Purpose: Fire on event creation and status updates
-- ========================================
CREATE TRIGGER trigger_log_event_status_change
AFTER INSERT OR UPDATE OF status ON events
FOR EACH ROW
EXECUTE FUNCTION log_event_status_change();

COMMENT ON TRIGGER trigger_log_event_status_change ON events IS 'Logs event status changes to history table';

-- ========================================
-- FUNCTION: log_activity_status_change
-- Purpose: Automatically log activity status changes to activity_history
-- ========================================
CREATE OR REPLACE FUNCTION log_activity_status_change()
RETURNS TRIGGER AS $$
BEGIN
    -- Only log if status actually changed
    IF (TG_OP = 'UPDATE' AND OLD.status IS DISTINCT FROM NEW.status) OR TG_OP = 'INSERT' THEN
        INSERT INTO activity_history (
            activity_id,
            changed_at,
            changed_by,
            from_status,
            to_status,
            trigger_event_id,
            notes,
            metadata
        ) VALUES (
            NEW.id,
            NOW(),
            NEW.assigned_to, -- Use assigned_to as changed_by
            CASE WHEN TG_OP = 'INSERT' THEN NULL ELSE OLD.status END,
            NEW.status,
            NULL, -- Will be set by application when event triggers activity change
            CASE
                WHEN TG_OP = 'INSERT' THEN 'Activity created'
                ELSE 'Status changed from ' || COALESCE(OLD.status, 'NULL') || ' to ' || NEW.status
            END,
            jsonb_build_object(
                'operation', TG_OP,
                'activity_type', NEW.activity_type,
                'progress_percentage', NEW.progress_percentage,
                'sla_status', NEW.sla_status
            )
        );
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION log_activity_status_change() IS 'Automatically logs activity status changes to activity_history table';

-- ========================================
-- TRIGGER: trigger_log_activity_status_change
-- Purpose: Fire on activity creation and status updates
-- ========================================
CREATE TRIGGER trigger_log_activity_status_change
AFTER INSERT OR UPDATE OF status ON activities
FOR EACH ROW
EXECUTE FUNCTION log_activity_status_change();

COMMENT ON TRIGGER trigger_log_activity_status_change ON activities IS 'Logs activity status changes to history table';

-- ========================================
-- FUNCTION: update_timestamp
-- Purpose: Generic function to update updated_at timestamp
-- ========================================
CREATE OR REPLACE FUNCTION update_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION update_timestamp() IS 'Updates updated_at timestamp on row modification';

-- ========================================
-- TRIGGERS: Auto-update updated_at timestamps
-- ========================================
CREATE TRIGGER trigger_routines_updated_at
BEFORE UPDATE ON routines
FOR EACH ROW
EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trigger_activities_updated_at
BEFORE UPDATE ON activities
FOR EACH ROW
EXECUTE FUNCTION update_timestamp();

CREATE TRIGGER trigger_events_updated_at
BEFORE UPDATE ON events
FOR EACH ROW
EXECUTE FUNCTION update_timestamp();

COMMIT;
