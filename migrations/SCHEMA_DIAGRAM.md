# Database Schema Diagram

## Entity Relationship Overview

```
┌─────────────────────┐
│     routines        │
│─────────────────────│
│ id (PK)             │
│ routine_name        │
│ schedule_cron       │
│ activities_template │◄───┐
│ is_active           │    │
└─────────────────────┘    │
                           │ (generates)
                           │
┌──────────────────────────▼────────────────────────┐
│              activities                           │
│───────────────────────────────────────────────────│
│ id (PK)                                          │
│ routine_id (FK) ────────────────────────────────►│
│ parent_activity_id (FK, self-reference)          │
│ activity_name                                     │
│ activity_type (routine/live/escalation)          │
│ scheduled_start, scheduled_end                    │
│ status (pending/in_progress/completed/...)       │
│ sla_status, sla_deadline                         │
│ total_events_count                               │◄─── Auto-updated by trigger
│ completed_events_count                           │◄─── Auto-updated by trigger
│ progress_percentage                              │◄─── Auto-updated by trigger
│ assigned_to, priority                            │
│ context (JSONB)                                  │
└───────────────────────────┬──────────────────────┘
                            │
                            │
                 ┌──────────▼──────────┐
                 │activity_event_mapping│
                 │──────────────────────│
                 │ id (PK)              │
                 │ activity_id (FK) ────┼─────┐
                 │ event_id (FK) ───────┼───┐ │
                 │ is_required          │   │ │
                 │ weight               │   │ │◄── Used for progress calc
                 │ sequence_order       │   │ │
                 │ contributes_to_start │   │ │
                 │ contributes_to_comp. │   │ │
                 └──────────────────────┘   │ │
                                            │ │
                                            │ │
                 ┌──────────────────────────▼─▼──┐
                 │         events                │
                 │───────────────────────────────│
                 │ id (PK)                       │
                 │ event_name                    │
                 │ event_type (scan/move/check)  │
                 │ status (to_do/in_prog/done)   │◄── Trigger on UPDATE
                 │ started_at, completed_at      │
                 │ performer, location, quantity │
                 │ metadata (JSONB)              │
                 │ source_type, source_id        │
                 └───────────────┬───────────────┘
                                 │
                                 │
                  ┌──────────────▼──────────────┐
                  │     event_history           │
                  │─────────────────────────────│
                  │ id (PK)                     │
                  │ event_id (FK)               │
                  │ changed_at                  │
                  │ changed_by                  │
                  │ from_status, to_status      │
                  │ notes, metadata             │
                  └─────────────────────────────┘

                  ┌─────────────────────────────┐
                  │   activity_history          │
                  │─────────────────────────────│
                  │ id (PK)                     │
                  │ activity_id (FK)            │
                  │ trigger_event_id (FK)       │◄── Links to triggering event
                  │ changed_at                  │
                  │ changed_by                  │
                  │ from_status, to_status      │
                  │ notes, metadata             │
                  └─────────────────────────────┘

┌─────────────────────────────┐
│ live_activity_triggers      │
│─────────────────────────────│
│ id (PK)                     │
│ trigger_name                │
│ trigger_type                │
│ matching_rules (JSONB)      │
│ activity_template (JSONB)   │◄── Template for creating activities
│ events_template (JSONB)     │◄── Template for creating events
│ is_active                   │
└─────────────────────────────┘
```

## Table Relationships

### One-to-Many Relationships
- `routines` → `activities` (one routine generates many activities)
- `activities` → `activities` (parent-child for escalations)
- `events` → `event_history` (one event has many history records)
- `activities` → `activity_history` (one activity has many history records)

### Many-to-Many Relationship
- `activities` ←→ `events` (through `activity_event_mapping`)
  - One activity can have multiple events
  - One event can contribute to multiple activities
  - Junction table includes weight and sequence information

## Key Database Triggers

### 1. Progress Calculation Trigger
```sql
TRIGGER: trigger_update_activity_progress
FIRES: AFTER UPDATE OF status ON events
ACTION: Calls update_activity_progress()
RESULT: Updates activities.progress_percentage, total_events_count, completed_events_count
```

**Logic Flow:**
1. Event status changes (e.g., to_do → done)
2. Trigger finds all activities linked to this event
3. For each activity:
   - Calculates total weight sum of all events
   - Calculates completed weight sum (events with status = 'done')
   - Progress = (completed_weight / total_weight) × 100
   - Updates counts and percentage

### 2. Event History Trigger
```sql
TRIGGER: trigger_log_event_status_change
FIRES: AFTER INSERT OR UPDATE OF status ON events
ACTION: Calls log_event_status_change()
RESULT: Creates record in event_history
```

### 3. Activity History Trigger
```sql
TRIGGER: trigger_log_activity_status_change
FIRES: AFTER INSERT OR UPDATE OF status ON activities
ACTION: Calls log_activity_status_change()
RESULT: Creates record in activity_history
```

### 4. Timestamp Update Triggers
```sql
TRIGGER: trigger_routines_updated_at
TRIGGER: trigger_activities_updated_at
TRIGGER: trigger_events_updated_at
FIRES: BEFORE UPDATE
ACTION: Calls update_timestamp()
RESULT: Sets updated_at = NOW()
```

## Data Flow Example

### Scenario: Creating and Completing an Activity

1. **Create Activity** (Warehouse Receiving)
   ```sql
   INSERT INTO activities (activity_name, ...)
   ```

2. **Create Events**
   ```sql
   INSERT INTO events (event_name, event_type, status)
   VALUES ('Scan shipment', 'scan', 'to_do'),
          ('Verify count', 'check', 'to_do'),
          ('Move to storage', 'move', 'to_do')
   ```

3. **Map Events to Activity**
   ```sql
   INSERT INTO activity_event_mapping (activity_id, event_id, weight)
   VALUES (activity_id, scan_event_id, 0.3),
          (activity_id, verify_event_id, 0.3),
          (activity_id, move_event_id, 0.4)
   ```

4. **Complete First Event**
   ```sql
   UPDATE events SET status = 'done' WHERE id = scan_event_id
   ```
   - Trigger fires: `trigger_update_activity_progress`
   - Activity progress updated: 30% (0.3 / 1.0 × 100)
   - History logged in `event_history`

5. **Complete Second Event**
   ```sql
   UPDATE events SET status = 'done' WHERE id = verify_event_id
   ```
   - Trigger fires again
   - Activity progress updated: 60% (0.6 / 1.0 × 100)

6. **Complete Final Event**
   ```sql
   UPDATE events SET status = 'done' WHERE id = move_event_id
   ```
   - Trigger fires
   - Activity progress updated: 100% (1.0 / 1.0 × 100)
   - Application can then update activity status to 'completed'

## Progress Calculation Formula

```
Total Weight = SUM(weight) for all mapped events
Completed Weight = SUM(weight) for events WHERE status = 'done'
Progress Percentage = (Completed Weight / Total Weight) × 100
```

### Example Calculation

Activity has 4 events:
- Event A: weight = 0.2, status = 'done'
- Event B: weight = 0.3, status = 'done'
- Event C: weight = 0.2, status = 'in_progress'
- Event D: weight = 0.3, status = 'to_do'

```
Total Weight = 0.2 + 0.3 + 0.2 + 0.3 = 1.0
Completed Weight = 0.2 + 0.3 = 0.5
Progress = (0.5 / 1.0) × 100 = 50%
```

## Index Strategy

### High-Performance Queries Supported

1. **Find pending/in-progress activities**
   - `idx_activities_status` (partial index)

2. **Get scheduled activities for a date range**
   - `idx_activities_scheduled` (composite)
   - `idx_activities_date_range`

3. **Find all events for an activity**
   - `idx_activity_event_activity`

4. **Find all activities for an event**
   - `idx_activity_event_event`

5. **Monitor SLA breaches**
   - `idx_activities_sla`

6. **Event history lookups**
   - `idx_event_history_event`

7. **JSONB queries on matching rules**
   - `idx_live_triggers_rules` (GIN index)

## JSONB Schema Examples

### activities.context
```json
{
  "store_name": "Store A",
  "location": "Warehouse Section B",
  "po_number": "PO-2025-001",
  "custom_field": "value"
}
```

### events.metadata
```json
{
  "barcode": "123456789",
  "quantity_scanned": 50,
  "discrepancy_found": false,
  "notes": "All items verified"
}
```

### live_activity_triggers.events_template
```json
[
  {
    "event_name": "Scan incoming goods",
    "event_type": "scan",
    "is_required": true,
    "weight": 0.3,
    "sequence_order": 1
  },
  {
    "event_name": "Move to storage",
    "event_type": "move",
    "is_required": true,
    "weight": 0.7,
    "sequence_order": 2
  }
]
```

## Performance Considerations

1. **Trigger Optimization**: Progress calculation trigger is optimized to only update affected activities
2. **Partial Indexes**: Used for frequently filtered subsets (active activities, pending events)
3. **JSONB Indexing**: GIN index on matching_rules for fast trigger matching
4. **Cascade Deletes**: Properly configured to maintain referential integrity
5. **Timestamp Automation**: Updated via triggers, not application logic

## Query Examples

### Get Activity with Progress Details
```sql
SELECT
  a.activity_name,
  a.status,
  a.progress_percentage,
  a.completed_events_count || '/' || a.total_events_count as progress,
  COUNT(e.id) as total_events,
  COUNT(CASE WHEN e.status = 'done' THEN 1 END) as completed
FROM activities a
LEFT JOIN activity_event_mapping aem ON aem.activity_id = a.id
LEFT JOIN events e ON e.id = aem.event_id
WHERE a.id = 'activity-uuid'
GROUP BY a.id;
```

### Find Activities Approaching SLA Breach
```sql
SELECT *
FROM activities
WHERE sla_deadline < NOW() + INTERVAL '1 hour'
  AND status IN ('pending', 'in_progress')
  AND sla_status != 'breached';
```

### Get Event History for Audit
```sql
SELECT
  e.event_name,
  eh.changed_at,
  eh.changed_by,
  eh.from_status,
  eh.to_status,
  eh.notes
FROM event_history eh
JOIN events e ON e.id = eh.event_id
WHERE eh.changed_at >= NOW() - INTERVAL '24 hours'
ORDER BY eh.changed_at DESC;
```
