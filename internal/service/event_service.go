package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/supachai1998/poc-tm/internal/domain"
	"github.com/supachai1998/poc-tm/internal/repository/postgres"
	"github.com/supachai1998/poc-tm/internal/statemachine"
)

// EventService handles business logic for events
type EventService struct {
	pool         *pgxpool.Pool
	eventRepo    *postgres.EventRepository
	stateMachine *statemachine.EventStateMachine
}

// NewEventService creates a new event service
func NewEventService(
	pool *pgxpool.Pool,
	eventRepo *postgres.EventRepository,
	stateMachine *statemachine.EventStateMachine,
) *EventService {
	return &EventService{
		pool:         pool,
		eventRepo:    eventRepo,
		stateMachine: stateMachine,
	}
}

// GetByID retrieves an event by ID
func (s *EventService) GetByID(ctx context.Context, id string) (*domain.Event, error) {
	return s.eventRepo.GetByID(ctx, id)
}

// StartEvent transitions event to in_progress state
func (s *EventService) StartEvent(ctx context.Context, eventID string, req domain.StartEventRequest) (*domain.EventTransitionResult, error) {
	metadata := statemachine.TransitionMetadata{
		ChangedBy: req.StartedBy,
		Timestamp: time.Now(),
		Metadata:  req.Metadata,
	}

	result, err := s.stateMachine.TransitionEventState(
		ctx,
		eventID,
		domain.EventInProgress,
		metadata,
	)

	if err != nil {
		return nil, fmt.Errorf("start event: %w", err)
	}

	return result, nil
}

// CompleteEvent transitions event to done state
func (s *EventService) CompleteEvent(ctx context.Context, eventID string, req domain.CompleteEventRequest) (*domain.EventTransitionResult, error) {
	metadata := statemachine.TransitionMetadata{
		ChangedBy: req.CompletedBy,
		Timestamp: time.Now(),
		Metadata:  req.Metadata,
	}

	result, err := s.stateMachine.TransitionEventState(
		ctx,
		eventID,
		domain.EventDone,
		metadata,
	)

	if err != nil {
		return nil, fmt.Errorf("complete event: %w", err)
	}

	return result, nil
}

// BatchCreateEvents creates multiple events and maps them to activities
func (s *EventService) BatchCreateEvents(ctx context.Context, req domain.BatchCreateEventsRequest) ([]string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	createdEventIDs := make([]string, 0, len(req.Events))

	for _, item := range req.Events {
		eventID := uuid.New().String()

		event := &domain.Event{
			ID:        eventID,
			EventName: item.EventName,
			EventType: item.EventType,
			Status:    domain.EventToDo,
		}

		if err := s.eventRepo.Create(ctx, tx, event); err != nil {
			return nil, fmt.Errorf("create event %s: %w", item.EventName, err)
		}

		createdEventIDs = append(createdEventIDs, eventID)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return createdEventIDs, nil
}
