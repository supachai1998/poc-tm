package service

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/supachai1998/poc-tm/internal/domain"
	"github.com/supachai1998/poc-tm/internal/repository/postgres"
)

// ProgressCalculator calculates activity progress
type ProgressCalculator struct {
	pool        *pgxpool.Pool
	eventRepo   *postgres.EventRepository
	mappingRepo *postgres.MappingRepository
}

// NewProgressCalculator creates a new progress calculator
func NewProgressCalculator(
	pool *pgxpool.Pool,
	eventRepo *postgres.EventRepository,
	mappingRepo *postgres.MappingRepository,
) *ProgressCalculator {
	return &ProgressCalculator{
		pool:        pool,
		eventRepo:   eventRepo,
		mappingRepo: mappingRepo,
	}
}

// CalculateActivityProgress calculates real-time progress for an activity
func (pc *ProgressCalculator) CalculateActivityProgress(ctx context.Context, activityID string) (*domain.ProgressResponse, error) {
	// Get all event mappings for this activity
	events, err := pc.mappingRepo.GetEventsWithMappingByActivityID(ctx, activityID)
	if err != nil {
		return nil, fmt.Errorf("get events with mapping: %w", err)
	}

	var totalWeight float64
	var completedWeight float64
	var completedCount int
	eventBreakdown := make([]domain.EventProgress, 0, len(events))

	for _, event := range events {
		totalWeight += event.Weight

		contribution := 0.0
		if event.Status == domain.EventDone {
			completedWeight += event.Weight
			contribution = event.Weight
			completedCount++
		}

		eventBreakdown = append(eventBreakdown, domain.EventProgress{
			EventID:      event.ID,
			EventName:    event.EventName,
			Status:       event.Status,
			Weight:       event.Weight,
			Contribution: contribution,
		})
	}

	var progressPercentage float64
	if totalWeight > 0 {
		progressPercentage = (completedWeight / totalWeight) * 100
	}

	return &domain.ProgressResponse{
		ActivityID:         activityID,
		ProgressPercentage: progressPercentage,
		CompletedEvents:    completedCount,
		TotalEvents:        len(events),
		EventBreakdown:     eventBreakdown,
	}, nil
}
