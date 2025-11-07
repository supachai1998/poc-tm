# Migration Guide: Original → Event-Driven Architecture

## 🔄 Architecture Comparison

### Original Design
- **Focus**: Time-based activity tracking
- **Progress**: Based on time elapsed
- **State**: Simple activity lifecycle
- **Language**: TypeScript/Node.js

### New Event-Driven Design
- **Focus**: Action-based tracking (scan, move, check)
- **Progress**: Based on event completion
- **State**: Dual state machines (Activities + Events)
- **Language**: Golang

## 📋 Migration Steps

### Step 1: Database Migration

```sql
-- Add new tables (keep existing ones during migration)
CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_name VARCHAR(255) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) DEFAULT 'to_do',
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    performer VARCHAR(255),
    location VARCHAR(255),
    quantity INT,
    metadata JSONB DEFAULT '{}',
    source_type VARCHAR(50),
    source_id VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE activity_event_mapping (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    activity_id UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    is_required BOOLEAN DEFAULT true,
    weight DECIMAL(5,2) DEFAULT 1.00,
    sequence_order INT,
    contributes_to_start BOOLEAN DEFAULT false,
    contributes_to_complete BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(activity_id, event_id)
);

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

-- Modify activities table
ALTER TABLE activities 
ADD COLUMN total_events_count INT DEFAULT 0,
ADD COLUMN completed_events_count INT DEFAULT 0,
ADD COLUMN progress_percentage DECIMAL(5,2) DEFAULT 0.00;

-- Add trigger_event_id to activity_history
ALTER TABLE activity_history
ADD COLUMN trigger_event_id UUID REFERENCES events(id);
```

### Step 2: Data Migration Strategy

```go
// Migration script to convert existing activities to event-based
func MigrateActivitiesToEventBased(db *sql.DB) error {
    // 1. Get all existing activities
    activities, err := getExistingActivities(db)
    if err != nil {
        return err
    }
    
    for _, activity := range activities {
        // 2. Create default events based on activity type
        events := createDefaultEventsForActivity(activity)
        
        // 3. Insert events
        for _, event := range events {
            eventID, err := insertEvent(db, event)
            if err != nil {
                return err
            }
            
            // 4. Create mapping
            err = createActivityEventMapping(db, activity.ID, eventID, event.Weight)
            if err != nil {
                return err
            }
        }
        
        // 5. Update activity progress
        progress := calculateInitialProgress(activity)
        err = updateActivityProgress(db, activity.ID, progress)
        if err != nil {
            return err
        }
    }
    
    return nil
}

// Default event templates for migration
func createDefaultEventsForActivity(activity Activity) []EventTemplate {
    switch activity.ActivityType {
    case "receiving":
        return []EventTemplate{
            {Name: "Scan goods", Type: "scan", Weight: 0.3},
            {Name: "Verify quantity", Type: "check", Weight: 0.3},
            {Name: "Store in location", Type: "move", Weight: 0.4},
        }
    case "picking":
        return []EventTemplate{
            {Name: "Scan location", Type: "scan", Weight: 0.2},
            {Name: "Pick items", Type: "pick", Weight: 0.6},
            {Name: "Confirm completion", Type: "confirm", Weight: 0.2},
        }
    default:
        // Generic single event for unknown types
        return []EventTemplate{
            {Name: "Complete " + activity.ActivityName, Type: "generic", Weight: 1.0},
        }
    }
}
```

### Step 3: API Migration Path

#### Phase 1: Dual API Support (2-4 weeks)
```yaml
Old Endpoints (Keep Working):
  POST /api/v1/activities/{id}/start
  POST /api/v1/activities/{id}/complete
  
New Endpoints (Add):
  POST /api/v1/events/{id}/start
  POST /api/v1/events/{id}/complete
  GET  /api/v1/activities/{id}/events
  
Bridge Logic:
  - Old endpoints create/update events behind the scenes
  - Both APIs update the same activities
```

#### Phase 2: Client Migration (2-4 weeks)
```go
// Adapter pattern for gradual migration
type ActivityAdapter struct {
    oldService ActivityService
    newService EventService
}

func (a *ActivityAdapter) StartActivity(activityID string) error {
    // Get first event that contributes to start
    events, err := a.newService.GetActivityEvents(activityID)
    if err != nil {
        return err
    }
    
    for _, event := range events {
        if event.ContributesToStart {
            return a.newService.StartEvent(event.ID)
        }
    }
    
    // Fallback to old behavior
    return a.oldService.StartActivity(activityID)
}
```

### Step 4: Code Structure Migration

```bash
# From TypeScript structure:
src/
  api/
    routes/
      activities.ts
  services/
    activityService.ts
  models/
    activity.ts

# To Golang structure:
internal/
  api/
    handlers/
      activities.go
      events.go         # NEW
  domain/
    activity.go
    event.go           # NEW
    mapping.go         # NEW
  service/
    activity_service.go
    event_service.go   # NEW
    progress_calc.go   # NEW
  repository/
    postgres/
      activity_repo.go
      event_repo.go    # NEW
```

## 🔧 Rollback Plan

### Database Rollback
```sql
-- Save current state before migration
CREATE TABLE activities_backup AS SELECT * FROM activities;
CREATE TABLE activity_history_backup AS SELECT * FROM activity_history;

-- Rollback script
DROP TABLE IF EXISTS event_history CASCADE;
DROP TABLE IF EXISTS activity_event_mapping CASCADE;
DROP TABLE IF EXISTS events CASCADE;

ALTER TABLE activities 
DROP COLUMN total_events_count,
DROP COLUMN completed_events_count,
DROP COLUMN progress_percentage;

ALTER TABLE activity_history
DROP COLUMN trigger_event_id;
```

### API Rollback
- Keep old endpoints active during migration
- Use feature flags to toggle between old/new behavior
- Monitor error rates and rollback if needed

## 📊 Migration Metrics

Track these metrics during migration:

1. **Performance**
   - API response times (should stay < 200ms)
   - Database query performance
   - Event processing throughput

2. **Data Integrity**
   - Activity count matches
   - Progress calculation accuracy
   - State consistency

3. **User Experience**
   - Error rates
   - Completion rates
   - User feedback

## 🚦 Go/No-Go Checklist

Before switching to event-driven:

- [ ] All existing activities migrated with events
- [ ] Progress calculations verified accurate
- [ ] Integration tests passing
- [ ] Performance benchmarks met
- [ ] Rollback tested and documented
- [ ] Team trained on new architecture
- [ ] Monitoring dashboards updated

## 💡 Tips for Smooth Migration

1. **Start Small**: Migrate one activity type first (e.g., receiving)
2. **Parallel Run**: Run both systems for 1-2 weeks
3. **Monitor Closely**: Set up alerts for discrepancies
4. **Communicate**: Keep users informed about changes
5. **Document**: Update all documentation and training materials

## 🎯 Expected Benefits Post-Migration

1. **Better Tracking**: Know exactly what actions were completed
2. **Flexible Workflows**: Easy to add/remove events
3. **Accurate Progress**: Based on actual work, not time
4. **Audit Trail**: Complete history of all actions
5. **Scalability**: Handle more complex workflows

This migration will position the system for future growth while maintaining stability!
