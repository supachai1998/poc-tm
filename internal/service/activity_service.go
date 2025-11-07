package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/supachai1998/poc-tm/internal/domain"
	"github.com/supachai1998/poc-tm/internal/repository/postgres"
)

// ActivityService handles business logic for activities
type ActivityService struct {
	pool         *pgxpool.Pool
	activityRepo *postgres.ActivityRepository
	mappingRepo  *postgres.MappingRepository
}

// NewActivityService creates a new activity service
func NewActivityService(
	pool *pgxpool.Pool,
	activityRepo *postgres.ActivityRepository,
	mappingRepo *postgres.MappingRepository,
) *ActivityService {
	return &ActivityService{
		pool:         pool,
		activityRepo: activityRepo,
		mappingRepo:  mappingRepo,
	}
}

// GetByID retrieves an activity by ID
func (s *ActivityService) GetByID(ctx context.Context, id string) (*domain.Activity, error) {
	return s.activityRepo.GetByID(ctx, id)
}

// GetDetail retrieves activity with events and history
func (s *ActivityService) GetDetail(ctx context.Context, id string) (*domain.ActivityDetailResponse, error) {
	activity, err := s.activityRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	events, err := s.mappingRepo.GetEventsWithMappingByActivityID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get events: %w", err)
	}

	history, err := s.activityRepo.GetHistory(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	return &domain.ActivityDetailResponse{
		Activity: *activity,
		Events:   events,
		History:  history,
	}, nil
}

// List retrieves activities with filtering and pagination
func (s *ActivityService) List(ctx context.Context, params domain.ListActivitiesParams) (*domain.ListActivitiesResponse, error) {
	activities, total, err := s.activityRepo.List(ctx, params)
	if err != nil {
		return nil, err
	}

	// Get events for each activity
	activitiesWithEvents := make([]domain.ActivityWithEvents, 0, len(activities))
	for _, activity := range activities {
		events, err := s.mappingRepo.GetEventsWithMappingByActivityID(ctx, activity.ID)
		if err != nil {
			continue
		}

		// Convert to EventSummary
		eventSummaries := make([]domain.EventSummary, 0, len(events))
		for _, e := range events {
			eventSummaries = append(eventSummaries, domain.EventSummary{
				ID:        e.ID,
				EventName: e.EventName,
				Status:    e.Status,
				Weight:    e.Weight,
			})
		}

		activitiesWithEvents = append(activitiesWithEvents, domain.ActivityWithEvents{
			Activity: activity,
			Events:   eventSummaries,
		})
	}

	return &domain.ListActivitiesResponse{
		Activities: activitiesWithEvents,
		Pagination: domain.PaginationInfo{
			Page:  params.Page,
			Limit: params.Limit,
			Total: total,
		},
	}, nil
}

// MapEvents maps events to an activity
func (s *ActivityService) MapEvents(ctx context.Context, activityID string, req domain.MapEventsRequest) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Verify activity exists
	_, err = s.activityRepo.GetForUpdate(ctx, tx, activityID)
	if err != nil {
		return fmt.Errorf("activity not found: %w", err)
	}

	// Create mappings
	for _, mapping := range req.EventMappings {
		m := &domain.ActivityEventMapping{
			ID:                    generateUUID(),
			ActivityID:            activityID,
			EventID:               mapping.EventID,
			IsRequired:            mapping.IsRequired,
			Weight:                mapping.Weight,
			SequenceOrder:         mapping.SequenceOrder,
			ContributesToStart:    mapping.ContributesToStart,
			ContributesToComplete: mapping.ContributesToComplete,
		}

		if err := s.mappingRepo.Create(ctx, tx, m); err != nil {
			return fmt.Errorf("create mapping: %w", err)
		}
	}

	// Update total events count
	if err := s.mappingRepo.UpdateTotalEventsCount(ctx, tx, activityID); err != nil {
		return fmt.Errorf("update total events count: %w", err)
	}

	return tx.Commit(ctx)
}

// UnmapEvent removes event from activity
func (s *ActivityService) UnmapEvent(ctx context.Context, activityID, eventID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := s.mappingRepo.Delete(ctx, tx, activityID, eventID); err != nil {
		return err
	}

	// Update total events count
	if err := s.mappingRepo.UpdateTotalEventsCount(ctx, tx, activityID); err != nil {
		return fmt.Errorf("update total events count: %w", err)
	}

	return tx.Commit(ctx)
}

// Helper function to generate UUID
func generateUUID() string {
	return uuid.New().String()
}
