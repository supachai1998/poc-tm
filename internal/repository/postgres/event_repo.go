package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/supachai1998/poc-tm/internal/domain"
)

// EventRepository handles event data access
type EventRepository struct {
	pool *pgxpool.Pool
}

// NewEventRepository creates a new event repository
func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

// GetByID retrieves an event by ID
func (r *EventRepository) GetByID(ctx context.Context, id string) (*domain.Event, error) {
	query := `
		SELECT id, event_name, event_type, status, started_at, completed_at,
		       performer, location, quantity, metadata, source_type, source_id,
		       created_at, updated_at
		FROM events
		WHERE id = $1
	`

	var event domain.Event
	var metadataJSON []byte

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&event.ID, &event.EventName, &event.EventType, &event.Status,
		&event.StartedAt, &event.CompletedAt, &event.Performer, &event.Location,
		&event.Quantity, &metadataJSON, &event.SourceType, &event.SourceID,
		&event.CreatedAt, &event.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("event not found: %s", id)
		}
		return nil, fmt.Errorf("get event: %w", err)
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &event.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}
	}

	return &event, nil
}

// GetForUpdate retrieves an event with row lock (FOR UPDATE)
func (r *EventRepository) GetForUpdate(ctx context.Context, tx pgx.Tx, id string) (*domain.Event, error) {
	query := `
		SELECT id, event_name, event_type, status, started_at, completed_at,
		       performer, location, quantity, metadata, source_type, source_id,
		       created_at, updated_at
		FROM events
		WHERE id = $1
		FOR UPDATE
	`

	var event domain.Event
	var metadataJSON []byte

	err := tx.QueryRow(ctx, query, id).Scan(
		&event.ID, &event.EventName, &event.EventType, &event.Status,
		&event.StartedAt, &event.CompletedAt, &event.Performer, &event.Location,
		&event.Quantity, &metadataJSON, &event.SourceType, &event.SourceID,
		&event.CreatedAt, &event.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("event not found: %s", id)
		}
		return nil, fmt.Errorf("get event for update: %w", err)
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &event.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}
	}

	return &event, nil
}

// Create creates a new event
func (r *EventRepository) Create(ctx context.Context, tx pgx.Tx, event *domain.Event) error {
	query := `
		INSERT INTO events (id, event_name, event_type, status, metadata, source_type, source_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at
	`

	metadataJSON, _ := json.Marshal(event.Metadata)

	err := tx.QueryRow(ctx, query,
		event.ID, event.EventName, event.EventType, event.Status,
		metadataJSON, event.SourceType, event.SourceID,
	).Scan(&event.CreatedAt, &event.UpdatedAt)

	if err != nil {
		return fmt.Errorf("create event: %w", err)
	}

	return nil
}

// Update updates an event
func (r *EventRepository) Update(ctx context.Context, tx pgx.Tx, id string, update domain.EventUpdate) error {
	updates := []string{}
	args := []interface{}{}
	argCount := 1

	if update.Status != "" {
		updates = append(updates, fmt.Sprintf("status = $%d", argCount))
		args = append(args, update.Status)
		argCount++
	}

	if update.StartedAt != nil {
		updates = append(updates, fmt.Sprintf("started_at = $%d", argCount))
		args = append(args, update.StartedAt)
		argCount++
	}

	if update.CompletedAt != nil {
		updates = append(updates, fmt.Sprintf("completed_at = $%d", argCount))
		args = append(args, update.CompletedAt)
		argCount++
	}

	if update.Performer != nil {
		updates = append(updates, fmt.Sprintf("performer = $%d", argCount))
		args = append(args, update.Performer)
		argCount++
	}

	if update.Location != nil {
		updates = append(updates, fmt.Sprintf("location = $%d", argCount))
		args = append(args, update.Location)
		argCount++
	}

	if update.Quantity != nil {
		updates = append(updates, fmt.Sprintf("quantity = $%d", argCount))
		args = append(args, update.Quantity)
		argCount++
	}

	if update.Metadata != nil {
		metadataJSON, _ := json.Marshal(update.Metadata)
		updates = append(updates, fmt.Sprintf("metadata = $%d", argCount))
		args = append(args, metadataJSON)
		argCount++
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argCount))
	args = append(args, time.Now())
	argCount++

	if len(updates) == 0 {
		return nil
	}

	query := fmt.Sprintf("UPDATE events SET %s WHERE id = $%d", strings.Join(updates, ", "), argCount)
	args = append(args, id)

	_, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update event: %w", err)
	}

	return nil
}

// CreateHistory records event history
func (r *EventRepository) CreateHistory(ctx context.Context, tx pgx.Tx, history domain.EventHistory) error {
	query := `
		INSERT INTO event_history (event_id, changed_by, from_status, to_status, notes, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	metadataJSON, _ := json.Marshal(history.Metadata)

	_, err := tx.Exec(ctx, query,
		history.EventID, history.ChangedBy, history.FromStatus, history.ToStatus,
		history.Notes, metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("create event history: %w", err)
	}

	return nil
}

// GetByIDs retrieves multiple events by IDs
func (r *EventRepository) GetByIDs(ctx context.Context, tx pgx.Tx, ids []string) (map[string]*domain.Event, error) {
	query := `
		SELECT id, event_name, event_type, status, started_at, completed_at,
		       performer, location, quantity, metadata, source_type, source_id,
		       created_at, updated_at
		FROM events
		WHERE id = ANY($1)
	`

	rows, err := tx.Query(ctx, query, ids)
	if err != nil {
		return nil, fmt.Errorf("query events: %w", err)
	}
	defer rows.Close()

	events := make(map[string]*domain.Event)
	for rows.Next() {
		var event domain.Event
		var metadataJSON []byte

		if err := rows.Scan(
			&event.ID, &event.EventName, &event.EventType, &event.Status,
			&event.StartedAt, &event.CompletedAt, &event.Performer, &event.Location,
			&event.Quantity, &metadataJSON, &event.SourceType, &event.SourceID,
			&event.CreatedAt, &event.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &event.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal metadata: %w", err)
			}
		}

		events[event.ID] = &event
	}

	return events, nil
}
