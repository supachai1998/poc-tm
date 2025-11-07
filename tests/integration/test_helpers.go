package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestDatabase provides test database utilities
type TestDatabase struct {
	DB        *sql.DB
	DSN       string
	Container *postgres.PostgresContainer
	t         *testing.T
	ctx       context.Context
}

// SetupTestDB creates a new test database instance
// It will automatically start a PostgreSQL container if TEST_DATABASE_URL is not set
func SetupTestDB(t *testing.T) *TestDatabase {
	t.Helper()

	ctx := context.Background()
	var container *postgres.PostgresContainer
	var dsn string

	// Check if TEST_DATABASE_URL is provided (for CI/CD or manual docker-compose setup)
	dsn = os.Getenv("TEST_DATABASE_URL")

	if dsn == "" {
		// No external database provided, start a container
		t.Log("Starting PostgreSQL container for integration tests...")

		var err error
		container, err = postgres.Run(ctx,
			"postgres:15-alpine",
			postgres.WithDatabase("activity_test"),
			postgres.WithUsername("postgres"),
			postgres.WithPassword("postgres"),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").
					WithOccurrence(2).
					WithStartupTimeout(60*time.Second)),
		)
		if err != nil {
			t.Fatalf("Failed to start PostgreSQL container: %v", err)
		}

		// Get connection string from container
		dsn, err = container.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			t.Fatalf("Failed to get connection string: %v", err)
		}

		t.Logf("PostgreSQL container started successfully. DSN: %s", dsn)
	} else {
		t.Logf("Using external database: %s", dsn)
	}

	// Connect to database
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	// Retry connection with timeout
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		err = db.Ping()
		if err == nil {
			break
		}
		if i == maxRetries-1 {
			if container != nil {
				_ = container.Terminate(ctx)
			}
			require.NoError(t, err, "Failed to ping test database after retries")
		}
		time.Sleep(1 * time.Second)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	testDB := &TestDatabase{
		DB:        db,
		DSN:       dsn,
		Container: container,
		t:         t,
		ctx:       ctx,
	}

	return testDB
}

// RunMigrations runs all migration files
func (tdb *TestDatabase) RunMigrations() error {
	// Find migrations directory
	migrationsPath := "../../migrations"
	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		// Try alternative path
		migrationsPath = "./migrations"
	}

	files, err := filepath.Glob(filepath.Join(migrationsPath, "*.sql"))
	if err != nil {
		return fmt.Errorf("failed to find migration files: %w", err)
	}

	// Sort files to ensure correct order
	for _, file := range files {
		// Skip verification script (contains psql meta-commands like \echo)
		if filepath.Base(file) == "verify_schema.sql" {
			tdb.t.Logf("Skipping verification script: %s", file)
			continue
		}

		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}

		_, err = tdb.DB.ExecContext(tdb.ctx, string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file, err)
		}

		tdb.t.Logf("Successfully executed migration: %s", filepath.Base(file))
	}

	return nil
}

// Cleanup drops all tables, closes the connection, and terminates the container if it was started
func (tdb *TestDatabase) Cleanup() {
	// Drop all tables in reverse order
	tables := []string{
		"event_history",
		"activity_history",
		"activity_event_mapping",
		"events",
		"activities",
		"live_activity_triggers",
		"routines",
	}

	for _, table := range tables {
		_, _ = tdb.DB.ExecContext(tdb.ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", table))
	}

	// Close database connection
	_ = tdb.DB.Close()

	// Terminate container if it was started by this test
	if tdb.Container != nil {
		if err := tdb.Container.Terminate(tdb.ctx); err != nil {
			tdb.t.Logf("Failed to terminate PostgreSQL container: %v", err)
		}
	}
}

// TruncateAll truncates all tables for test isolation
func (tdb *TestDatabase) TruncateAll() {
	tables := []string{
		"event_history",
		"activity_history",
		"activity_event_mapping",
		"events",
		"activities",
		"live_activity_triggers",
		"routines",
	}

	for _, table := range tables {
		_, _ = tdb.DB.ExecContext(tdb.ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
	}
}

// TestRoutine represents a test routine
type TestRoutine struct {
	ID                 string
	RoutineName        string
	ScheduleCron       string
	ActivitiesTemplate string
	IsActive           bool
}

// CreateTestRoutine creates a routine for testing
func (tdb *TestDatabase) CreateTestRoutine(name string, cron string) (*TestRoutine, error) {
	routine := &TestRoutine{
		ID:           uuid.New().String(),
		RoutineName:  name,
		ScheduleCron: cron,
		ActivitiesTemplate: `[{
			"name": "Test Activity",
			"type": "inspection",
			"duration_minutes": 60,
			"sla_minutes": 90
		}]`,
		IsActive: true,
	}

	_, err := tdb.DB.ExecContext(tdb.ctx, `
		INSERT INTO routines (id, routine_name, schedule_cron, activities_template, is_active)
		VALUES ($1, $2, $3, $4::jsonb, $5)
	`, routine.ID, routine.RoutineName, routine.ScheduleCron, routine.ActivitiesTemplate, routine.IsActive)

	return routine, err
}

// TestActivity represents a test activity
type TestActivity struct {
	ID                   string
	ActivityName         string
	ActivityType         string
	ScheduledStart       time.Time
	ScheduledEnd         time.Time
	Status               string
	SLAStatus            string
	SLADeadline          *time.Time
	ProgressPercentage   float64
	TotalEventsCount     int
	CompletedEventsCount int
}

// CreateTestActivity creates an activity for testing
func (tdb *TestDatabase) CreateTestActivity(params ActivityParams) (*TestActivity, error) {
	activity := &TestActivity{
		ID:                   uuid.New().String(),
		ActivityName:         params.Name,
		ActivityType:         params.Type,
		ScheduledStart:       params.ScheduledStart,
		ScheduledEnd:         params.ScheduledEnd,
		Status:               params.Status,
		SLAStatus:            "on_time",
		SLADeadline:          params.SLADeadline,
		ProgressPercentage:   0.0,
		TotalEventsCount:     0,
		CompletedEventsCount: 0,
	}

	_, err := tdb.DB.ExecContext(tdb.ctx, `
		INSERT INTO activities (
			id, activity_name, activity_type, scheduled_start, scheduled_end,
			status, sla_status, sla_deadline, progress_percentage
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, activity.ID, activity.ActivityName, activity.ActivityType,
		activity.ScheduledStart, activity.ScheduledEnd,
		activity.Status, activity.SLAStatus, activity.SLADeadline, activity.ProgressPercentage)

	return activity, err
}

// ActivityParams for creating test activities
type ActivityParams struct {
	Name           string
	Type           string
	ScheduledStart time.Time
	ScheduledEnd   time.Time
	Status         string
	SLADeadline    *time.Time
}

// TestEvent represents a test event
type TestEvent struct {
	ID          string
	EventName   string
	EventType   string
	Status      string
	StartedAt   *time.Time
	CompletedAt *time.Time
}

// CreateTestEvent creates an event for testing
func (tdb *TestDatabase) CreateTestEvent(name, eventType, status string) (*TestEvent, error) {
	event := &TestEvent{
		ID:        uuid.New().String(),
		EventName: name,
		EventType: eventType,
		Status:    status,
	}

	_, err := tdb.DB.ExecContext(tdb.ctx, `
		INSERT INTO events (id, event_name, event_type, status)
		VALUES ($1, $2, $3, $4)
	`, event.ID, event.EventName, event.EventType, event.Status)

	return event, err
}

// CreateTestEvents creates multiple events for testing
func (tdb *TestDatabase) CreateTestEvents(count int) ([]*TestEvent, error) {
	events := make([]*TestEvent, count)
	for i := 0; i < count; i++ {
		event, err := tdb.CreateTestEvent(
			fmt.Sprintf("Test Event %d", i+1),
			"scan",
			"to_do",
		)
		if err != nil {
			return nil, err
		}
		events[i] = event
	}
	return events, nil
}

// TestActivityEventMapping represents a test mapping
type TestActivityEventMapping struct {
	ActivityID            string
	EventID               string
	IsRequired            bool
	Weight                float64
	ContributesToStart    bool
	ContributesToComplete bool
}

// MapEventToActivity creates an activity-event mapping
func (tdb *TestDatabase) MapEventToActivity(activityID, eventID string, weight float64, isRequired bool) error {
	_, err := tdb.DB.ExecContext(tdb.ctx, `
		INSERT INTO activity_event_mapping (activity_id, event_id, weight, is_required)
		VALUES ($1, $2, $3, $4)
	`, activityID, eventID, weight, isRequired)

	return err
}

// MapEventsToActivity maps multiple events to an activity with equal weights
func (tdb *TestDatabase) MapEventsToActivity(activityID string, eventIDs []string, weights []float64) error {
	for i, eventID := range eventIDs {
		weight := 1.0
		if i < len(weights) {
			weight = weights[i]
		}

		err := tdb.MapEventToActivity(activityID, eventID, weight, true)
		if err != nil {
			return err
		}
	}

	// Update total events count
	_, err := tdb.DB.ExecContext(tdb.ctx, `
		UPDATE activities
		SET total_events_count = $1
		WHERE id = $2
	`, len(eventIDs), activityID)

	return err
}

// UpdateEventStatus updates an event status
func (tdb *TestDatabase) UpdateEventStatus(eventID, status string) error {
	now := time.Now()
	query := `UPDATE events SET status = $1, updated_at = $2`
	args := []interface{}{status, now}

	if status == "in_progress" {
		query += `, started_at = $3`
		args = append(args, now)
	} else if status == "done" {
		query += `, completed_at = $3`
		args = append(args, now)
	}

	query += ` WHERE id = $` + fmt.Sprintf("%d", len(args)+1)
	args = append(args, eventID)

	_, err := tdb.DB.ExecContext(tdb.ctx, query, args...)
	return err
}

// GetActivity retrieves an activity by ID
func (tdb *TestDatabase) GetActivity(activityID string) (*TestActivity, error) {
	activity := &TestActivity{}
	err := tdb.DB.QueryRowContext(tdb.ctx, `
		SELECT id, activity_name, activity_type, scheduled_start, scheduled_end,
		       status, sla_status, progress_percentage, total_events_count, completed_events_count
		FROM activities
		WHERE id = $1
	`, activityID).Scan(
		&activity.ID, &activity.ActivityName, &activity.ActivityType,
		&activity.ScheduledStart, &activity.ScheduledEnd,
		&activity.Status, &activity.SLAStatus, &activity.ProgressPercentage,
		&activity.TotalEventsCount, &activity.CompletedEventsCount,
	)

	return activity, err
}

// GetEvent retrieves an event by ID
func (tdb *TestDatabase) GetEvent(eventID string) (*TestEvent, error) {
	event := &TestEvent{}
	err := tdb.DB.QueryRowContext(tdb.ctx, `
		SELECT id, event_name, event_type, status, started_at, completed_at
		FROM events
		WHERE id = $1
	`, eventID).Scan(
		&event.ID, &event.EventName, &event.EventType,
		&event.Status, &event.StartedAt, &event.CompletedAt,
	)

	return event, err
}

// GetActivityHistory retrieves activity history
func (tdb *TestDatabase) GetActivityHistory(activityID string) ([]map[string]interface{}, error) {
	rows, err := tdb.DB.QueryContext(tdb.ctx, `
		SELECT from_status, to_status, changed_by, changed_at, notes
		FROM activity_history
		WHERE activity_id = $1
		ORDER BY changed_at ASC
	`, activityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []map[string]interface{}
	for rows.Next() {
		var fromStatus, toStatus, changedBy sql.NullString
		var changedAt time.Time
		var notes sql.NullString

		err := rows.Scan(&fromStatus, &toStatus, &changedBy, &changedAt, &notes)
		if err != nil {
			return nil, err
		}

		entry := map[string]interface{}{
			"from_status": fromStatus.String,
			"to_status":   toStatus.String,
			"changed_by":  changedBy.String,
			"changed_at":  changedAt,
			"notes":       notes.String,
		}
		history = append(history, entry)
	}

	return history, nil
}

// GetEventHistory retrieves event history
func (tdb *TestDatabase) GetEventHistory(eventID string) ([]map[string]interface{}, error) {
	rows, err := tdb.DB.QueryContext(tdb.ctx, `
		SELECT from_status, to_status, changed_by, changed_at
		FROM event_history
		WHERE event_id = $1
		ORDER BY changed_at ASC
	`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []map[string]interface{}
	for rows.Next() {
		var fromStatus, toStatus, changedBy sql.NullString
		var changedAt time.Time

		err := rows.Scan(&fromStatus, &toStatus, &changedBy, &changedAt)
		if err != nil {
			return nil, err
		}

		entry := map[string]interface{}{
			"from_status": fromStatus.String,
			"to_status":   toStatus.String,
			"changed_by":  changedBy.String,
			"changed_at":  changedAt,
		}
		history = append(history, entry)
	}

	return history, nil
}

// WaitForActivityStatus polls for activity status change (useful for async operations)
func (tdb *TestDatabase) WaitForActivityStatus(activityID string, expectedStatus string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		activity, err := tdb.GetActivity(activityID)
		if err != nil {
			return err
		}
		if activity.Status == expectedStatus {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("timeout waiting for activity status %s", expectedStatus)
}

// AssertActivityProgress asserts activity progress percentage
func (tdb *TestDatabase) AssertActivityProgress(t *testing.T, activityID string, expectedProgress float64) {
	t.Helper()
	activity, err := tdb.GetActivity(activityID)
	require.NoError(t, err)
	require.InDelta(t, expectedProgress, activity.ProgressPercentage, 0.01,
		"Expected progress %.2f, got %.2f", expectedProgress, activity.ProgressPercentage)
}

// AssertActivityStatus asserts activity status
func (tdb *TestDatabase) AssertActivityStatus(t *testing.T, activityID string, expectedStatus string) {
	t.Helper()
	activity, err := tdb.GetActivity(activityID)
	require.NoError(t, err)
	require.Equal(t, expectedStatus, activity.Status,
		"Expected status %s, got %s", expectedStatus, activity.Status)
}

// AssertEventStatus asserts event status
func (tdb *TestDatabase) AssertEventStatus(t *testing.T, eventID string, expectedStatus string) {
	t.Helper()
	event, err := tdb.GetEvent(eventID)
	require.NoError(t, err)
	require.Equal(t, expectedStatus, event.Status,
		"Expected status %s, got %s", expectedStatus, event.Status)
}
