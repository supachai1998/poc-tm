# State Machine Package

Event-driven state machine implementation for managing activity and event state transitions in Golang.

## Overview

This package provides a robust state machine system for managing:
- **Event state transitions** (to_do → in_progress → done)
- **Activity state transitions** (pending → in_progress → completed/failed/cancelled)
- **Automatic progress calculation** based on weighted event completion
- **Cascading state changes** when events trigger activity transitions
- **SLA status tracking** (on_time → warning → breached)
- **Transaction-safe updates** with SERIALIZABLE isolation and row-level locking

## Architecture

### Components

1. **EventStateMachine** - Core event transition logic with cascading effects
2. **ActivityStateMachine** - Direct activity state transitions
3. **ProgressCalculator** - Weighted progress calculation from event completion
4. **SLACalculator** - SLA status computation and deadline tracking
5. **TransitionValidator** - State transition and business rule validation

## State Definitions

### Event States

```
to_do → in_progress → done
         ↓             ↓
         └─────────────┘ (can revert)
```

- `to_do`: Event not yet started
- `in_progress`: Event currently being worked on
- `done`: Event completed

### Activity States

```
pending → in_progress → completed
   ↓              ↓
   ↓              └────→ failed
   ↓
   └──────────────────→ cancelled
```

- `pending`: Activity not yet started
- `in_progress`: Activity currently in progress
- `completed`: Activity successfully completed
- `failed`: Activity failed
- `cancelled`: Activity cancelled before starting

### SLA States

- `on_time`: Within acceptable time window
- `warning`: Approaching deadline (>75% time elapsed)
- `breached`: Past deadline

## Usage

### 1. Event State Transitions

```go
import "github.com/supachai1998/poc-tm/internal/statemachine"

// Create event state machine
eventSM := statemachine.NewEventStateMachine(
    db,
    eventRepo,
    activityRepo,
    mappingRepo,
    eventPublisher,
)

// Transition event state
result, err := eventSM.TransitionEventState(
    ctx,
    "event-123",
    statemachine.EventInProgress,
    statemachine.TransitionMetadata{
        ChangedBy: "user-456",
        Timestamp: time.Now(),
        Notes:     "Starting work on event",
    },
)

if err != nil {
    // Handle error
}

// Check affected activities
for _, activityUpdate := range result.AffectedActivities {
    fmt.Printf("Activity %s: %.2f%% complete\n",
        activityUpdate.ActivityID,
        activityUpdate.NewProgress)

    if activityUpdate.StateChanged {
        fmt.Printf("  State changed: %s → %s\n",
            activityUpdate.PreviousStatus,
            activityUpdate.NewStatus)
    }
}
```

### 2. Activity State Transitions

```go
// Create activity state machine
activitySM := statemachine.NewActivityStateMachine(
    db,
    activityRepo,
    eventRepo,
    mappingRepo,
    eventPublisher,
)

// Start an activity
err := activitySM.StartActivity(
    ctx,
    "activity-789",
    statemachine.TransitionMetadata{
        ChangedBy: "user-456",
        Notes:     "Beginning activity work",
    },
)

// Complete an activity
err = activitySM.CompleteActivity(
    ctx,
    "activity-789",
    statemachine.TransitionMetadata{
        ChangedBy: "user-456",
        Notes:     "All work finished",
    },
)

// Fail an activity with reason
err = activitySM.FailActivity(
    ctx,
    "activity-789",
    "Equipment malfunction",
    statemachine.TransitionMetadata{
        ChangedBy: "user-456",
    },
)
```

### 3. Progress Calculation

```go
// Create progress calculator
progressCalc := statemachine.NewProgressCalculator(eventRepo, mappingRepo)

// Calculate progress
progress, stats, err := progressCalc.CalculateProgress(ctx, tx, "activity-789")

fmt.Printf("Progress: %.2f%%\n", progress)
fmt.Printf("Completed events: %d/%d\n", stats.CompletedCount, stats.TotalCount)
fmt.Printf("Weight completed: %.2f/%.2f\n", stats.CompletedWeight, stats.TotalWeight)

// Check if should auto-complete
shouldComplete, err := progressCalc.CheckAutoComplete(ctx, tx, "activity-789")
if shouldComplete {
    fmt.Println("Activity ready for auto-completion")
}

// Get detailed progress info
details, err := progressCalc.GetProgressDetails(ctx, tx, "activity-789")
for _, event := range details.EventBreakdown {
    fmt.Printf("Event %s: %.1f%% weight, status: %s\n",
        event.EventID,
        event.Weight * 100,
        event.Status)
}
```

### 4. SLA Calculation

```go
// Create SLA calculator
slaCalc := statemachine.NewSLACalculator()

// Calculate current SLA status
status := slaCalc.CalculateCurrentSLA(
    scheduledStart,
    slaDeadline,
    time.Now(),
)

// Get time remaining
minutesLeft := slaCalc.MinutesUntilBreach(slaDeadline, time.Now())
fmt.Printf("Minutes until breach: %d\n", minutesLeft)

// Get detailed metrics
metrics := slaCalc.GetSLAMetrics(
    scheduledStart,
    slaDeadline,
    time.Now(),
    nil, // actualEnd (nil if not completed)
)

fmt.Printf("SLA Status: %s\n", metrics.Status)
fmt.Printf("Time elapsed: %.1f%%\n", metrics.PercentTimeElapsed)
fmt.Printf("At risk: %v\n", metrics.IsAtRisk)
```

### 5. Batch Event Processing

```go
// Create batch processor
batchProcessor := statemachine.NewEventBatchProcessor(eventSM, 10) // 10 workers

// Prepare batch updates
updates := []statemachine.EventUpdateRequest{
    {
        EventID:  "event-1",
        ToStatus: statemachine.EventDone,
        Metadata: statemachine.TransitionMetadata{ChangedBy: "system"},
    },
    {
        EventID:  "event-2",
        ToStatus: statemachine.EventDone,
        Metadata: statemachine.TransitionMetadata{ChangedBy: "system"},
    },
}

// Process concurrently
result, err := batchProcessor.ProcessEventsConcurrently(ctx, updates)

fmt.Printf("Successful: %d, Failed: %d\n", result.SuccessCount, result.FailureCount)

// Handle failures
for _, failure := range result.Failed {
    fmt.Printf("Event %s failed: %s\n", failure.EventID, failure.Error)
}
```

### 6. Event Publishing

```go
// Create in-memory event publisher
publisher := statemachine.NewInMemoryEventPublisher()

// Subscribe to state changes
publisher.Subscribe(func(event statemachine.StateChangeEvent) {
    switch event.Type {
    case "event_state_change":
        fmt.Printf("Event %s: %s → %s\n",
            event.EntityID,
            event.FromStatus,
            event.ToStatus)
    case "activity_state_change":
        fmt.Printf("Activity %s: %s → %s\n",
            event.EntityID,
            event.FromStatus,
            event.ToStatus)
    case "progress_update":
        fmt.Printf("Activity %s progress: %.2f%%\n",
            event.EntityID,
            *event.Progress)
    }
})

// Use publisher with state machines
eventSM := statemachine.NewEventStateMachine(
    db,
    eventRepo,
    activityRepo,
    mappingRepo,
    publisher, // Events will be published automatically
)
```

## Transaction Guarantees

### ACID Compliance

All state transitions use database transactions with:

- **Atomicity**: All changes commit or rollback together
- **Consistency**: Validates state transitions and business rules
- **Isolation**: SERIALIZABLE isolation level prevents conflicts
- **Durability**: Changes persisted after commit

### Row-Level Locking

```go
// EventStateMachine uses SELECT FOR UPDATE
event, err := esm.eventRepo.GetForUpdate(ctx, tx, eventID)

// Prevents concurrent modifications to the same entity
```

### Cascading Updates

When an event transitions:
1. Event state updated
2. Event history recorded
3. All affected activities locked (SELECT FOR UPDATE)
4. Progress recalculated for each activity
5. Activity states updated if needed
6. Activity history recorded
7. Transaction committed
8. Events published to subscribers

## Business Rules

### Event Transition Rules

- **Starting**: Cannot start events created >5 minutes ago (configurable grace period)
- **Completing**: Must be in `in_progress` and have `started_at` timestamp
- **Reopening**: Can reopen `done` events to `to_do` if allowed by metadata

### Activity Transition Rules

- **Starting**: Must be in `pending` state
- **Completing**: Must be in `in_progress`, have 100% progress, and all required events done
- **Failing**: Must be in `in_progress` and provide failure reason
- **Cancelling**: Must be in `pending` and provide cancellation reason

### Progress Calculation

- Progress = (sum of completed event weights / total weights) × 100
- Events only count toward progress when status = `done`
- Weights should sum to 1.0 (validated with 0.1% tolerance)
- Activity auto-completes when: progress ≥ 100% AND all required events done

### SLA Calculation

- **On Time**: <75% of time elapsed (configurable threshold)
- **Warning**: ≥75% of time elapsed but not past deadline
- **Breached**: Past deadline
- Final SLA determined by actual completion time vs deadline

## Error Handling

### Error Types

```go
// Invalid state transition
type InvalidTransitionError struct {
    From string
    To   string
    Type string // "activity" or "event"
}

// Business rule violation
type BusinessRuleViolationError struct {
    Rule    string
    Message string
}

// Concurrent update conflict
type ConcurrentUpdateError struct {
    EntityType string
    EntityID   string
    Message    string
}

// Weight validation error
type WeightValidationError struct {
    ActivityID  string
    TotalWeight float64
    Expected    float64
}
```

### Error Handling Example

```go
result, err := eventSM.TransitionEventState(ctx, eventID, toStatus, metadata)
if err != nil {
    switch e := err.(type) {
    case *statemachine.InvalidTransitionError:
        // Handle invalid transition
        log.Printf("Cannot transition from %s to %s", e.From, e.To)
    case *statemachine.BusinessRuleViolationError:
        // Handle business rule violation
        log.Printf("Rule %s violated: %s", e.Rule, e.Message)
    case *statemachine.ConcurrentUpdateError:
        // Handle concurrent update (retry logic)
        log.Printf("Concurrent update detected, retrying...")
    default:
        // Handle other errors
        log.Printf("Unexpected error: %v", err)
    }
}
```

## Testing

### Unit Test Example

```go
func TestEventCompletionUpdatesActivityProgress(t *testing.T) {
    ctx := context.Background()
    db := setupTestDB(t)
    defer db.Close()

    // Setup
    eventRepo := repository.NewEventRepository(db)
    activityRepo := repository.NewActivityRepository(db)
    mappingRepo := repository.NewMappingRepository(db)
    publisher := statemachine.NewInMemoryEventPublisher()

    eventSM := statemachine.NewEventStateMachine(
        db, eventRepo, activityRepo, mappingRepo, publisher,
    )

    // Create test data
    activity := createTestActivity(t, db, "pending")
    events := createTestEventsWithWeights(t, db, []float64{0.3, 0.3, 0.4})
    mapEventsToActivity(t, db, activity.ID, events)

    // Complete first event (30% weight)
    result, err := eventSM.TransitionEventState(
        ctx,
        events[0].ID,
        statemachine.EventDone,
        statemachine.TransitionMetadata{
            ChangedBy: "test_user",
            Timestamp: time.Now(),
        },
    )

    require.NoError(t, err)
    assert.Len(t, result.AffectedActivities, 1)
    assert.InDelta(t, 30.0, result.AffectedActivities[0].NewProgress, 0.01)

    // Complete remaining events - should complete activity
    result, err = eventSM.TransitionEventState(ctx, events[1].ID, statemachine.EventDone, ...)
    result, err = eventSM.TransitionEventState(ctx, events[2].ID, statemachine.EventDone, ...)

    require.NoError(t, err)
    assert.Equal(t, 100.0, result.AffectedActivities[0].NewProgress)
    assert.Equal(t, statemachine.ActivityCompleted, result.AffectedActivities[0].NewStatus)
}
```

## Repository Interface Requirements

Implement these interfaces in your repository layer:

```go
type EventRepository interface {
    GetByID(ctx context.Context, tx *sql.Tx, eventID string) (*Event, error)
    GetForUpdate(ctx context.Context, tx *sql.Tx, eventID string) (*Event, error)
    Update(ctx context.Context, tx *sql.Tx, eventID string, update EventUpdate) error
    CreateHistory(ctx context.Context, tx *sql.Tx, history EventHistory) error
}

type ActivityRepository interface {
    GetByID(ctx context.Context, tx *sql.Tx, activityID string) (*Activity, error)
    GetForUpdate(ctx context.Context, tx *sql.Tx, activityID string) (*Activity, error)
    Update(ctx context.Context, tx *sql.Tx, activityID string, update ActivityUpdate) error
    CreateHistory(ctx context.Context, tx *sql.Tx, history ActivityHistory) error
}

type ActivityEventMappingRepository interface {
    GetByActivityID(ctx context.Context, tx *sql.Tx, activityID string) ([]ActivityEventMapping, error)
    GetByEventID(ctx context.Context, tx *sql.Tx, eventID string) ([]ActivityEventMapping, error)
}
```

## Files

- `types.go` - State definitions, transition rules, and data structures
- `validators.go` - Transition validation and business rule enforcement
- `sla_calculator.go` - SLA status calculation and deadline tracking
- `progress_calculator.go` - Weighted progress computation
- `event_state_machine.go` - Event transition logic with cascading effects
- `activity_state_machine.go` - Direct activity state transitions

## License

Copyright (c) 2025
