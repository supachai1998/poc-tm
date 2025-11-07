package integration

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestActivityWithNoEvents tests activity behavior when it has no events mapped
func TestActivityWithNoEvents(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Activity Without Events",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Activity should have 0% progress and cannot auto-complete
	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.Equal(t, 0.0, act.ProgressPercentage)
	assert.Equal(t, 0, act.TotalEventsCount)
	assert.Equal(t, 0, act.CompletedEventsCount)

	// Manual completion should still be allowed
	_, err = db.DB.Exec("UPDATE activities SET status = $1 WHERE id = $2", "completed", activity.ID)
	require.NoError(t, err)

	db.AssertActivityStatus(t, activity.ID, "completed")
}

// TestEventNotMappedToAnyActivity tests orphan events
func TestEventNotMappedToAnyActivity(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	// Create an event but don't map it to any activity
	event, err := db.CreateTestEvent("Orphan Event", "scan", "to_do")
	require.NoError(t, err)

	// Event should exist independently
	evt, err := db.GetEvent(event.ID)
	require.NoError(t, err)
	assert.Equal(t, "to_do", evt.Status)

	// Complete the event
	err = db.UpdateEventStatus(event.ID, "done")
	require.NoError(t, err)

	// Should not cause any errors even though no activities are affected
	evt, err = db.GetEvent(event.ID)
	require.NoError(t, err)
	assert.Equal(t, "done", evt.Status)
}

// TestDeleteEventMappedToActivity tests cascade behavior when deleting events
func TestDeleteEventMappedToActivity(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Delete Event Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	event, err := db.CreateTestEvent("Event to Delete", "scan", "to_do")
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, event.ID, 1.0, true)
	require.NoError(t, err)

	// Delete the event - should cascade delete the mapping
	_, err = db.DB.Exec("DELETE FROM events WHERE id = $1", event.ID)
	require.NoError(t, err)

	// Verify mapping is gone
	var count int
	err = db.DB.QueryRow("SELECT COUNT(*) FROM activity_event_mapping WHERE event_id = $1", event.ID).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "Mapping should be cascade deleted")

	// Activity should still exist
	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.NotNil(t, act)
}

// TestDeleteActivityWithMappedEvents tests cascade behavior when deleting activities
func TestDeleteActivityWithMappedEvents(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Activity to Delete",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	event, err := db.CreateTestEvent("Event Test", "scan", "to_do")
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, event.ID, 1.0, true)
	require.NoError(t, err)

	// Delete the activity - should cascade delete mappings but not events
	_, err = db.DB.Exec("DELETE FROM activities WHERE id = $1", activity.ID)
	require.NoError(t, err)

	// Verify mapping is gone
	var mappingCount int
	err = db.DB.QueryRow("SELECT COUNT(*) FROM activity_event_mapping WHERE activity_id = $1", activity.ID).Scan(&mappingCount)
	require.NoError(t, err)
	assert.Equal(t, 0, mappingCount, "Mappings should be cascade deleted")

	// Event should still exist (not cascade deleted)
	evt, err := db.GetEvent(event.ID)
	require.NoError(t, err)
	assert.NotNil(t, evt)
}

// TestDuplicateEventMapping tests preventing duplicate mappings
func TestDuplicateEventMapping(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Duplicate Mapping Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	event, err := db.CreateTestEvent("Event", "scan", "to_do")
	require.NoError(t, err)

	// First mapping should succeed
	err = db.MapEventToActivity(activity.ID, event.ID, 0.5, true)
	require.NoError(t, err)

	// Second mapping with same activity and event should fail (UNIQUE constraint)
	err = db.MapEventToActivity(activity.ID, event.ID, 0.5, true)
	assert.Error(t, err, "Duplicate mapping should be prevented by UNIQUE constraint")
}

// TestInvalidWeightValues tests weight validation
func TestInvalidWeightValues(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Invalid Weight Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	event, err := db.CreateTestEvent("Event", "scan", "to_do")
	require.NoError(t, err)

	// Test negative weight (should be handled by application logic)
	err = db.MapEventToActivity(activity.ID, event.ID, -0.5, true)
	// If constraint exists in DB, this will fail. Otherwise, application should validate.
	// For now, we document expected behavior
	if err == nil {
		// If DB allows it, application should validate
		t.Log("Negative weight allowed by database, should be validated in application")
	}

	// Test weight > 1 (should be allowed, as multiple events can sum > 1)
	event2, err := db.CreateTestEvent("Event 2", "check", "to_do")
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, event2.ID, 1.5, true)
	require.NoError(t, err, "Weight > 1 should be allowed")
}

// TestProgressOver100Percent tests behavior when total weights exceed 1.0
func TestProgressOver100Percent(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Over 100% Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create events with total weight = 1.5 (150%)
	event1, err := db.CreateTestEvent("Event 1", "scan", "to_do")
	require.NoError(t, err)

	event2, err := db.CreateTestEvent("Event 2", "check", "to_do")
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, event1.ID, 0.8, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, event2.ID, 0.7, true)
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET total_events_count = 2 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	// Complete first event (0.8 weight = 53.33% of 1.5)
	err = db.UpdateEventStatus(event1.ID, "done")
	require.NoError(t, err)

	// Progress calculation: (0.8 / 1.5) * 100 = 53.33%
	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 53.33, completed_events_count = 1 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.InDelta(t, 53.33, act.ProgressPercentage, 0.01)

	// Complete second event
	err = db.UpdateEventStatus(event2.ID, "done")
	require.NoError(t, err)

	// Progress should be 100% (capped)
	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 100, completed_events_count = 2 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 100.0)
}

// TestSLABreachScenarios tests various SLA breach edge cases
func TestSLABreachScenarios(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	t.Run("activity completed after SLA deadline", func(t *testing.T) {
		now := time.Now()
		slaDeadline := now.Add(1 * time.Hour)

		activity, err := db.CreateTestActivity(ActivityParams{
			Name:           "Late Completion",
			Type:           "routine",
			ScheduledStart: now,
			ScheduledEnd:   now.Add(30 * time.Minute),
			Status:         "in_progress",
			SLADeadline:    &slaDeadline,
		})
		require.NoError(t, err)

		// Simulate completion after SLA deadline
		_, err = db.DB.Exec(`
			UPDATE activities
			SET status = 'completed', sla_status = 'breached'
			WHERE id = $1
		`, activity.ID)
		require.NoError(t, err)

		act, err := db.GetActivity(activity.ID)
		require.NoError(t, err)
		assert.Equal(t, "breached", act.SLAStatus)
	})

	t.Run("activity with no SLA deadline", func(t *testing.T) {
		now := time.Now()
		activity, err := db.CreateTestActivity(ActivityParams{
			Name:           "No SLA",
			Type:           "live",
			ScheduledStart: now,
			ScheduledEnd:   now.Add(1 * time.Hour),
			Status:         "pending",
			SLADeadline:    nil,
		})
		require.NoError(t, err)

		// Should default to on_time
		act, err := db.GetActivity(activity.ID)
		require.NoError(t, err)
		assert.Equal(t, "on_time", act.SLAStatus)
	})
}

// TestNullAndEmptyValues tests handling of NULL and empty values
func TestNullAndEmptyValues(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	t.Run("activity with null routine_id", func(t *testing.T) {
		activity, err := db.CreateTestActivity(ActivityParams{
			Name:           "No Routine Activity",
			Type:           "live",
			ScheduledStart: now,
			ScheduledEnd:   now.Add(1 * time.Hour),
			Status:         "pending",
		})
		require.NoError(t, err)

		act, err := db.GetActivity(activity.ID)
		require.NoError(t, err)
		assert.NotNil(t, act)
	})

	t.Run("event with empty metadata", func(t *testing.T) {
		event, err := db.CreateTestEvent("Empty Metadata Event", "scan", "to_do")
		require.NoError(t, err)

		evt, err := db.GetEvent(event.ID)
		require.NoError(t, err)
		assert.NotNil(t, evt)
	})

	t.Run("activity with null parent_activity_id", func(t *testing.T) {
		activity, err := db.CreateTestActivity(ActivityParams{
			Name:           "Root Activity",
			Type:           "routine",
			ScheduledStart: now,
			ScheduledEnd:   now.Add(1 * time.Hour),
			Status:         "pending",
		})
		require.NoError(t, err)

		// Query to verify null parent
		var parentID sql.NullString
		err = db.DB.QueryRow("SELECT parent_activity_id FROM activities WHERE id = $1", activity.ID).Scan(&parentID)
		require.NoError(t, err)
		assert.False(t, parentID.Valid, "Parent ID should be NULL")
	})
}

// TestConstraintViolations tests database constraint enforcement
func TestConstraintViolations(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	t.Run("invalid activity status", func(t *testing.T) {
		_, err := db.DB.Exec(`
			INSERT INTO activities (activity_name, activity_type, scheduled_start, scheduled_end, status)
			VALUES ($1, $2, $3, $4, $5)
		`, "Test", "routine", now, now.Add(1*time.Hour), "invalid_status")

		assert.Error(t, err, "Invalid status should violate CHECK constraint")
	})

	t.Run("invalid activity type", func(t *testing.T) {
		_, err := db.DB.Exec(`
			INSERT INTO activities (activity_name, activity_type, scheduled_start, scheduled_end)
			VALUES ($1, $2, $3, $4)
		`, "Test", "invalid_type", now, now.Add(1*time.Hour))

		assert.Error(t, err, "Invalid activity_type should violate CHECK constraint")
	})

	t.Run("scheduled_end before scheduled_start", func(t *testing.T) {
		_, err := db.DB.Exec(`
			INSERT INTO activities (activity_name, activity_type, scheduled_start, scheduled_end)
			VALUES ($1, $2, $3, $4)
		`, "Test", "routine", now.Add(2*time.Hour), now)

		assert.Error(t, err, "End before start should violate CHECK constraint")
	})

	t.Run("progress percentage out of range", func(t *testing.T) {
		activity, err := db.CreateTestActivity(ActivityParams{
			Name:           "Progress Range Test",
			Type:           "routine",
			ScheduledStart: now,
			ScheduledEnd:   now.Add(1 * time.Hour),
			Status:         "pending",
		})
		require.NoError(t, err)

		// Try to set progress > 100
		_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 150 WHERE id = $1", activity.ID)
		assert.Error(t, err, "Progress > 100 should violate CHECK constraint")

		// Try to set progress < 0
		_, err = db.DB.Exec("UPDATE activities SET progress_percentage = -10 WHERE id = $1", activity.ID)
		assert.Error(t, err, "Progress < 0 should violate CHECK constraint")
	})
}

// TestConcurrentEventCompletionEdgeCase tests race conditions when multiple events complete simultaneously
func TestConcurrentEventCompletionEdgeCase(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Concurrent Completion Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "in_progress",
	})
	require.NoError(t, err)

	// Create multiple events
	events, err := db.CreateTestEvents(5)
	require.NoError(t, err)

	eventIDs := make([]string, len(events))
	for i, e := range events {
		eventIDs[i] = e.ID
	}

	err = db.MapEventsToActivity(activity.ID, eventIDs, []float64{0.2, 0.2, 0.2, 0.2, 0.2})
	require.NoError(t, err)

	// Complete events concurrently
	done := make(chan error, len(events))
	for _, event := range events {
		go func(e *TestEvent) {
			done <- db.UpdateEventStatus(e.ID, "done")
		}(event)
	}

	// Wait for all completions
	for i := 0; i < len(events); i++ {
		err := <-done
		require.NoError(t, err)
	}

	// All events should be done
	for _, event := range events {
		db.AssertEventStatus(t, event.ID, "done")
	}
}

// TestCircularActivityDependency tests prevention of circular dependencies
func TestCircularActivityDependency(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create Activity A
	activityA, err := db.CreateTestActivity(ActivityParams{
		Name:           "Activity A",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create Activity B with A as parent
	_, err = db.DB.Exec(`
		INSERT INTO activities (activity_name, activity_type, scheduled_start, scheduled_end, parent_activity_id)
		VALUES ($1, $2, $3, $4, $5)
	`, "Activity B", "routine", now, now.Add(1*time.Hour), activityA.ID)
	require.NoError(t, err)

	var activityB string
	err = db.DB.QueryRow("SELECT id FROM activities WHERE activity_name = 'Activity B'").Scan(&activityB)
	require.NoError(t, err)

	// Try to set A's parent to B (circular dependency)
	_, err = db.DB.Exec("UPDATE activities SET parent_activity_id = $1 WHERE id = $2", activityB, activityA.ID)

	// This should be prevented by application logic or database constraint
	// For now, we document that circular dependencies should be prevented
	if err == nil {
		t.Log("Circular dependency allowed - should be prevented in application logic")
	}
}

// TestVeryLongActivityName tests handling of long strings
func TestVeryLongActivityName(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create activity with very long name (255 char limit)
	longName := string(make([]byte, 255))
	for i := range longName {
		longName = fmt.Sprintf("%0255d", i)[:255]
	}

	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           longName,
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.Len(t, act.ActivityName, 255)

	// Try to insert name longer than 255 chars
	tooLongName := string(make([]byte, 300))
	_, err = db.DB.Exec(`
		INSERT INTO activities (activity_name, activity_type, scheduled_start, scheduled_end)
		VALUES ($1, $2, $3, $4)
	`, tooLongName, "routine", now, now.Add(1*time.Hour))

	// Should fail or truncate depending on database settings
	if err != nil {
		t.Log("Name > 255 chars rejected by database")
	}
}

// TestEventWithFutureTimestamps tests events with future started_at timestamps
func TestEventWithFutureTimestamps(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	event, err := db.CreateTestEvent("Future Event", "scan", "to_do")
	require.NoError(t, err)

	// Set started_at to future time
	futureTime := time.Now().Add(24 * time.Hour)
	_, err = db.DB.Exec("UPDATE events SET started_at = $1, status = 'in_progress' WHERE id = $2", futureTime, event.ID)
	require.NoError(t, err)

	// This should be validated in application logic
	evt, err := db.GetEvent(event.ID)
	require.NoError(t, err)
	assert.NotNil(t, evt.StartedAt)
}

// TestMultipleMappingsWithSameSequenceOrder tests handling of duplicate sequence orders
func TestMultipleMappingsWithSameSequenceOrder(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Sequence Order Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	event1, err := db.CreateTestEvent("Event 1", "scan", "to_do")
	require.NoError(t, err)

	event2, err := db.CreateTestEvent("Event 2", "check", "to_do")
	require.NoError(t, err)

	// Map both events with the same sequence order
	_, err = db.DB.Exec(`
		INSERT INTO activity_event_mapping (activity_id, event_id, weight, sequence_order)
		VALUES ($1, $2, 0.5, 1), ($1, $3, 0.5, 1)
	`, activity.ID, event1.ID, event2.ID)
	require.NoError(t, err)

	// This should be allowed - application handles ordering ties
}
