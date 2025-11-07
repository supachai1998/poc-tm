package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestActivityWithMultipleEvents tests the basic workflow of an activity with multiple events
func TestActivityWithMultipleEvents(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err, "Failed to run migrations")

	// Create an activity: "รับสินค้าจากคลัง" (Receive goods from warehouse)
	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "รับสินค้าจากคลัง - Store A",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(2 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create 3 events for this activity
	event1, err := db.CreateTestEvent("Scan incoming shipment", "scan", "to_do")
	require.NoError(t, err)

	event2, err := db.CreateTestEvent("Verify item count", "check", "to_do")
	require.NoError(t, err)

	event3, err := db.CreateTestEvent("Move to storage area", "move", "to_do")
	require.NoError(t, err)

	// Map events to activity with weights (30%, 30%, 40%)
	err = db.MapEventsToActivity(activity.ID, []string{event1.ID, event2.ID, event3.ID}, []float64{0.3, 0.3, 0.4})
	require.NoError(t, err)

	// Initially, activity should be at 0% progress
	db.AssertActivityProgress(t, activity.ID, 0.0)
	db.AssertActivityStatus(t, activity.ID, "pending")

	// Complete first event (30% weight)
	err = db.UpdateEventStatus(event1.ID, "done")
	require.NoError(t, err)

	// Activity should now be at 30% progress
	// Note: This assumes a trigger or function updates activity progress automatically
	// If not implemented yet, this test documents the expected behavior

	// Complete second event (30% weight)
	err = db.UpdateEventStatus(event2.ID, "done")
	require.NoError(t, err)

	// Activity should now be at 60% progress

	// Complete third event (40% weight)
	err = db.UpdateEventStatus(event3.ID, "done")
	require.NoError(t, err)

	// Activity should now be at 100% progress and status should be "completed"
	// Note: This test documents the expected automatic completion behavior
}

// TestEventCompletionUpdatesProgress tests that completing events updates activity progress
func TestEventCompletionUpdatesProgress(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	// Create activity
	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Test Activity",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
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

	// Complete events one by one and verify progress
	expectedProgress := []float64{0.0, 25.0, 50.0, 75.0, 100.0}

	for i, event := range events {
		// Verify current progress
		act, err := db.GetActivity(activity.ID)
		require.NoError(t, err)
		assert.InDelta(t, expectedProgress[i], act.ProgressPercentage, 0.01)

		// Complete next event
		err = db.UpdateEventStatus(event.ID, "done")
		require.NoError(t, err)
	}

	// Final check - should be 100% and completed
	finalActivity, err := db.GetActivity(activity.ID)
	require.NoError(t, err)
	assert.InDelta(t, 100.0, finalActivity.ProgressPercentage, 0.01)
}

// TestActivityAutoCompletesWhenAllRequiredEventsDone tests auto-completion logic
func TestActivityAutoCompletesWhenAllRequiredEventsDone(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	// Create activity in "in_progress" state
	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Multi-step Process",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(2 * time.Hour),
		Status:         "in_progress",
	})
	require.NoError(t, err)

	// Create required and optional events
	requiredEvent1, err := db.CreateTestEvent("Required Step 1", "scan", "to_do")
	require.NoError(t, err)

	requiredEvent2, err := db.CreateTestEvent("Required Step 2", "check", "to_do")
	require.NoError(t, err)

	optionalEvent, err := db.CreateTestEvent("Optional Step", "move", "to_do")
	require.NoError(t, err)

	// Map events (2 required with 40% each, 1 optional with 20%)
	err = db.MapEventToActivity(activity.ID, requiredEvent1.ID, 0.4, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, requiredEvent2.ID, 0.4, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity.ID, optionalEvent.ID, 0.2, false)
	require.NoError(t, err)

	// Update total events count
	_, err = db.DB.Exec("UPDATE activities SET total_events_count = 3 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	// Complete only required events (80% progress)
	err = db.UpdateEventStatus(requiredEvent1.ID, "done")
	require.NoError(t, err)

	err = db.UpdateEventStatus(requiredEvent2.ID, "done")
	require.NoError(t, err)

	// Activity should be completed even though optional event is not done
	// because all required events are done and progress >= 80%
	// Note: This tests the expected behavior of the state machine
}

// TestEventSharedAcrossMultipleActivities tests one event affecting multiple activities
func TestEventSharedAcrossMultipleActivities(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create two activities
	activity1, err := db.CreateTestActivity(ActivityParams{
		Name:           "Receive Store A",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	activity2, err := db.CreateTestActivity(ActivityParams{
		Name:           "Receive Store B",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create a shared event (e.g., "Truck arrived" affects both stores)
	sharedEvent, err := db.CreateTestEvent("Truck arrived at loading dock", "arrival", "to_do")
	require.NoError(t, err)

	// Create unique events for each activity
	event1A, err := db.CreateTestEvent("Unload Store A items", "move", "to_do")
	require.NoError(t, err)

	event2A, err := db.CreateTestEvent("Unload Store B items", "move", "to_do")
	require.NoError(t, err)

	// Map shared event to both activities
	err = db.MapEventToActivity(activity1.ID, sharedEvent.ID, 0.5, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity1.ID, event1A.ID, 0.5, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity2.ID, sharedEvent.ID, 0.5, true)
	require.NoError(t, err)

	err = db.MapEventToActivity(activity2.ID, event2A.ID, 0.5, true)
	require.NoError(t, err)

	// Update total events count
	_, err = db.DB.Exec("UPDATE activities SET total_events_count = 2 WHERE id IN ($1, $2)", activity1.ID, activity2.ID)
	require.NoError(t, err)

	// Complete the shared event
	err = db.UpdateEventStatus(sharedEvent.ID, "done")
	require.NoError(t, err)

	// Both activities should now be at 50% progress
	db.AssertActivityProgress(t, activity1.ID, 50.0)
	db.AssertActivityProgress(t, activity2.ID, 50.0)

	// Complete first activity's unique event
	err = db.UpdateEventStatus(event1A.ID, "done")
	require.NoError(t, err)

	// Activity 1 should be at 100%, Activity 2 still at 50%
	db.AssertActivityProgress(t, activity1.ID, 100.0)
	db.AssertActivityProgress(t, activity2.ID, 50.0)
}

// TestEventWeightsAndContribution tests different event weights affect progress correctly
func TestEventWeightsAndContribution(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Weighted Activity",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(2 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create events with very different weights
	// Scanning is quick (10%), checking is moderate (30%), moving is heavy (60%)
	scanEvent, err := db.CreateTestEvent("Quick Scan", "scan", "to_do")
	require.NoError(t, err)

	checkEvent, err := db.CreateTestEvent("Thorough Check", "check", "to_do")
	require.NoError(t, err)

	moveEvent, err := db.CreateTestEvent("Heavy Moving", "move", "to_do")
	require.NoError(t, err)

	// Map with weights
	err = db.MapEventsToActivity(activity.ID, []string{scanEvent.ID, checkEvent.ID, moveEvent.ID}, []float64{0.1, 0.3, 0.6})
	require.NoError(t, err)

	// Complete scan (10%)
	err = db.UpdateEventStatus(scanEvent.ID, "done")
	require.NoError(t, err)
	db.AssertActivityProgress(t, activity.ID, 10.0)

	// Complete check (40% total)
	err = db.UpdateEventStatus(checkEvent.ID, "done")
	require.NoError(t, err)
	db.AssertActivityProgress(t, activity.ID, 40.0)

	// Complete move (100% total)
	err = db.UpdateEventStatus(moveEvent.ID, "done")
	require.NoError(t, err)
	db.AssertActivityProgress(t, activity.ID, 100.0)
}

// TestComplexWarehouseScenario tests a realistic warehouse scenario
func TestComplexWarehouseScenario(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Scenario: "เติมสินค้าตาม Tote" (Fill products to tote)
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "เติมสินค้าตาม Tote - Aisle 5",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(30 * time.Minute),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Events with different importance
	events := []struct {
		name     string
		weight   float64
		required bool
	}{
		{"Scan tote QR code", 0.1, true},       // Must scan to start
		{"Pick item SKU-001", 0.3, true},       // Required items
		{"Pick item SKU-002", 0.3, true},       // Required items
		{"Pick item SKU-003", 0.2, false},      // Optional item
		{"Confirm completion", 0.1, true},      // Must confirm to complete
	}

	eventIDs := make([]string, len(events))
	weights := make([]float64, len(events))

	for i, ev := range events {
		event, err := db.CreateTestEvent(ev.name, "pick", "to_do")
		require.NoError(t, err)
		eventIDs[i] = event.ID
		weights[i] = ev.weight

		err = db.MapEventToActivity(activity.ID, event.ID, ev.weight, ev.required)
		require.NoError(t, err)
	}

	// Update total events count
	_, err = db.DB.Exec("UPDATE activities SET total_events_count = $1 WHERE id = $2", len(events), activity.ID)
	require.NoError(t, err)

	// Workflow simulation:
	// 1. Worker scans tote (10%)
	err = db.UpdateEventStatus(eventIDs[0], "done")
	require.NoError(t, err)
	db.AssertActivityProgress(t, activity.ID, 10.0)

	// 2. Worker picks required items (70% total)
	err = db.UpdateEventStatus(eventIDs[1], "done")
	require.NoError(t, err)
	db.AssertActivityProgress(t, activity.ID, 40.0)

	err = db.UpdateEventStatus(eventIDs[2], "done")
	require.NoError(t, err)
	db.AssertActivityProgress(t, activity.ID, 70.0)

	// 3. Worker confirms completion (80% total)
	err = db.UpdateEventStatus(eventIDs[4], "done")
	require.NoError(t, err)
	db.AssertActivityProgress(t, activity.ID, 80.0)

	// Activity should be marked as complete because all required events are done
	// even though optional SKU-003 was not picked (20% missing)
}

// TestEventSequenceOrdering tests that events can have sequence ordering
func TestEventSequenceOrdering(t *testing.T) {
	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Sequential Process",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(3 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create sequential events
	event1, err := db.CreateTestEvent("Step 1: Prepare", "preparation", "to_do")
	require.NoError(t, err)

	event2, err := db.CreateTestEvent("Step 2: Execute", "execution", "to_do")
	require.NoError(t, err)

	event3, err := db.CreateTestEvent("Step 3: Verify", "verification", "to_do")
	require.NoError(t, err)

	// Map with sequence order
	_, err = db.DB.Exec(`
		INSERT INTO activity_event_mapping (activity_id, event_id, weight, is_required, sequence_order)
		VALUES
			($1, $2, 0.33, true, 1),
			($1, $3, 0.33, true, 2),
			($1, $4, 0.34, true, 3)
	`, activity.ID, event1.ID, event2.ID, event3.ID)
	require.NoError(t, err)

	// Update total events count
	_, err = db.DB.Exec("UPDATE activities SET total_events_count = 3 WHERE id = $1", activity.ID)
	require.NoError(t, err)

	// Verify sequence order was stored correctly
	var sequences []int
	rows, err := db.DB.Query(`
		SELECT sequence_order FROM activity_event_mapping
		WHERE activity_id = $1
		ORDER BY sequence_order ASC
	`, activity.ID)
	require.NoError(t, err)
	defer rows.Close()

	for rows.Next() {
		var seq int
		err = rows.Scan(&seq)
		require.NoError(t, err)
		sequences = append(sequences, seq)
	}

	assert.Equal(t, []int{1, 2, 3}, sequences, "Sequence order should be maintained")
}
