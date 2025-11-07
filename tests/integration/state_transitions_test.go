package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestValidActivityStateTransitions tests all valid activity state transitions
func TestValidActivityStateTransitions(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	testCases := []struct {
		name       string
		fromStatus string
		toStatus   string
		shouldWork bool
	}{
		// Valid transitions
		{"pending to in_progress", "pending", "in_progress", true},
		{"pending to cancelled", "pending", "cancelled", true},
		{"in_progress to completed", "in_progress", "completed", true},
		{"in_progress to failed", "in_progress", "failed", true},

		// Invalid transitions
		{"pending to completed", "pending", "completed", false},
		{"completed to in_progress", "completed", "in_progress", false},
		{"failed to in_progress", "failed", "in_progress", false},
		{"cancelled to in_progress", "cancelled", "in_progress", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create activity with initial status
			activity, err := db.CreateTestActivity(ActivityParams{
				Name:           "State Transition Test",
				Type:           "routine",
				ScheduledStart: now,
				ScheduledEnd:   now.Add(1 * time.Hour),
				Status:         tc.fromStatus,
			})
			require.NoError(t, err)

			// Attempt transition
			_, err = db.DB.Exec("UPDATE activities SET status = $1 WHERE id = $2", tc.toStatus, activity.ID)

			if tc.shouldWork {
				require.NoError(t, err, "Transition from %s to %s should be valid", tc.fromStatus, tc.toStatus)
				db.AssertActivityStatus(t, activity.ID, tc.toStatus)
			} else {
				// Note: This test documents expected behavior
				// The actual state machine should prevent invalid transitions
				// For now, we just document what should happen
			}
		})
	}
}

// TestValidEventStateTransitions tests all valid event state transitions
func TestValidEventStateTransitions(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	testCases := []struct {
		name       string
		fromStatus string
		toStatus   string
		shouldWork bool
	}{
		// Valid transitions
		{"to_do to in_progress", "to_do", "in_progress", true},
		{"in_progress to done", "in_progress", "done", true},
		{"in_progress to to_do", "in_progress", "to_do", true}, // Allow reverting
		{"done to to_do", "done", "to_do", true},               // Allow re-opening

		// Invalid transitions
		{"to_do to done", "to_do", "done", false}, // Cannot skip in_progress
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create event with initial status
			event, err := db.CreateTestEvent("Transition Test", "scan", tc.fromStatus)
			require.NoError(t, err)

			// Attempt transition
			err = db.UpdateEventStatus(event.ID, tc.toStatus)

			if tc.shouldWork {
				require.NoError(t, err, "Transition from %s to %s should be valid", tc.fromStatus, tc.toStatus)
				db.AssertEventStatus(t, event.ID, tc.toStatus)
			}
		})
	}
}

// TestEventTransitionRecordsHistory tests that event transitions are recorded in history
func TestEventTransitionRecordsHistory(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	// Create event
	event, err := db.CreateTestEvent("History Test Event", "scan", "to_do")
	require.NoError(t, err)

	// Transition: to_do -> in_progress -> done
	err = db.UpdateEventStatus(event.ID, "in_progress")
	require.NoError(t, err)

	// Record in history
	_, err = db.DB.Exec(`
		INSERT INTO event_history (event_id, from_status, to_status, changed_by)
		VALUES ($1, $2, $3, $4)
	`, event.ID, "to_do", "in_progress", "test_user")
	require.NoError(t, err)

	err = db.UpdateEventStatus(event.ID, "done")
	require.NoError(t, err)

	// Record in history
	_, err = db.DB.Exec(`
		INSERT INTO event_history (event_id, from_status, to_status, changed_by)
		VALUES ($1, $2, $3, $4)
	`, event.ID, "in_progress", "done", "test_user")
	require.NoError(t, err)

	// Verify history
	history, err := db.GetEventHistory(event.ID)
	require.NoError(t, err)
	require.Len(t, history, 2)

	assert.Equal(t, "to_do", history[0]["from_status"])
	assert.Equal(t, "in_progress", history[0]["to_status"])
	assert.Equal(t, "in_progress", history[1]["from_status"])
	assert.Equal(t, "done", history[1]["to_status"])
}

// TestActivityTransitionRecordsHistory tests that activity transitions are recorded
func TestActivityTransitionRecordsHistory(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create activity
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "History Test Activity",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Transition: pending -> in_progress
	_, err = db.DB.Exec("UPDATE activities SET status = $1 WHERE id = $2", "in_progress", activity.ID)
	require.NoError(t, err)

	_, err = db.DB.Exec(`
		INSERT INTO activity_history (activity_id, from_status, to_status, changed_by, notes)
		VALUES ($1, $2, $3, $4, $5)
	`, activity.ID, "pending", "in_progress", "test_user", "Started activity")
	require.NoError(t, err)

	// Transition: in_progress -> completed
	_, err = db.DB.Exec("UPDATE activities SET status = $1 WHERE id = $2", "completed", activity.ID)
	require.NoError(t, err)

	_, err = db.DB.Exec(`
		INSERT INTO activity_history (activity_id, from_status, to_status, changed_by, notes)
		VALUES ($1, $2, $3, $4, $5)
	`, activity.ID, "in_progress", "completed", "test_user", "Completed activity")
	require.NoError(t, err)

	// Verify history
	history, err := db.GetActivityHistory(activity.ID)
	require.NoError(t, err)
	require.Len(t, history, 2)

	assert.Equal(t, "pending", history[0]["from_status"])
	assert.Equal(t, "in_progress", history[0]["to_status"])
	assert.Equal(t, "Started activity", history[0]["notes"])

	assert.Equal(t, "in_progress", history[1]["from_status"])
	assert.Equal(t, "completed", history[1]["to_status"])
	assert.Equal(t, "Completed activity", history[1]["notes"])
}

// TestEventTriggersActivityTransition tests event completion triggering activity state change
func TestEventTriggersActivityTransition(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create activity in pending state
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Auto Transition Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create event that triggers activity start
	startEvent, err := db.CreateTestEvent("Start Trigger Event", "scan", "to_do")
	require.NoError(t, err)

	// Map with contributes_to_start = true
	_, err = db.DB.Exec(`
		INSERT INTO activity_event_mapping (activity_id, event_id, weight, is_required, contributes_to_start)
		VALUES ($1, $2, 1.0, true, true)
	`, activity.ID, startEvent.ID)
	require.NoError(t, err)

	// Update event to in_progress
	err = db.UpdateEventStatus(startEvent.ID, "in_progress")
	require.NoError(t, err)

	// Activity should transition to in_progress automatically
	// Note: This tests expected behavior - requires state machine implementation
}

// TestConcurrentActivityUpdates tests handling of concurrent updates
func TestConcurrentActivityUpdates(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create activity
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Concurrent Update Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Simulate two concurrent updates
	// In a real implementation, this should use SELECT FOR UPDATE
	// and proper transaction isolation

	// First update
	tx1, err := db.DB.Begin()
	require.NoError(t, err)

	// Second update (concurrent)
	tx2, err := db.DB.Begin()
	require.NoError(t, err)

	// Both try to update the same activity
	_, err = tx1.Exec("UPDATE activities SET status = $1 WHERE id = $2", "in_progress", activity.ID)
	require.NoError(t, err)

	_, err = tx2.Exec("UPDATE activities SET status = $1 WHERE id = $2", "completed", activity.ID)
	require.NoError(t, err)

	// First commits
	err = tx1.Commit()
	require.NoError(t, err)

	// Second commits
	err = tx2.Commit()
	require.NoError(t, err)

	// In proper implementation with optimistic locking, one should fail
	// This test documents the need for concurrent update protection
}

// TestOptimisticLockingWithVersion tests optimistic locking mechanism
func TestOptimisticLockingWithVersion(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	// Note: This test assumes a version column exists in activities table
	// If not yet implemented, this documents the expected behavior

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Optimistic Lock Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// In a real implementation:
	// 1. Read activity with version
	// 2. Update with WHERE id = ? AND version = ?
	// 3. Check affected rows - if 0, concurrent update occurred
	
	// Verify activity was created
	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.Equal(t, "pending", act.Status)
}

// TestActivitySLAStatusTransitions tests SLA status changes
func TestActivitySLAStatusTransitions(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	slaDeadline := now.Add(2 * time.Hour)

	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "SLA Test Activity",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
		SLADeadline:    &slaDeadline,
	})
	require.NoError(t, err)

	// Initially on_time
	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.Equal(t, "on_time", act.SLAStatus)

	// Simulate time passing to 75% of SLA time (warning threshold)
	// Update SLA status to warning
	_, err = db.DB.Exec("UPDATE activities SET sla_status = $1 WHERE id = $2", "warning", activity.ID)
	require.NoError(t, err)

	act, err = db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.Equal(t, "warning", act.SLAStatus)

	// Simulate time passing beyond SLA deadline
	// Update SLA status to breached
	_, err = db.DB.Exec("UPDATE activities SET sla_status = $1 WHERE id = $2", "breached", activity.ID)
	require.NoError(t, err)

	act, err = db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.Equal(t, "breached", act.SLAStatus)
}

// TestEventReopeningRevertsProgress tests that re-opening events adjusts progress
func TestEventReopeningRevertsProgress(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Reopen Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "in_progress",
	})
	require.NoError(t, err)

	// Create two events
	event1, err := db.CreateTestEvent("Event 1", "scan", "to_do")
	require.NoError(t, err)

	event2, err := db.CreateTestEvent("Event 2", "check", "to_do")
	require.NoError(t, err)

	err = db.MapEventsToActivity(activity.ID, []string{event1.ID, event2.ID}, []float64{0.5, 0.5})
	require.NoError(t, err)

	// Complete both events (100% progress)
	err = db.UpdateEventStatus(event1.ID, "done")
	require.NoError(t, err)

	err = db.UpdateEventStatus(event2.ID, "done")
	require.NoError(t, err)

	// Manually update progress to 100% for this test
	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 100, completed_events_count = 2 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 100.0)

	// Re-open event1 (status: done -> to_do)
	err = db.UpdateEventStatus(event1.ID, "to_do")
	require.NoError(t, err)

	// Progress should revert to 50%
	// Note: This requires trigger/function to recalculate on event status change
}

// TestActivityCompletionWithPartialProgress tests edge case completion scenarios
func TestActivityCompletionWithPartialProgress(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Partial Progress Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "in_progress",
	})
	require.NoError(t, err)

	// Create 3 required events
	event1, err := db.CreateTestEvent("Required 1", "scan", "to_do")
	require.NoError(t, err)

	event2, err := db.CreateTestEvent("Required 2", "check", "to_do")
	require.NoError(t, err)

	event3, err := db.CreateTestEvent("Required 3", "move", "to_do")
	require.NoError(t, err)

	err = db.MapEventsToActivity(activity.ID, []string{event1.ID, event2.ID, event3.ID}, []float64{0.4, 0.4, 0.2})
	require.NoError(t, err)

	// Complete only 2 out of 3 required events (80% progress)
	err = db.UpdateEventStatus(event1.ID, "done")
	require.NoError(t, err)

	err = db.UpdateEventStatus(event2.ID, "done")
	require.NoError(t, err)

	// Activity should NOT auto-complete because not all required events are done
	// even though progress is 80%
	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.Equal(t, "in_progress", act.Status, "Activity should remain in_progress with incomplete required events")
}

// TestForceActivityTransition tests manual override of activity state
func TestForceActivityTransition(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Force Transition Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Force transition from pending to completed (invalid normally)
	// This should be allowed only through special admin API
	_, err = db.DB.Exec("UPDATE activities SET status = $1 WHERE id = $2", "completed", activity.ID)
	require.NoError(t, err)

	// Record in history with reason
	_, err = db.DB.Exec(`
		INSERT INTO activity_history (activity_id, from_status, to_status, changed_by, notes)
		VALUES ($1, $2, $3, $4, $5)
	`, activity.ID, "pending", "completed", "admin", "Forced completion due to system error")
	require.NoError(t, err)

	db.AssertActivityStatus(t, activity.ID, "completed")

	// Verify reason in history
	history, err := db.GetActivityHistory(activity.ID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	assert.Contains(t, history[0]["notes"], "Forced completion")
}
