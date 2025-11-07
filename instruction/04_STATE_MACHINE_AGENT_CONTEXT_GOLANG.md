# State Machine Agent Context (Golang + Event-Driven)

## Role & Responsibility
You are responsible for implementing the event-driven state machine that manages both activity and event state transitions, calculates progress based on event completion, and maintains the many-to-many relationships between activities and events.

## Architecture Overview

### State Definitions

```go
package domain

// ActivityStatus represents the state of an activity
type ActivityStatus string

const (
    ActivityPending    ActivityStatus = "pending"
    ActivityInProgress ActivityStatus = "in_progress"
    ActivityCompleted  ActivityStatus = "completed"
    ActivityFailed     ActivityStatus = "failed"
    ActivityCancelled  ActivityStatus = "cancelled"
)

// EventStatus represents the state of an event
type EventStatus string

const (
    EventToDo       EventStatus = "to_do"
    EventInProgress EventStatus = "in_progress"
    EventDone       EventStatus = "done"
)

// SLAStatus represents the SLA state
type SLAStatus string

const (
    SLAOnTime  SLAStatus = "on_time"
    SLAWarning SLAStatus = "warning"
    SLABreached SLAStatus = "breached"
)
```

### State Transition Rules

```go
// Valid activity transitions
var ActivityTransitions = map[ActivityStatus][]ActivityStatus{
    ActivityPending: {
        ActivityInProgress,
        ActivityCancelled,
    },
    ActivityInProgress: {
        ActivityCompleted,
        ActivityFailed,
    },
    ActivityCompleted:  {}, // Terminal state
    ActivityFailed:     {}, // Terminal state
    ActivityCancelled:  {}, // Terminal state
}

// Valid event transitions
var EventTransitions = map[EventStatus][]EventStatus{
    EventToDo: {
        EventInProgress,
    },
    EventInProgress: {
        EventDone,
        EventToDo, // Allow reverting to to_do
    },
    EventDone: {
        EventToDo, // Allow re-opening if needed
    },
}
```

## Core State Machine Implementation

### 1. Event State Machine

```go
package statemachine

import (
    "context"
    "database/sql"
    "fmt"
    "time"
)

type EventStateMachine struct {
    db               *sql.DB
    eventRepo        repository.EventRepository
    activityRepo     repository.ActivityRepository
    mappingRepo      repository.ActivityEventMappingRepository
    progressCalc     *service.ProgressCalculator
    eventPublisher   EventPublisher
}

// TransitionEventState handles event state transitions and cascading effects
func (esm *EventStateMachine) TransitionEventState(
    ctx context.Context,
    eventID string,
    toStatus EventStatus,
    metadata TransitionMetadata,
) (*EventTransitionResult, error) {
    
    // Use transaction for atomic operations
    tx, err := esm.db.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelSerializable,
    })
    if err != nil {
        return nil, fmt.Errorf("begin transaction: %w", err)
    }
    defer tx.Rollback()
    
    // 1. Lock and load event
    event, err := esm.eventRepo.GetForUpdate(ctx, tx, eventID)
    if err != nil {
        return nil, fmt.Errorf("get event for update: %w", err)
    }
    
    // 2. Validate transition
    if err := esm.validateEventTransition(event.Status, toStatus); err != nil {
        return nil, err
    }
    
    // 3. Update event state
    updates := EventUpdate{
        Status:    toStatus,
        UpdatedAt: time.Now(),
    }
    
    // Set timestamps based on transition
    switch toStatus {
    case EventInProgress:
        updates.StartedAt = &metadata.Timestamp
    case EventDone:
        updates.CompletedAt = &metadata.Timestamp
    }
    
    if err := esm.eventRepo.Update(ctx, tx, eventID, updates); err != nil {
        return nil, fmt.Errorf("update event: %w", err)
    }
    
    // 4. Record event history
    if err := esm.recordEventHistory(ctx, tx, event, toStatus, metadata); err != nil {
        return nil, fmt.Errorf("record event history: %w", err)
    }
    
    // 5. Find affected activities
    affectedActivities, err := esm.findAffectedActivities(ctx, tx, eventID)
    if err != nil {
        return nil, fmt.Errorf("find affected activities: %w", err)
    }
    
    // 6. Update activity progress and potentially their states
    activityUpdates := make([]ActivityUpdate, 0, len(affectedActivities))
    for _, activity := range affectedActivities {
        update, err := esm.processActivityUpdate(ctx, tx, activity, event, toStatus)
        if err != nil {
            return nil, fmt.Errorf("process activity %s: %w", activity.ID, err)
        }
        if update != nil {
            activityUpdates = append(activityUpdates, *update)
        }
    }
    
    // 7. Commit transaction
    if err := tx.Commit(); err != nil {
        return nil, fmt.Errorf("commit transaction: %w", err)
    }
    
    // 8. Publish events (after commit)
    esm.publishEventStateChange(eventID, event.Status, toStatus)
    
    return &EventTransitionResult{
        Event:              event,
        AffectedActivities: activityUpdates,
    }, nil
}

func (esm *EventStateMachine) processActivityUpdate(
    ctx context.Context,
    tx *sql.Tx,
    activity Activity,
    triggerEvent Event,
    eventNewStatus EventStatus,
) (*ActivityUpdate, error) {
    
    // Get all events mapped to this activity
    mappings, err := esm.mappingRepo.GetByActivityID(ctx, tx, activity.ID)
    if err != nil {
        return nil, err
    }
    
    // Calculate new progress
    progress, stats := esm.calculateProgress(ctx, tx, mappings)
    
    // Determine if activity state should change
    var newActivityStatus *ActivityStatus
    
    // Check if this event starts the activity
    if activity.Status == ActivityPending && eventNewStatus == EventInProgress {
        for _, m := range mappings {
            if m.EventID == triggerEvent.ID && m.ContributesToStart {
                status := ActivityInProgress
                newActivityStatus = &status
                break
            }
        }
    }
    
    // Check if activity should complete
    if activity.Status == ActivityInProgress && progress >= 100.0 {
        // Check if all required events are done
        allRequiredDone := true
        for _, m := range mappings {
            if m.IsRequired {
                event, _ := esm.eventRepo.GetByID(ctx, tx, m.EventID)
                if event.Status != EventDone {
                    allRequiredDone = false
                    break
                }
            }
        }
        
        if allRequiredDone {
            status := ActivityCompleted
            newActivityStatus = &status
        }
    }
    
    // Update activity
    update := ActivityUpdate{
        ProgressPercentage:   progress,
        CompletedEventsCount: stats.CompletedCount,
        UpdatedAt:           time.Now(),
    }
    
    if newActivityStatus != nil {
        update.Status = newActivityStatus
        update.TriggerEventID = &triggerEvent.ID
    }
    
    if err := esm.activityRepo.Update(ctx, tx, activity.ID, update); err != nil {
        return nil, err
    }
    
    // Record activity history if state changed
    if newActivityStatus != nil {
        if err := esm.recordActivityHistory(ctx, tx, activity, *newActivityStatus, triggerEvent.ID); err != nil {
            return nil, err
        }
    }
    
    return &update, nil
}
```

### 2. Progress Calculator

```go
type ProgressStats struct {
    TotalWeight     float64
    CompletedWeight float64
    TotalCount      int
    CompletedCount  int
    Progress        float64
}

func (esm *EventStateMachine) calculateProgress(
    ctx context.Context,
    tx *sql.Tx,
    mappings []ActivityEventMapping,
) (float64, ProgressStats) {
    
    stats := ProgressStats{}
    
    for _, mapping := range mappings {
        event, err := esm.eventRepo.GetByID(ctx, tx, mapping.EventID)
        if err != nil {
            continue
        }
        
        stats.TotalWeight += mapping.Weight
        stats.TotalCount++
        
        if event.Status == EventDone {
            stats.CompletedWeight += mapping.Weight
            stats.CompletedCount++
        }
    }
    
    if stats.TotalWeight > 0 {
        stats.Progress = (stats.CompletedWeight / stats.TotalWeight) * 100
    }
    
    return stats.Progress, stats
}
```

### 3. Activity State Machine

```go
type ActivityStateMachine struct {
    db              *sql.DB
    activityRepo    repository.ActivityRepository
    eventRepo       repository.EventRepository
    slaCalculator   *SLACalculator
}

// ForceActivityTransition allows direct activity state changes (for edge cases)
func (asm *ActivityStateMachine) ForceActivityTransition(
    ctx context.Context,
    activityID string,
    toStatus ActivityStatus,
    reason string,
) error {
    
    tx, err := asm.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Load and validate
    activity, err := asm.activityRepo.GetForUpdate(ctx, tx, activityID)
    if err != nil {
        return err
    }
    
    if err := asm.validateActivityTransition(activity.Status, toStatus); err != nil {
        return err
    }
    
    // Update activity
    update := ActivityUpdate{
        Status:    &toStatus,
        UpdatedAt: time.Now(),
    }
    
    // Handle terminal states
    if toStatus == ActivityCompleted || toStatus == ActivityFailed {
        now := time.Now()
        update.ActualEnd = &now
        
        // Calculate final SLA status
        slaStatus := asm.slaCalculator.CalculateFinalSLA(activity.SLADeadline, now)
        update.SLAStatus = &slaStatus
    }
    
    if err := asm.activityRepo.Update(ctx, tx, activityID, update); err != nil {
        return err
    }
    
    // Record history with reason
    history := ActivityHistory{
        ActivityID: activityID,
        FromStatus: string(activity.Status),
        ToStatus:   string(toStatus),
        ChangedBy:  "system",
        Notes:      fmt.Sprintf("Forced transition: %s", reason),
        Metadata: map[string]interface{}{
            "force_reason": reason,
        },
    }
    
    if err := asm.activityRepo.CreateHistory(ctx, tx, history); err != nil {
        return err
    }
    
    return tx.Commit()
}
```

### 4. SLA Calculator

```go
type SLACalculator struct {
    warningThresholdPercent float64 // Default 0.75 (75%)
}

func NewSLACalculator() *SLACalculator {
    return &SLACalculator{
        warningThresholdPercent: 0.75,
    }
}

func (sc *SLACalculator) CalculateCurrentSLA(
    scheduledStart time.Time,
    slaDeadline time.Time,
    currentTime time.Time,
) SLAStatus {
    
    if currentTime.After(slaDeadline) || currentTime.Equal(slaDeadline) {
        return SLABreached
    }
    
    totalDuration := slaDeadline.Sub(scheduledStart)
    elapsedDuration := currentTime.Sub(scheduledStart)
    
    if elapsedDuration < 0 {
        // Not started yet
        return SLAOnTime
    }
    
    percentComplete := float64(elapsedDuration) / float64(totalDuration)
    
    if percentComplete >= sc.warningThresholdPercent {
        return SLAWarning
    }
    
    return SLAOnTime
}

func (sc *SLACalculator) CalculateFinalSLA(slaDeadline time.Time, actualEnd time.Time) SLAStatus {
    if actualEnd.After(slaDeadline) {
        return SLABreached
    }
    return SLAOnTime
}

func (sc *SLACalculator) MinutesUntilBreach(slaDeadline time.Time, currentTime time.Time) int {
    duration := slaDeadline.Sub(currentTime)
    if duration < 0 {
        return 0
    }
    return int(duration.Minutes())
}
```

### 5. Validation Rules

```go
type TransitionValidator struct{}

func (tv *TransitionValidator) ValidateEventTransition(from, to EventStatus) error {
    allowedTransitions, exists := EventTransitions[from]
    if !exists {
        return fmt.Errorf("invalid source status: %s", from)
    }
    
    for _, allowed := range allowedTransitions {
        if allowed == to {
            return nil
        }
    }
    
    return &InvalidTransitionError{
        From: string(from),
        To:   string(to),
        Type: "event",
    }
}

func (tv *TransitionValidator) ValidateActivityTransition(from, to ActivityStatus) error {
    allowedTransitions, exists := ActivityTransitions[from]
    if !exists {
        return fmt.Errorf("invalid source status: %s", from)
    }
    
    for _, allowed := range allowedTransitions {
        if allowed == to {
            return nil
        }
    }
    
    return &InvalidTransitionError{
        From: string(from),
        To:   string(to),
        Type: "activity",
    }
}

// Business validation rules
func (tv *TransitionValidator) ValidateEventStart(event Event) error {
    // Cannot start event in the past (with 5-minute grace)
    graceTime := time.Now().Add(-5 * time.Minute)
    if event.CreatedAt.Before(graceTime) {
        return fmt.Errorf("cannot start event created more than 5 minutes ago")
    }
    
    return nil
}

func (tv *TransitionValidator) ValidateEventComplete(event Event) error {
    if event.StartedAt == nil {
        return fmt.Errorf("cannot complete event that was never started")
    }
    
    // Validate minimum duration if specified
    if metadata, ok := event.Metadata["minimum_duration_minutes"].(float64); ok {
        duration := time.Since(*event.StartedAt).Minutes()
        if duration < metadata {
            return fmt.Errorf("event requires minimum %v minutes", metadata)
        }
    }
    
    return nil
}
```

## Concurrent Event Processing

```go
type EventBatchProcessor struct {
    stateMachine *EventStateMachine
    maxWorkers   int
}

func (ebp *EventBatchProcessor) ProcessEventsConcurrently(
    ctx context.Context,
    eventUpdates []EventUpdateRequest,
) (*BatchProcessResult, error) {
    
    results := &BatchProcessResult{
        Successful: make([]EventTransitionResult, 0),
        Failed:     make([]BatchError, 0),
    }
    
    // Use semaphore to limit concurrent workers
    sem := make(chan struct{}, ebp.maxWorkers)
    var wg sync.WaitGroup
    var mu sync.Mutex
    
    for _, update := range eventUpdates {
        wg.Add(1)
        go func(u EventUpdateRequest) {
            defer wg.Done()
            
            sem <- struct{}{}
            defer func() { <-sem }()
            
            result, err := ebp.stateMachine.TransitionEventState(
                ctx,
                u.EventID,
                u.ToStatus,
                u.Metadata,
            )
            
            mu.Lock()
            defer mu.Unlock()
            
            if err != nil {
                results.Failed = append(results.Failed, BatchError{
                    EventID: u.EventID,
                    Error:   err.Error(),
                })
            } else {
                results.Successful = append(results.Successful, *result)
            }
        }(update)
    }
    
    wg.Wait()
    
    results.SuccessCount = len(results.Successful)
    results.FailureCount = len(results.Failed)
    
    return results, nil
}
```

## Event Publishing (for future extensions)

```go
type EventPublisher interface {
    PublishEventStateChange(eventID string, fromStatus, toStatus string)
    PublishActivityStateChange(activityID string, fromStatus, toStatus string)
    PublishProgressUpdate(activityID string, progress float64)
}

// Simple in-memory implementation for MVP
type InMemoryEventPublisher struct {
    subscribers []func(event StateChangeEvent)
}

type StateChangeEvent struct {
    Type       string    `json:"type"` // "event_state_change", "activity_state_change"
    EntityID   string    `json:"entity_id"`
    FromStatus string    `json:"from_status"`
    ToStatus   string    `json:"to_status"`
    Timestamp  time.Time `json:"timestamp"`
}
```

## Error Handling

```go
type InvalidTransitionError struct {
    From string
    To   string
    Type string // "activity" or "event"
}

func (e *InvalidTransitionError) Error() string {
    return fmt.Sprintf("invalid %s transition from %s to %s", e.Type, e.From, e.To)
}

type ConcurrentUpdateError struct {
    EntityType string
    EntityID   string
}

func (e *ConcurrentUpdateError) Error() string {
    return fmt.Sprintf("concurrent update detected for %s %s", e.EntityType, e.EntityID)
}
```

## Testing

```go
func TestEventCompletionUpdatesActivityProgress(t *testing.T) {
    // Setup
    ctx := context.Background()
    db := setupTestDB(t)
    sm := NewEventStateMachine(db)
    
    // Create activity with 3 events (weights: 0.3, 0.3, 0.4)
    activity := createTestActivity(t, db, "pending")
    events := createTestEventsWithWeights(t, db, []float64{0.3, 0.3, 0.4})
    mapEventsToActivity(t, db, activity.ID, events)
    
    // Complete first event (30% weight)
    result, err := sm.TransitionEventState(ctx, events[0].ID, EventDone, TransitionMetadata{
        ChangedBy: "test_user",
        Timestamp: time.Now(),
    })
    
    require.NoError(t, err)
    assert.Len(t, result.AffectedActivities, 1)
    assert.Equal(t, 30.0, result.AffectedActivities[0].ProgressPercentage)
    
    // Complete second event (total 60% weight)
    result, err = sm.TransitionEventState(ctx, events[1].ID, EventDone, TransitionMetadata{
        ChangedBy: "test_user",
        Timestamp: time.Now(),
    })
    
    require.NoError(t, err)
    assert.Equal(t, 60.0, result.AffectedActivities[0].ProgressPercentage)
    
    // Complete final event - should complete activity
    result, err = sm.TransitionEventState(ctx, events[2].ID, EventDone, TransitionMetadata{
        ChangedBy: "test_user",
        Timestamp: time.Now(),
    })
    
    require.NoError(t, err)
    assert.Equal(t, 100.0, result.AffectedActivities[0].ProgressPercentage)
    assert.Equal(t, ActivityCompleted, *result.AffectedActivities[0].Status)
}
```
