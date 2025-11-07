# Database Schema Agent Context (Golang + Event-Driven)

## Role & Responsibility
You are responsible for creating and maintaining the database schema for the MVP Activity Tracking System with event-driven architecture. This version supports many-to-many relationships between activities and events.

## Updated Core Tables

### 1. routines (unchanged)
Store recurring task templates that generate activities based on schedule.

```sql
CREATE TABLE routines (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    routine_name VARCHAR(255) NOT NULL,
    description TEXT,
    schedule_cron VARCHAR(100) NOT NULL,
    schedule_config JSONB DEFAULT '{}',
    activities_template JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### 2. activities (modified for event tracking)
Core table for tracking all activities.

```sql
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
    
    -- Progress tracking (NEW)
    total_events_count INT DEFAULT 0,
    completed_events_count INT DEFAULT 0,
    progress_percentage DECIMAL(5,2) DEFAULT 0.00, -- 0.00 to 100.00
    
    -- Assignment
    assigned_to VARCHAR(255),
    priority VARCHAR(20) DEFAULT 'normal',
    
    -- Metadata
    context JSONB DEFAULT '{}',
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### 3. events (NEW table)
Individual events that contribute to activity completion.

```sql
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
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### 4. activity_event_mapping (NEW - junction table)
Many-to-many relationship between activities and events.

```sql
CREATE TABLE activity_event_mapping (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    activity_id UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    
    -- Mapping details
    is_required BOOLEAN DEFAULT true, -- required for activity completion
    weight DECIMAL(5,2) DEFAULT 1.00, -- event weight in activity progress
    sequence_order INT, -- optional ordering
    
    -- Status sync
    contributes_to_start BOOLEAN DEFAULT false, -- event starts activity
    contributes_to_complete BOOLEAN DEFAULT true, -- event completes activity
    
    created_at TIMESTAMP DEFAULT NOW(),
    
    UNIQUE(activity_id, event_id)
);
```

### 5. event_history (NEW)
Audit trail for event status changes.

```sql
CREATE TABLE event_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_id UUID REFERENCES events(id) ON DELETE CASCADE,
    changed_at TIMESTAMP DEFAULT NOW(),
    changed_by VARCHAR(255),
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    notes TEXT,
    metadata JSONB DEFAULT '{}'
);
```

### 6. activity_history (modified)
Enhanced to track event-driven changes.

```sql
CREATE TABLE activity_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    activity_id UUID REFERENCES activities(id) ON DELETE CASCADE,
    changed_at TIMESTAMP DEFAULT NOW(),
    changed_by VARCHAR(255),
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    trigger_event_id UUID REFERENCES events(id), -- NEW: which event triggered this
    notes TEXT,
    metadata JSONB DEFAULT '{}'
);
```

### 7. live_activity_triggers (enhanced)
Configuration for creating activities and their events from external triggers.

```sql
CREATE TABLE live_activity_triggers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    trigger_name VARCHAR(255) NOT NULL,
    trigger_type VARCHAR(50) NOT NULL,
    matching_rules JSONB NOT NULL,
    
    -- Templates
    activity_template JSONB NOT NULL,
    events_template JSONB NOT NULL, -- NEW: template for creating events
    
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Example events_template:
-- [
--   {
--     "event_name": "Scan incoming goods",
--     "event_type": "scan",
--     "is_required": true,
--     "weight": 0.3
--   },
--   {
--     "event_name": "Move to storage",
--     "event_type": "move",
--     "is_required": true,
--     "weight": 0.7
--   }
-- ]
```

## Required Indexes

```sql
-- Performance indexes
CREATE INDEX idx_activities_scheduled ON activities(scheduled_start, status);
CREATE INDEX idx_activities_status ON activities(status) WHERE status IN ('pending', 'in_progress');
CREATE INDEX idx_activities_progress ON activities(progress_percentage) WHERE status = 'in_progress';

CREATE INDEX idx_events_status ON events(status);
CREATE INDEX idx_events_created ON events(created_at);

CREATE INDEX idx_activity_event_activity ON activity_event_mapping(activity_id);
CREATE INDEX idx_activity_event_event ON activity_event_mapping(event_id);
CREATE INDEX idx_activity_event_both ON activity_event_mapping(activity_id, event_id);

CREATE INDEX idx_event_history_event ON event_history(event_id, changed_at);
CREATE INDEX idx_activity_history_trigger ON activity_history(trigger_event_id) WHERE trigger_event_id IS NOT NULL;
```

## Progress Calculation Rules

```sql
-- Function to update activity progress based on events
CREATE OR REPLACE FUNCTION update_activity_progress()
RETURNS TRIGGER AS $$
DECLARE
    total_weight DECIMAL;
    completed_weight DECIMAL;
    progress DECIMAL;
BEGIN
    -- Calculate total and completed weights
    SELECT 
        COALESCE(SUM(aem.weight), 0),
        COALESCE(SUM(CASE WHEN e.status = 'done' THEN aem.weight ELSE 0 END), 0)
    INTO total_weight, completed_weight
    FROM activity_event_mapping aem
    JOIN events e ON e.id = aem.event_id
    WHERE aem.activity_id = NEW.activity_id;
    
    -- Calculate progress percentage
    IF total_weight > 0 THEN
        progress := (completed_weight / total_weight) * 100;
    ELSE
        progress := 0;
    END IF;
    
    -- Update activity
    UPDATE activities
    SET 
        progress_percentage = progress,
        completed_events_count = (
            SELECT COUNT(*) 
            FROM activity_event_mapping aem2
            JOIN events e2 ON e2.id = aem2.event_id
            WHERE aem2.activity_id = NEW.activity_id 
            AND e2.status = 'done'
        ),
        updated_at = NOW()
    WHERE id = NEW.activity_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger on event status changes
CREATE TRIGGER trigger_update_activity_progress
AFTER UPDATE OF status ON events
FOR EACH ROW
EXECUTE FUNCTION update_activity_progress();
```

## Migration Strategy

1. Create tables in order: routines → activities → events → activity_event_mapping → histories → triggers
2. Add foreign key constraints after all tables exist
3. Create indexes last for better performance
4. Create functions and triggers
5. Use transactions for each migration file

## Example: Activity with Multiple Events

```sql
-- Activity: "รับสินค้าจากคลัง" (Receive goods from warehouse)
INSERT INTO activities (activity_name, activity_type, scheduled_start, scheduled_end, total_events_count)
VALUES ('รับสินค้าจากคลัง - Store A', 'routine', '2025-11-07 09:00:00', '2025-11-07 11:00:00', 3);

-- Events for this activity
INSERT INTO events (event_name, event_type) VALUES 
('Scan incoming shipment', 'scan'),
('Verify item count', 'check'),
('Move to storage area', 'move');

-- Map events to activity
INSERT INTO activity_event_mapping (activity_id, event_id, weight, sequence_order)
SELECT 
    a.id,
    e.id,
    CASE 
        WHEN e.event_type = 'scan' THEN 0.3
        WHEN e.event_type = 'check' THEN 0.3
        WHEN e.event_type = 'move' THEN 0.4
    END,
    CASE 
        WHEN e.event_type = 'scan' THEN 1
        WHEN e.event_type = 'check' THEN 2
        WHEN e.event_type = 'move' THEN 3
    END
FROM activities a, events e
WHERE a.activity_name = 'รับสินค้าจากคลัง - Store A'
AND e.event_name IN ('Scan incoming shipment', 'Verify item count', 'Move to storage area');
```

## Key Design Decisions

1. **Event-driven progress**: Activity progress calculated from event completion
2. **Flexible mapping**: Events can affect multiple activities
3. **Weight system**: Events can have different importance (weights)
4. **Audit trail**: Both activities and events have history tables
5. **Progress tracking**: Real-time progress percentage calculation
6. **No tenant_id**: Single instance for MVP

## Golang-Specific Considerations

- Use `github.com/lib/pq` for PostgreSQL driver
- Use `github.com/google/uuid` for UUID generation
- Consider using `sqlx` for easier database operations
- Implement connection pooling with proper settings
- Use prepared statements to prevent SQL injection
