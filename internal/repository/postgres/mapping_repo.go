package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/supachai1998/poc-tm/internal/domain"
)

// MappingRepository handles activity-event mapping data access
type MappingRepository struct {
	pool *pgxpool.Pool
}

// NewMappingRepository creates a new mapping repository
func NewMappingRepository(pool *pgxpool.Pool) *MappingRepository {
	return &MappingRepository{pool: pool}
}

// GetByActivityID retrieves all event mappings for an activity
func (r *MappingRepository) GetByActivityID(ctx context.Context, tx pgx.Tx, activityID string) ([]domain.ActivityEventMapping, error) {
	query := `
		SELECT id, activity_id, event_id, is_required, weight, sequence_order,
		       contributes_to_start, contributes_to_complete, created_at
		FROM activity_event_mapping
		WHERE activity_id = $1
		ORDER BY sequence_order NULLS LAST, created_at
	`

	rows, err := tx.Query(ctx, query, activityID)
	if err != nil {
		return nil, fmt.Errorf("query mappings: %w", err)
	}
	defer rows.Close()

	mappings := make([]domain.ActivityEventMapping, 0)
	for rows.Next() {
		var m domain.ActivityEventMapping

		if err := rows.Scan(
			&m.ID, &m.ActivityID, &m.EventID, &m.IsRequired, &m.Weight,
			&m.SequenceOrder, &m.ContributesToStart, &m.ContributesToComplete, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan mapping: %w", err)
		}

		mappings = append(mappings, m)
	}

	return mappings, nil
}

// GetByEventID retrieves all activity mappings for an event
func (r *MappingRepository) GetByEventID(ctx context.Context, tx pgx.Tx, eventID string) ([]domain.ActivityEventMapping, error) {
	query := `
		SELECT id, activity_id, event_id, is_required, weight, sequence_order,
		       contributes_to_start, contributes_to_complete, created_at
		FROM activity_event_mapping
		WHERE event_id = $1
	`

	rows, err := tx.Query(ctx, query, eventID)
	if err != nil {
		return nil, fmt.Errorf("query mappings by event: %w", err)
	}
	defer rows.Close()

	mappings := make([]domain.ActivityEventMapping, 0)
	for rows.Next() {
		var m domain.ActivityEventMapping

		if err := rows.Scan(
			&m.ID, &m.ActivityID, &m.EventID, &m.IsRequired, &m.Weight,
			&m.SequenceOrder, &m.ContributesToStart, &m.ContributesToComplete, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan mapping: %w", err)
		}

		mappings = append(mappings, m)
	}

	return mappings, nil
}

// Create creates a new activity-event mapping
func (r *MappingRepository) Create(ctx context.Context, tx pgx.Tx, mapping *domain.ActivityEventMapping) error {
	query := `
		INSERT INTO activity_event_mapping
		(id, activity_id, event_id, is_required, weight, sequence_order, contributes_to_start, contributes_to_complete)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at
	`

	err := tx.QueryRow(ctx, query,
		mapping.ID, mapping.ActivityID, mapping.EventID, mapping.IsRequired,
		mapping.Weight, mapping.SequenceOrder, mapping.ContributesToStart,
		mapping.ContributesToComplete,
	).Scan(&mapping.CreatedAt)

	if err != nil {
		return fmt.Errorf("create mapping: %w", err)
	}

	return nil
}

// Delete removes an activity-event mapping
func (r *MappingRepository) Delete(ctx context.Context, tx pgx.Tx, activityID, eventID string) error {
	query := `DELETE FROM activity_event_mapping WHERE activity_id = $1 AND event_id = $2`

	result, err := tx.Exec(ctx, query, activityID, eventID)
	if err != nil {
		return fmt.Errorf("delete mapping: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("mapping not found")
	}

	return nil
}

// GetEventsWithMappingByActivityID retrieves events with their mapping details for an activity
func (r *MappingRepository) GetEventsWithMappingByActivityID(ctx context.Context, activityID string) ([]domain.EventWithMapping, error) {
	query := `
		SELECT e.id, e.event_name, e.event_type, e.status, e.started_at, e.completed_at,
		       e.performer, e.location, e.quantity, e.metadata, e.source_type, e.source_id,
		       e.created_at, e.updated_at,
		       m.is_required, m.weight, m.sequence_order
		FROM events e
		JOIN activity_event_mapping m ON e.id = m.event_id
		WHERE m.activity_id = $1
		ORDER BY m.sequence_order NULLS LAST, e.created_at
	`

	rows, err := r.pool.Query(ctx, query, activityID)
	if err != nil {
		return nil, fmt.Errorf("query events with mapping: %w", err)
	}
	defer rows.Close()

	events := make([]domain.EventWithMapping, 0)
	for rows.Next() {
		var ewm domain.EventWithMapping

		if err := rows.Scan(
			&ewm.ID, &ewm.EventName, &ewm.EventType, &ewm.Status,
			&ewm.StartedAt, &ewm.CompletedAt, &ewm.Performer, &ewm.Location,
			&ewm.Quantity, &ewm.Metadata, &ewm.SourceType, &ewm.SourceID,
			&ewm.CreatedAt, &ewm.UpdatedAt,
			&ewm.IsRequired, &ewm.Weight, &ewm.SequenceOrder,
		); err != nil {
			return nil, fmt.Errorf("scan event with mapping: %w", err)
		}

		events = append(events, ewm)
	}

	return events, nil
}

// UpdateTotalEventsCount updates the total events count for an activity
func (r *MappingRepository) UpdateTotalEventsCount(ctx context.Context, tx pgx.Tx, activityID string) error {
	query := `
		UPDATE activities
		SET total_events_count = (
			SELECT COUNT(*)
			FROM activity_event_mapping
			WHERE activity_id = $1
		)
		WHERE id = $1
	`

	_, err := tx.Exec(ctx, query, activityID)
	if err != nil {
		return fmt.Errorf("update total events count: %w", err)
	}

	return nil
}
