# Database Migrations for MVP Activity Tracking System

This directory contains PostgreSQL migration files for the event-driven Activity Tracking System.

## Migration Order

The migrations must be executed in the following order:

1. **001_create_extensions.sql** - Enable UUID-OSSP extension
2. **002_create_routines.sql** - Create routines table
3. **003_create_activities.sql** - Create activities table
4. **004_create_events.sql** - Create events table
5. **005_create_activity_event_mapping.sql** - Create junction table and live triggers
6. **006_create_histories.sql** - Create history/audit tables
7. **007_create_triggers.sql** - Create database triggers and functions
8. **008_create_indexes.sql** - Create performance indexes
9. **009_seed_data.sql** - (Optional) Seed test data

## Database Schema Overview

### Core Tables

#### 1. routines
Stores recurring task templates that generate activities based on schedule.
- Uses cron expressions for scheduling
- Contains JSONB template for activity generation
- Includes events template for automatic event creation

#### 2. activities
Main table for tracking all activities with event-driven progress.
- Tracks progress via `progress_percentage`, `total_events_count`, `completed_events_count`
- Supports three types: routine, live, escalation
- Includes SLA tracking and status management

#### 3. events
Individual trackable events that contribute to activity completion.
- Three status levels: to_do, in_progress, done
- Tracks performer, location, quantity, and metadata
- Supports multiple source types: manual, scanner, system

#### 4. activity_event_mapping
Many-to-many junction table linking activities to events.
- Uses weight system for progress calculation
- Supports sequential ordering
- Configurable contribution to activity lifecycle

#### 5. event_history
Audit trail for all event status changes.
- Automatic logging via database trigger
- Tracks who changed what and when

#### 6. activity_history
Audit trail for all activity status changes.
- Links to triggering events
- Automatic logging via database trigger

#### 7. live_activity_triggers
Configuration for creating activities from external triggers.
- JSONB-based matching rules
- Templates for both activities and events

## Key Features

### Automatic Progress Calculation
- Trigger function `update_activity_progress()` automatically recalculates activity progress when event status changes
- Uses weighted sum: `progress = (completed_weight / total_weight) * 100`
- Updates `progress_percentage`, `total_events_count`, and `completed_events_count`

### Audit Trail
- All status changes automatically logged to history tables
- Triggers: `log_event_status_change()` and `log_activity_status_change()`

### Performance Indexes
- Optimized indexes for common query patterns
- Partial indexes for active records
- GIN index for JSONB queries
- Composite indexes for date range and status queries

## Running Migrations

### Using psql

```bash
# Run all migrations in order
for file in migrations/*.sql; do
    psql -U your_user -d your_database -f "$file"
done

# Or run individually
psql -U your_user -d your_database -f migrations/001_create_extensions.sql
```

### Using Golang migrate tool

```bash
# Install migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path ./migrations -database "postgresql://user:pass@localhost:5432/dbname?sslmode=disable" up

# Rollback (if rollback files are created)
migrate -path ./migrations -database "postgresql://user:pass@localhost:5432/dbname?sslmode=disable" down
```

### Using Docker

```bash
# Start PostgreSQL container
docker run -d \
  --name poc-tm-db \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=activity_tracking \
  -p 5432:5432 \
  postgres:15-alpine

# Run migrations
docker exec -i poc-tm-db psql -U postgres -d activity_tracking < migrations/001_create_extensions.sql
# ... repeat for each file
```

## Testing the Schema

After running migrations, verify the schema:

```sql
-- Check tables
\dt

-- Verify triggers
SELECT trigger_name, event_object_table, action_statement
FROM information_schema.triggers
WHERE trigger_schema = 'public';

-- Test progress calculation
-- Complete an event and watch activity progress update
UPDATE events SET status = 'done' WHERE event_name = 'Scan incoming shipment';

-- Check activity progress
SELECT activity_name, progress_percentage, completed_events_count, total_events_count
FROM activities;

-- View history
SELECT * FROM event_history ORDER BY changed_at DESC LIMIT 10;
```

## Example Usage

See `009_seed_data.sql` for examples of:
- Creating routines with event templates
- Creating activities with multiple events
- Mapping events to activities with weights
- Progress calculation in action

## Database Connection for Golang

```go
import (
    "database/sql"
    _ "github.com/lib/pq"
)

connStr := "host=localhost port=5432 user=postgres password=postgres dbname=activity_tracking sslmode=disable"
db, err := sql.Open("postgres", connStr)
```

## Schema Validation

All tables include:
- UUID primary keys with auto-generation
- Proper foreign key constraints with CASCADE/SET NULL
- CHECK constraints for enum-like fields
- JSONB support for flexible metadata
- Timestamp tracking (created_at, updated_at)
- Comprehensive comments for documentation

## Performance Considerations

- All indexes created after tables and data
- Partial indexes used for commonly filtered subsets
- GIN indexes for JSONB queries
- Composite indexes for multi-column queries
- Connection pooling recommended (set in application)

## Next Steps

1. Run migrations 001-008 to create schema
2. Optionally run 009 to seed test data
3. Implement Golang application layer
4. Set up connection pooling
5. Implement business logic for activity/event creation
6. Add monitoring for SLA breaches
7. Implement webhook receivers for live activities
