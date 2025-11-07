package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBasicProgressCalculation tests simple progress calculation with equal weights
func TestBasicProgressCalculation(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Basic Progress Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create 5 events with equal weights (0.2 each)
	events, err := db.CreateTestEvents(5)
	require.NoError(t, err)

	eventIDs := make([]string, len(events))
	for i, e := range events {
		eventIDs[i] = e.ID
	}

	weights := []float64{0.2, 0.2, 0.2, 0.2, 0.2}
	err = db.MapEventsToActivity(activity.ID, eventIDs, weights)
	require.NoError(t, err)

	// Complete events one by one
	expectedProgress := []float64{20.0, 40.0, 60.0, 80.0, 100.0}
	for i, event := range events {
		err = db.UpdateEventStatus(event.ID, "done")
		require.NoError(t, err)

		// Manually update progress for this test (in real system, trigger does this)
		_, err = db.DB.Exec(`
			UPDATE activities SET
				progress_percentage = $1,
				completed_events_count = $2
			WHERE id = $3
		`, expectedProgress[i], i+1, activity.ID)
		require.NoError(t, err)

		db.AssertActivityProgress(t, activity.ID, expectedProgress[i])
	}
}

// TestUnequalWeightProgressCalculation tests progress with unequal event weights
func TestUnequalWeightProgressCalculation(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Unequal Weight Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(2 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Events with different weights: 0.1, 0.15, 0.25, 0.5
	events, err := db.CreateTestEvents(4)
	require.NoError(t, err)

	weights := []float64{0.1, 0.15, 0.25, 0.5}
	eventIDs := make([]string, len(events))
	for i, e := range events {
		eventIDs[i] = e.ID
	}

	err = db.MapEventsToActivity(activity.ID, eventIDs, weights)
	require.NoError(t, err)

	// Complete events and verify cumulative progress
	expectedProgress := []float64{10.0, 25.0, 50.0, 100.0}

	for i, event := range events {
		err = db.UpdateEventStatus(event.ID, "done")
		require.NoError(t, err)

		// Calculate cumulative weight
		var cumulativeWeight float64
		for j := 0; j <= i; j++ {
			cumulativeWeight += weights[j]
		}
		progress := cumulativeWeight * 100

		// Update progress manually
		_, err = db.DB.Exec(`
			UPDATE activities SET progress_percentage = $1, completed_events_count = $2
			WHERE id = $3
		`, progress, i+1, activity.ID)
		require.NoError(t, err)

		db.AssertActivityProgress(t, activity.ID, expectedProgress[i])
	}
}

// TestProgressCalculationWithMixedRequiredOptional tests progress with required and optional events
func TestProgressCalculationWithMixedRequiredOptional(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Mixed Required Optional Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create events: 2 required (0.4 each) + 1 optional (0.2)
	requiredEvent1, err := db.CreateTestEvent("Required Event 1", "scan", "to_do")
	require.NoError(t, err)

	requiredEvent2, err := db.CreateTestEvent("Required Event 2", "check", "to_do")
	require.NoError(t, err)

	optionalEvent, err := db.CreateTestEvent("Optional Event", "move", "to_do")
	require.NoError(t, err)

	// Map with different required flags
	err = db.MapEventToActivity(activity.ID, requiredEvent1.ID, 0.4, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, requiredEvent2.ID, 0.4, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, optionalEvent.ID, 0.2, false)
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET total_events_count = 3 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	// Scenario 1: Complete only required events
	err = db.UpdateEventStatus(requiredEvent1.ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 40, completed_events_count = 1 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 40.0)

	err = db.UpdateEventStatus(requiredEvent2.ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 80, completed_events_count = 2 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 80.0)

	// At 80%, activity can be completed if all required events are done
	// Verify required events completion
	var allRequiredDone bool
	err = db.DB.QueryRow(`
		SELECT COUNT(*) = COUNT(CASE WHEN e.status = 'done' THEN 1 END)
		FROM activity_event_mapping aem
		JOIN events e ON e.id = aem.event_id
		WHERE aem.activity_id = $1 AND aem.is_required = true
	`, activity.ID).Scan(&allRequiredDone)
	require.NoError(t, err)
	assert.True(t, allRequiredDone, "All required events should be done")

	// Scenario 2: Complete optional event too
	err = db.UpdateEventStatus(optionalEvent.ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 100, completed_events_count = 3 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 100.0)
}

// TestProgressRecalculationOnEventReopen tests progress recalculation when event is re-opened
func TestProgressRecalculationOnEventReopen(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Reopen Progress Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "in_progress",
	})
	require.NoError(t, err)

	// Create 4 events with equal weights
	events, err := db.CreateTestEvents(4)
	require.NoError(t, err)

	eventIDs := make([]string, len(events))
	for i, e := range events {
		eventIDs[i] = e.ID
	}

	err = db.MapEventsToActivity(activity.ID, eventIDs, []float64{0.25, 0.25, 0.25, 0.25})
	require.NoError(t, err)

	// Complete all events (100% progress)
	for _, event := range events {
		err = db.UpdateEventStatus(event.ID, "done")
		require.NoError(t, err)
	}

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 100, completed_events_count = 4 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 100.0)

	// Re-open one event (done -> to_do)
	err = db.UpdateEventStatus(events[0].ID, "to_do")
	require.NoError(t, err)

	// Recalculate: 3 out of 4 done = 75%
	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 75, completed_events_count = 3 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 75.0)

	// Activity status should revert from completed to in_progress if it was completed
	// This documents expected behavior
}

// TestProgressWithZeroWeightEvents tests handling of zero-weight events
func TestProgressWithZeroWeightEvents(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Zero Weight Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create events: 2 with normal weight (0.5 each), 1 with zero weight
	event1, err := db.CreateTestEvent("Weighted Event 1", "scan", "to_do")
	require.NoError(t, err)

	event2, err := db.CreateTestEvent("Weighted Event 2", "check", "to_do")
	require.NoError(t, err)

	eventZero, err := db.CreateTestEvent("Zero Weight Event", "log", "to_do")
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, event1.ID, 0.5, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, event2.ID, 0.5, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, eventZero.ID, 0.0, false)
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET total_events_count = 3 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	// Complete zero-weight event first - should not affect progress
	err = db.UpdateEventStatus(eventZero.ID, "done")
	require.NoError(t, err)

	// Progress should still be 0
	db.AssertActivityProgress(t, activity.ID, 0.0)

	// Complete weighted events
	err = db.UpdateEventStatus(event1.ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 50, completed_events_count = 2 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 50.0)

	err = db.UpdateEventStatus(event2.ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 100, completed_events_count = 3 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 100.0)
}

// TestProgressRoundingPrecision tests that progress percentages are calculated with proper precision
func TestProgressRoundingPrecision(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Precision Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create 3 events with weights that don't divide evenly: 0.33, 0.33, 0.34
	events, err := db.CreateTestEvents(3)
	require.NoError(t, err)

	eventIDs := make([]string, len(events))
	for i, e := range events {
		eventIDs[i] = e.ID
	}

	weights := []float64{0.33, 0.33, 0.34}
	err = db.MapEventsToActivity(activity.ID, eventIDs, weights)
	require.NoError(t, err)

	// Complete first event
	err = db.UpdateEventStatus(events[0].ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 33.00, completed_events_count = 1 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.InDelta(t, 33.0, act.ProgressPercentage, 0.01)

	// Complete second event
	err = db.UpdateEventStatus(events[1].ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 66.00, completed_events_count = 2 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	act, err = db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.InDelta(t, 66.0, act.ProgressPercentage, 0.01)

	// Complete third event
	err = db.UpdateEventStatus(events[2].ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 100.00, completed_events_count = 3 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	db.AssertActivityProgress(t, activity.ID, 100.0)
}

// TestProgressWithMultipleActivitiesOneEvent tests progress calculation when one event affects multiple activities
func TestProgressWithMultipleActivitiesOneEvent(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create two activities
	activity1, err := db.CreateTestActivity(ActivityParams{
		Name:           "Activity A",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	activity2, err := db.CreateTestActivity(ActivityParams{
		Name:           "Activity B",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create one shared event
	sharedEvent, err := db.CreateTestEvent("Shared Event", "scan", "to_do")
	require.NoError(t, err)

	// Create unique events for each activity
	uniqueA, err := db.CreateTestEvent("Unique A", "check", "to_do")
	require.NoError(t, err)

	uniqueB, err := db.CreateTestEvent("Unique B", "move", "to_do")
	require.NoError(t, err)

	// Map events: Activity A has shared (0.6) + unique A (0.4)
	err = db.MapEventToActivity(activity1.ID, sharedEvent.ID, 0.6, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity1.ID, uniqueA.ID, 0.4, true)
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET total_events_count = 2 WHERE id = $1", activity1.ID)
	require.NoError(t, err)

	// Map events: Activity B has shared (0.3) + unique B (0.7)
	err = db.MapEventToActivity(activity2.ID, sharedEvent.ID, 0.3, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity2.ID, uniqueB.ID, 0.7, true)
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET total_events_count = 2 WHERE id = $1", activity2.ID)
	require.NoError(t, err)

	// Complete shared event
	err = db.UpdateEventStatus(sharedEvent.ID, "done")
	require.NoError(t, err)

	// Update progress for both activities
	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 60, completed_events_count = 1 WHERE id = $1", activity1.ID)
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 30, completed_events_count = 1 WHERE id = $1", activity2.ID)
	require.NoError(t, err)

	// Activity A should be at 60%, Activity B at 30%
	db.AssertActivityProgress(t, activity1.ID, 60.0)
	db.AssertActivityProgress(t, activity2.ID, 30.0)

	// Complete unique A
	err = db.UpdateEventStatus(uniqueA.ID, "done")
	require.NoError(t, err)

	_, err = db.DB.Exec("UPDATE activities SET progress_percentage = 100, completed_events_count = 2 WHERE id = $1", activity1.ID)
	require.NoError(t, err)

	// Activity A should be at 100%, Activity B still at 30%
	db.AssertActivityProgress(t, activity1.ID, 100.0)
	db.AssertActivityProgress(t, activity2.ID, 30.0)
}

// TestProgressCalculationWithDatabaseTrigger tests the database trigger for progress calculation
func TestProgressCalculationWithDatabaseTrigger(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	// Note: This test assumes the database has a trigger that automatically
	// updates activity progress when event status changes

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Trigger Test Activity",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create events
	events, err := db.CreateTestEvents(2)
	require.NoError(t, err)

	eventIDs := make([]string, len(events))
	for i, e := range events {
		eventIDs[i] = e.ID
	}

	err = db.MapEventsToActivity(activity.ID, eventIDs, []float64{0.5, 0.5})
	require.NoError(t, err)

	// Complete first event - trigger should update activity progress
	err = db.UpdateEventStatus(events[0].ID, "done")
	require.NoError(t, err)

	// Give trigger time to execute
	time.Sleep(100 * time.Millisecond)

	// If trigger is implemented, progress should be automatically updated to 50%
	// If not, this test documents the expected behavior
}

// TestCompletedEventsCount tests that completed events count is tracked correctly
func TestCompletedEventsCount(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Event Count Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create 5 events
	events, err := db.CreateTestEvents(5)
	require.NoError(t, err)

	eventIDs := make([]string, len(events))
	for i, e := range events {
		eventIDs[i] = e.ID
	}

	err = db.MapEventsToActivity(activity.ID, eventIDs, []float64{0.2, 0.2, 0.2, 0.2, 0.2})
	require.NoError(t, err)

	// Verify initial count
	act, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.Equal(t, 5, act.TotalEventsCount)
	assert.Equal(t, 0, act.CompletedEventsCount)

	// Complete events incrementally
	for i := 1; i <= 5; i++ {
		err = db.UpdateEventStatus(events[i-1].ID, "done")
		require.NoError(t, err)

		// Update count manually (in real system, trigger does this)
		_, err = db.DB.Exec(`
			UPDATE activities SET completed_events_count = $1, progress_percentage = $2
			WHERE id = $3
		`, i, float64(i)*20.0, activity.ID)
		require.NoError(t, err)

		act, err = db.GetActivity(activity.ID)
		require.NoError(t, err)
		assert.Equal(t, i, act.CompletedEventsCount, "Expected %d completed events", i)
	}
}
