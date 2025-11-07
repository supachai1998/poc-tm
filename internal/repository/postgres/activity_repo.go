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

// ActivityRepository handles activity data access
type ActivityRepository struct {
	pool *pgxpool.Pool
}

// NewActivityRepository creates a new activity repository
func NewActivityRepository(pool *pgxpool.Pool) *ActivityRepository {
	return &ActivityRepository{pool: pool}
}

// GetByID retrieves an activity by ID
func (r *ActivityRepository) GetByID(ctx context.Context, id string) (*domain.Activity, error) {
	query := `
		SELECT id, routine_id, parent_activity_id, activity_name, activity_type,
		       scheduled_start, scheduled_end, status, sla_status, sla_deadline,
		       total_events_count, completed_events_count, progress_percentage,
		       assigned_to, priority, context, created_at, updated_at
		FROM activities
		WHERE id = $1
	`

	var activity domain.Activity
	var contextJSON []byte

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&activity.ID, &activity.RoutineID, &activity.ParentActivityID,
		&activity.ActivityName, &activity.ActivityType, &activity.ScheduledStart,
		&activity.ScheduledEnd, &activity.Status, &activity.SLAStatus,
		&activity.SLADeadline, &activity.TotalEventsCount, &activity.CompletedEventsCount,
		&activity.ProgressPercentage, &activity.AssignedTo, &activity.Priority,
		&contextJSON, &activity.CreatedAt, &activity.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("activity not found: %s", id)
		}
		return nil, fmt.Errorf("get activity: %w", err)
	}

	if len(contextJSON) > 0 {
		if err := json.Unmarshal(contextJSON, &activity.Context); err != nil {
			return nil, fmt.Errorf("unmarshal context: %w", err)
		}
	}

	return &activity, nil
}

// GetForUpdate retrieves an activity with row lock (FOR UPDATE)
func (r *ActivityRepository) GetForUpdate(ctx context.Context, tx pgx.Tx, id string) (*domain.Activity, error) {
	query := `
		SELECT id, routine_id, parent_activity_id, activity_name, activity_type,
		       scheduled_start, scheduled_end, status, sla_status, sla_deadline,
		       total_events_count, completed_events_count, progress_percentage,
		       assigned_to, priority, context, created_at, updated_at
		FROM activities
		WHERE id = $1
		FOR UPDATE
	`

	var activity domain.Activity
	var contextJSON []byte

	err := tx.QueryRow(ctx, query, id).Scan(
		&activity.ID, &activity.RoutineID, &activity.ParentActivityID,
		&activity.ActivityName, &activity.ActivityType, &activity.ScheduledStart,
		&activity.ScheduledEnd, &activity.Status, &activity.SLAStatus,
		&activity.SLADeadline, &activity.TotalEventsCount, &activity.CompletedEventsCount,
		&activity.ProgressPercentage, &activity.AssignedTo, &activity.Priority,
		&contextJSON, &activity.CreatedAt, &activity.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("activity not found: %s", id)
		}
		return nil, fmt.Errorf("get activity for update: %w", err)
	}

	if len(contextJSON) > 0 {
		if err := json.Unmarshal(contextJSON, &activity.Context); err != nil {
			return nil, fmt.Errorf("unmarshal context: %w", err)
		}
	}

	return &activity, nil
}

// List retrieves activities with filtering and pagination
func (r *ActivityRepository) List(ctx context.Context, params domain.ListActivitiesParams) ([]domain.Activity, int, error) {
	// Build WHERE clause
	conditions := []string{"1=1"}
	args := []interface{}{}
	argCount := 1

	if params.DateFrom != nil {
		conditions = append(conditions, fmt.Sprintf("scheduled_start >= $%d", argCount))
		args = append(args, params.DateFrom)
		argCount++
	}

	if params.DateTo != nil {
		conditions = append(conditions, fmt.Sprintf("scheduled_end <= $%d", argCount))
		args = append(args, params.DateTo)
		argCount++
	}

	if len(params.Status) > 0 {
		conditions = append(conditions, fmt.Sprintf("status = ANY($%d)", argCount))
		args = append(args, params.Status)
		argCount++
	}

	if params.MinProgress != nil {
		conditions = append(conditions, fmt.Sprintf("progress_percentage >= $%d", argCount))
		args = append(args, params.MinProgress)
		argCount++
	}

	if params.MaxProgress != nil {
		conditions = append(conditions, fmt.Sprintf("progress_percentage <= $%d", argCount))
		args = append(args, params.MaxProgress)
		argCount++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM activities WHERE %s", whereClause)
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count activities: %w", err)
	}

	// Query with pagination
	offset := (params.Page - 1) * params.Limit
	query := fmt.Sprintf(`
		SELECT id, routine_id, parent_activity_id, activity_name, activity_type,
		       scheduled_start, scheduled_end, status, sla_status, sla_deadline,
		       total_events_count, completed_events_count, progress_percentage,
		       assigned_to, priority, context, created_at, updated_at
		FROM activities
		WHERE %s
		ORDER BY scheduled_start DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argCount, argCount+1)

	args = append(args, params.Limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query activities: %w", err)
	}
	defer rows.Close()

	activities := make([]domain.Activity, 0)
	for rows.Next() {
		var activity domain.Activity
		var contextJSON []byte

		if err := rows.Scan(
			&activity.ID, &activity.RoutineID, &activity.ParentActivityID,
			&activity.ActivityName, &activity.ActivityType, &activity.ScheduledStart,
			&activity.ScheduledEnd, &activity.Status, &activity.SLAStatus,
			&activity.SLADeadline, &activity.TotalEventsCount, &activity.CompletedEventsCount,
			&activity.ProgressPercentage, &activity.AssignedTo, &activity.Priority,
			&contextJSON, &activity.CreatedAt, &activity.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan activity: %w", err)
		}

		if len(contextJSON) > 0 {
			if err := json.Unmarshal(contextJSON, &activity.Context); err != nil {
				return nil, 0, fmt.Errorf("unmarshal context: %w", err)
			}
		}

		activities = append(activities, activity)
	}

	return activities, total, nil
}

// Update updates an activity
func (r *ActivityRepository) Update(ctx context.Context, tx pgx.Tx, id string, update domain.ActivityUpdate) error {
	updates := []string{}
	args := []interface{}{}
	argCount := 1

	if update.Status != nil {
		updates = append(updates, fmt.Sprintf("status = $%d", argCount))
		args = append(args, update.Status)
		argCount++
	}

	if update.SLAStatus != nil {
		updates = append(updates, fmt.Sprintf("sla_status = $%d", argCount))
		args = append(args, update.SLAStatus)
		argCount++
	}

	if update.ProgressPercentage >= 0 {
		updates = append(updates, fmt.Sprintf("progress_percentage = $%d", argCount))
		args = append(args, update.ProgressPercentage)
		argCount++
	}

	if update.CompletedEventsCount >= 0 {
		updates = append(updates, fmt.Sprintf("completed_events_count = $%d", argCount))
		args = append(args, update.CompletedEventsCount)
		argCount++
	}

	if update.TotalEventsCount >= 0 {
		updates = append(updates, fmt.Sprintf("total_events_count = $%d", argCount))
		args = append(args, update.TotalEventsCount)
		argCount++
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argCount))
	args = append(args, time.Now())
	argCount++

	if len(updates) == 0 {
		return nil
	}

	query := fmt.Sprintf("UPDATE activities SET %s WHERE id = $%d", strings.Join(updates, ", "), argCount)
	args = append(args, id)

	_, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update activity: %w", err)
	}

	return nil
}

// CreateHistory records activity history
func (r *ActivityRepository) CreateHistory(ctx context.Context, tx pgx.Tx, history domain.ActivityHistory) error {
	query := `
		INSERT INTO activity_history (activity_id, changed_by, from_status, to_status, trigger_event_id, notes, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	metadataJSON, _ := json.Marshal(history.Metadata)

	_, err := tx.Exec(ctx, query,
		history.ActivityID, history.ChangedBy, history.FromStatus, history.ToStatus,
		history.TriggerEventID, history.Notes, metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("create activity history: %w", err)
	}

	return nil
}

// GetHistory retrieves activity history
func (r *ActivityRepository) GetHistory(ctx context.Context, activityID string) ([]domain.ActivityHistory, error) {
	query := `
		SELECT id, activity_id, changed_at, changed_by, from_status, to_status, trigger_event_id, notes, metadata
		FROM activity_history
		WHERE activity_id = $1
		ORDER BY changed_at DESC
	`

	rows, err := r.pool.Query(ctx, query, activityID)
	if err != nil {
		return nil, fmt.Errorf("query activity history: %w", err)
	}
	defer rows.Close()

	history := make([]domain.ActivityHistory, 0)
	for rows.Next() {
		var h domain.ActivityHistory
		var metadataJSON []byte

		if err := rows.Scan(
			&h.ID, &h.ActivityID, &h.ChangedAt, &h.ChangedBy,
			&h.FromStatus, &h.ToStatus, &h.TriggerEventID, &h.Notes, &metadataJSON,
		); err != nil {
			return nil, fmt.Errorf("scan history: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &h.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal metadata: %w", err)
			}
		}

		history = append(history, h)
	}

	return history, nil
}
