package statemachine

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/supachai1998/poc-tm/internal/domain"
	"github.com/supachai1998/poc-tm/internal/repository/postgres"
)

// TransitionMetadata contains metadata for state transitions
type TransitionMetadata struct {
	ChangedBy string
	Timestamp time.Time
	Notes     string
	Metadata  domain.Metadata
}

// EventStateMachine manages event state transitions
type EventStateMachine struct {
	pool         *pgxpool.Pool
	eventRepo    *postgres.EventRepository
	activityRepo *postgres.ActivityRepository
	mappingRepo  *postgres.MappingRepository
	validator    *TransitionValidator
}

// NewEventStateMachine creates a new event state machine
func NewEventStateMachine(
	pool *pgxpool.Pool,
	eventRepo *postgres.EventRepository,
	activityRepo *postgres.ActivityRepository,
	mappingRepo *postgres.MappingRepository,
) *EventStateMachine {
	return &EventStateMachine{
		pool:         pool,
		eventRepo:    eventRepo,
		activityRepo: activityRepo,
		mappingRepo:  mappingRepo,
		validator:    NewTransitionValidator(),
	}
}

// TransitionEventState handles event state transitions and cascading effects
func (esm *EventStateMachine) TransitionEventState(
	ctx context.Context,
	eventID string,
	toStatus domain.EventStatus,
	metadata TransitionMetadata,
) (*domain.EventTransitionResult, error) {
	// Use transaction for atomic operations
	tx, err := esm.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Lock and load event
	event, err := esm.eventRepo.GetForUpdate(ctx, tx, eventID)
	if err != nil {
		return nil, fmt.Errorf("get event for update: %w", err)
	}

	// 2. Validate transition
	if err := esm.validator.ValidateEventTransition(event.Status, toStatus); err != nil {
		return nil, err
	}

	// 3. Update event state
	updates := domain.EventUpdate{
		Status:    toStatus,
		UpdatedAt: time.Now(),
	}

	// Set timestamps based on transition
	switch toStatus {
	case domain.EventInProgress:
		updates.StartedAt = &metadata.Timestamp
		updates.Performer = &metadata.ChangedBy
	case domain.EventDone:
		updates.CompletedAt = &metadata.Timestamp
		updates.Performer = &metadata.ChangedBy
	}

	if err := esm.eventRepo.Update(ctx, tx, eventID, updates); err != nil {
		return nil, fmt.Errorf("update event: %w", err)
	}

	// 4. Record event history
	if err := esm.recordEventHistory(ctx, tx, event, toStatus, metadata); err != nil {
		return nil, fmt.Errorf("record event history: %w", err)
	}

	// 5. Find affected activities
	mappings, err := esm.mappingRepo.GetByEventID(ctx, tx, eventID)
	if err != nil {
		return nil, fmt.Errorf("find affected activities: %w", err)
	}

	// 6. Update activity progress and potentially their states
	activityUpdates := make([]domain.ActivityUpdate, 0, len(mappings))
	for _, mapping := range mappings {
		activity, err := esm.activityRepo.GetForUpdate(ctx, tx, mapping.ActivityID)
		if err != nil {
			continue
		}

		update, err := esm.processActivityUpdate(ctx, tx, activity, event, toStatus, mapping)
		if err != nil {
			return nil, fmt.Errorf("process activity %s: %w", activity.ID, err)
		}
		if update != nil {
			activityUpdates = append(activityUpdates, *update)
		}
	}

	// 7. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	// Update event with new status for return
	event.Status = toStatus

	return &domain.EventTransitionResult{
		Event:              event,
		AffectedActivities: activityUpdates,
	}, nil
}

func (esm *EventStateMachine) processActivityUpdate(
	ctx context.Context,
	tx pgx.Tx,
	activity *domain.Activity,
	triggerEvent *domain.Event,
	eventNewStatus domain.EventStatus,
	triggerMapping domain.ActivityEventMapping,
) (*domain.ActivityUpdate, error) {
	// Get all events mapped to this activity
	mappings, err := esm.mappingRepo.GetByActivityID(ctx, tx, activity.ID)
	if err != nil {
		return nil, err
	}

	// Calculate new progress
	progress, stats := esm.calculateProgress(ctx, tx, mappings)

	// Determine if activity state should change
	var newActivityStatus *domain.ActivityStatus

	// Check if this event starts the activity
	if activity.Status == domain.ActivityPending && eventNewStatus == domain.EventInProgress {
		if triggerMapping.ContributesToStart {
			status := domain.ActivityInProgress
			newActivityStatus = &status
		}
	}

	// Check if activity should complete
	if activity.Status == domain.ActivityInProgress && progress >= 100.0 {
		// Check if all required events are done
		allRequiredDone := true
		for _, m := range mappings {
			if m.IsRequired {
				event, _ := esm.eventRepo.GetByID(ctx, m.EventID)
				if event == nil || event.Status != domain.EventDone {
					allRequiredDone = false
					break
				}
			}
		}

		if allRequiredDone {
			status := domain.ActivityCompleted
			newActivityStatus = &status
		}
	}

	// Update activity
	update := domain.ActivityUpdate{
		ProgressPercentage:   progress,
		CompletedEventsCount: stats.CompletedCount,
		UpdatedAt:            time.Now(),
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
		history := domain.ActivityHistory{
			ActivityID:     activity.ID,
			ChangedBy:      "system",
			FromStatus:     string(activity.Status),
			ToStatus:       string(*newActivityStatus),
			TriggerEventID: &triggerEvent.ID,
			Notes:          fmt.Sprintf("Triggered by event: %s", triggerEvent.EventName),
		}
		if err := esm.activityRepo.CreateHistory(ctx, tx, history); err != nil {
			return nil, err
		}
	}

	return &update, nil
}

type ProgressStats struct {
	TotalWeight     float64
	CompletedWeight float64
	TotalCount      int
	CompletedCount  int
	Progress        float64
}

func (esm *EventStateMachine) calculateProgress(
	ctx context.Context,
	tx pgx.Tx,
	mappings []domain.ActivityEventMapping,
) (float64, ProgressStats) {
	stats := ProgressStats{}

	eventIDs := make([]string, len(mappings))
	for i, m := range mappings {
		eventIDs[i] = m.EventID
	}

	// Get all events
	events, _ := esm.eventRepo.GetByIDs(ctx, tx, eventIDs)

	for _, mapping := range mappings {
		event, ok := events[mapping.EventID]
		if !ok {
			continue
		}

		stats.TotalWeight += mapping.Weight
		stats.TotalCount++

		if event.Status == domain.EventDone {
			stats.CompletedWeight += mapping.Weight
			stats.CompletedCount++
		}
	}

	if stats.TotalWeight > 0 {
		stats.Progress = (stats.CompletedWeight / stats.TotalWeight) * 100
	}

	return stats.Progress, stats
}

func (esm *EventStateMachine) recordEventHistory(
	ctx context.Context,
	tx pgx.Tx,
	event *domain.Event,
	toStatus domain.EventStatus,
	metadata TransitionMetadata,
) error {
	history := domain.EventHistory{
		EventID:    event.ID,
		ChangedBy:  metadata.ChangedBy,
		FromStatus: string(event.Status),
		ToStatus:   string(toStatus),
		Notes:      metadata.Notes,
		Metadata:   metadata.Metadata,
	}

	return esm.eventRepo.CreateHistory(ctx, tx, history)
}
