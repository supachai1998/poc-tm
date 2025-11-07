# Quick Reference Card - Activity Tracking Database

## Table Quick Reference

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `routines` | Recurring templates | `schedule_cron`, `activities_template` |
| `activities` | Main tracking | `progress_percentage`, `status`, `sla_deadline` |
| `events` | Individual tasks | `status`, `event_type`, `performer` |
| `activity_event_mapping` | Links activities↔events | `weight`, `sequence_order` |
| `event_history` | Event audit | `from_status`, `to_status`, `changed_at` |
| `activity_history` | Activity audit | `trigger_event_id`, `changed_by` |
| `live_activity_triggers` | Webhook config | `matching_rules`, `events_template` |

## Status Values

### Activity Status
- `pending` - Not started
- `in_progress` - Being worked on
- `completed` - Finished successfully
- `failed` - Could not complete
- `cancelled` - Manually cancelled

### Event Status
- `to_do` - Not started
- `in_progress` - Being worked on
- `done` - Completed

### SLA Status
- `on_time` - Within deadline
- `warning` - Approaching deadline
- `breached` - Deadline passed

## Common Queries

### Get Activity Progress
```sql
SELECT
    activity_name,
    progress_percentage,
    completed_events_count || '/' || total_events_count as events,
    status
FROM activities
WHERE status = 'in_progress'
ORDER BY progress_percentage DESC;
```

### Complete an Event
```sql
-- This will auto-update activity progress via trigger
UPDATE events
SET
    status = 'done',
    completed_at = NOW(),
    performer = 'user_123'
WHERE id = 'event-uuid';
```

### Create Activity with Events
```sql
-- 1. Create activity
INSERT INTO activities (activity_name, activity_type, scheduled_start, scheduled_end)
VALUES ('My Task', 'live', NOW(), NOW() + INTERVAL '2 hours')
RETURNING id;

-- 2. Create events
INSERT INTO events (event_name, event_type)
VALUES ('Step 1', 'scan'), ('Step 2', 'check')
RETURNING id;

-- 3. Map events to activity
INSERT INTO activity_event_mapping (activity_id, event_id, weight)
VALUES
    ('activity-id', 'event1-id', 0.5),
    ('activity-id', 'event2-id', 0.5);
```

### Find SLA Breaches
```sql
SELECT
    activity_name,
    sla_deadline,
    EXTRACT(EPOCH FROM (sla_deadline - NOW()))/3600 as hours_remaining,
    progress_percentage
FROM activities
WHERE status IN ('pending', 'in_progress')
  AND sla_deadline < NOW() + INTERVAL '1 hour'
ORDER BY sla_deadline;
```

### Get Event History
```sql
SELECT
    e.event_name,
    eh.changed_at,
    eh.from_status,
    eh.to_status,
    eh.changed_by
FROM event_history eh
JOIN events e ON e.id = eh.event_id
WHERE eh.changed_at >= NOW() - INTERVAL '24 hours'
ORDER BY eh.changed_at DESC;
```

## Progress Calculation

### Formula
```
progress = (sum of completed event weights / sum of all event weights) × 100
```

### Example
Activity has 3 events:
- Event A: weight=0.3, status=done → contributes 0.3
- Event B: weight=0.5, status=done → contributes 0.5
- Event C: weight=0.2, status=to_do → contributes 0

```
Total weight = 0.3 + 0.5 + 0.2 = 1.0
Completed weight = 0.3 + 0.5 = 0.8
Progress = (0.8 / 1.0) × 100 = 80%
```

## Triggers Reference

| Trigger | Fires On | Action |
|---------|----------|--------|
| `trigger_update_activity_progress` | Event status update | Recalculates activity progress |
| `trigger_log_event_status_change` | Event insert/update | Logs to event_history |
| `trigger_log_activity_status_change` | Activity insert/update | Logs to activity_history |
| `trigger_*_updated_at` | Any update | Sets updated_at = NOW() |

## Indexes for Performance

```sql
-- Fast active activity lookups
SELECT * FROM activities
WHERE status IN ('pending', 'in_progress'); -- Uses idx_activities_status

-- Fast scheduled query
SELECT * FROM activities
WHERE scheduled_start BETWEEN '2025-11-07' AND '2025-11-08'
  AND status = 'pending'; -- Uses idx_activities_scheduled

-- Fast event-to-activity lookup
SELECT * FROM activity_event_mapping
WHERE event_id = 'uuid'; -- Uses idx_activity_event_event

-- Fast JSONB matching
SELECT * FROM live_activity_triggers
WHERE matching_rules @> '{"event_type": "po_arrival"}'; -- Uses idx_live_triggers_rules
```

## JSONB Examples

### activity_template (in live_activity_triggers)
```json
{
  "activity_name": "Process {{po_number}}",
  "activity_type": "live",
  "priority": "high",
  "sla_hours": 4
}
```

### events_template (in live_activity_triggers)
```json
[
  {
    "event_name": "Scan barcode",
    "event_type": "scan",
    "weight": 0.3,
    "is_required": true
  },
  {
    "event_name": "Verify items",
    "event_type": "check",
    "weight": 0.7,
    "is_required": true
  }
]
```

### context (in activities)
```json
{
  "store_name": "Store A",
  "po_number": "PO-2025-001",
  "custom_field": "value"
}
```

### metadata (in events)
```json
{
  "barcode": "123456789",
  "quantity": 50,
  "location": "Warehouse-A1"
}
```

## Connection Strings

### Golang
```go
import (
    "database/sql"
    _ "github.com/lib/pq"
)

connStr := "host=localhost port=5432 user=postgres password=postgres dbname=activity_tracking sslmode=disable"
db, err := sql.Open("postgres", connStr)
```

### psql
```bash
psql "postgresql://postgres:postgres@localhost:5432/activity_tracking"
```

### Docker
```bash
docker run -d \
  --name poc-tm-db \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=activity_tracking \
  -p 5432:5432 \
  postgres:15-alpine
```

## Migration Commands

### Run All
```bash
cd migrations
./run_migrations.sh "postgresql://postgres:postgres@localhost:5432/activity_tracking"
```

### Verify
```bash
psql -U postgres -d activity_tracking -f verify_schema.sql
```

### Individual Migration
```bash
psql -U postgres -d activity_tracking -f 001_create_extensions.sql
```

## Useful psql Commands

```bash
\dt                    # List tables
\d activities          # Describe table
\df                    # List functions
\di                    # List indexes
\l                     # List databases
\c dbname              # Connect to database
\q                     # Quit
```

## Common Patterns

### Check Progress Update Trigger
```sql
-- Update event status
UPDATE events SET status = 'done' WHERE id = 'event-id';

-- Verify activity updated
SELECT progress_percentage, completed_events_count
FROM activities
WHERE id = 'activity-id';
```

### Bulk Event Completion
```sql
-- Mark multiple events as done
UPDATE events
SET status = 'done', completed_at = NOW()
WHERE id IN ('event1-id', 'event2-id', 'event3-id');

-- Progress auto-updates for all affected activities
```

### Create Routine with Events
```sql
INSERT INTO routines (
    routine_name,
    schedule_cron,
    activities_template
) VALUES (
    'Daily Task',
    '0 9 * * MON-FRI',
    '{
        "activity_name": "Daily Task - {{date}}",
        "events": [
            {"event_name": "Step 1", "event_type": "scan", "weight": 0.5},
            {"event_name": "Step 2", "event_type": "check", "weight": 0.5}
        ]
    }'::jsonb
);
```

## Performance Tips

1. **Use partial indexes** - Already created for active records
2. **Filter by status** - Always use status in WHERE clauses
3. **Use prepared statements** - In your Golang code
4. **Connection pooling** - Set max connections appropriately
5. **JSONB indexing** - Use @> operator for JSONB queries
6. **Limit results** - Always use LIMIT for large result sets

## Troubleshooting

### Progress Not Updating?
```sql
-- Check if trigger exists
SELECT * FROM pg_trigger WHERE tgname = 'trigger_update_activity_progress';

-- Check mapping exists
SELECT * FROM activity_event_mapping WHERE activity_id = 'your-id';
```

### History Not Logging?
```sql
-- Check triggers
\df log_*

-- Manually insert to test
UPDATE events SET status = 'done' WHERE id = 'event-id';
SELECT * FROM event_history ORDER BY changed_at DESC LIMIT 1;
```

### Slow Queries?
```sql
-- Check query plan
EXPLAIN ANALYZE
SELECT * FROM activities WHERE status = 'pending';

-- Verify indexes
\di+ activities
```

---

**Quick Tips:**
- Always use transactions for multi-step operations
- Let triggers handle progress calculation (don't calculate in app)
- Use JSONB for flexible metadata
- Check history tables for audit trail
- Monitor SLA status regularly
