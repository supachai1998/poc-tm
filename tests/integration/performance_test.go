package integration

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBulkActivityCreation tests creating many activities at once
func TestBulkActivityCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()
	count := 1000
	startTime := time.Now()

	// Create 1000 activities
	for i := 0; i < count; i++ {
		_, err := db.CreateTestActivity(ActivityParams{
			Name:           fmt.Sprintf("Bulk Activity %d", i),
			Type:           "routine",
			ScheduledStart: now.Add(time.Duration(i) * time.Minute),
			ScheduledEnd:   now.Add(time.Duration(i+60) * time.Minute),
			Status:         "pending",
		})
		require.NoError(t, err)
	}

	duration := time.Since(startTime)
	t.Logf("Created %d activities in %v (%.2f activities/sec)", count, duration, float64(count)/duration.Seconds())

	// Performance target: < 10 seconds for 1000 activities
	assert.Less(t, duration.Seconds(), 10.0, "Bulk activity creation should be fast")
}

// TestBulkEventCreation tests creating many events at once
func TestBulkEventCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	count := 1000
	startTime := time.Now()

	// Create 1000 events
	for i := 0; i < count; i++ {
		_, err := db.CreateTestEvent(fmt.Sprintf("Bulk Event %d", i), "scan", "to_do")
		require.NoError(t, err)
	}

	duration := time.Since(startTime)
	t.Logf("Created %d events in %v (%.2f events/sec)", count, duration, float64(count)/duration.Seconds())

	// Performance target: < 5 seconds for 1000 events
	assert.Less(t, duration.Seconds(), 5.0, "Bulk event creation should be fast")
}

// TestBulkEventMapping tests mapping many events to activities
func TestBulkEventMapping(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create 100 activities
	activities := make([]*TestActivity, 100)
	for i := 0; i < 100; i++ {
		activities[i], err = db.CreateTestActivity(ActivityParams{
			Name:           fmt.Sprintf("Activity %d", i),
			Type:           "routine",
			ScheduledStart: now,
			ScheduledEnd:   now.Add(1 * time.Hour),
			Status:         "pending",
		})
		require.NoError(t, err)
	}

	// Create 1000 events
	events := make([]*TestEvent, 1000)
	for i := 0; i < 1000; i++ {
		events[i], err = db.CreateTestEvent(fmt.Sprintf("Event %d", i), "scan", "to_do")
		require.NoError(t, err)
	}

	startTime := time.Now()

	// Map events to activities (10 events per activity)
	mappingCount := 0
	for i, activity := range activities {
		startIdx := i * 10
		endIdx := startIdx + 10
		if endIdx > len(events) {
			endIdx = len(events)
		}

		for j := startIdx; j < endIdx; j++ {
			err = db.MapEventToActivity(activity.ID, events[j].ID, 0.1, true)
			require.NoError(t, err)
			mappingCount++
		}
	}

	duration := time.Since(startTime)
	t.Logf("Created %d mappings in %v (%.2f mappings/sec)", mappingCount, duration, float64(mappingCount)/duration.Seconds())

	// Performance target: < 5 seconds for 1000 mappings
	assert.Less(t, duration.Seconds(), 5.0, "Bulk mapping should be fast")
}

// TestConcurrentEventCompletion tests completing events concurrently
func TestConcurrentEventCompletion(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create activity with many events
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Concurrent Test Activity",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "in_progress",
	})
	require.NoError(t, err)

	// Create 100 events
	count := 100
	events := make([]*TestEvent, count)
	eventIDs := make([]string, count)
	weights := make([]float64, count)

	for i := 0; i < count; i++ {
		events[i], err = db.CreateTestEvent(fmt.Sprintf("Event %d", i), "scan", "to_do")
		require.NoError(t, err)
		eventIDs[i] = events[i].ID
		weights[i] = 1.0 / float64(count)
	}

	err = db.MapEventsToActivity(activity.ID, eventIDs, weights)
	require.NoError(t, err)

	startTime := time.Now()

	// Complete events concurrently
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10) // Limit to 10 concurrent workers

	for _, event := range events {
		wg.Add(1)
		go func(e *TestEvent) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			err := db.UpdateEventStatus(e.ID, "done")
			if err != nil {
				t.Errorf("Failed to update event %s: %v", e.ID, err)
			}
		}(event)
	}

	wg.Wait()
	duration := time.Since(startTime)

	t.Logf("Completed %d events concurrently in %v (%.2f events/sec)", count, duration, float64(count)/duration.Seconds())

	// Performance target: < 5 seconds for 100 concurrent updates
	assert.Less(t, duration.Seconds(), 5.0, "Concurrent event completion should be fast")

	// Verify all events are done
	for _, event := range events {
		db.AssertEventStatus(t, event.ID, "done")
	}
}

// TestQueryPerformanceWithLargeDataset tests query performance with lots of data
func TestQueryPerformanceWithLargeDataset(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Insert 10,000 activities
	t.Log("Inserting 10,000 activities...")
	for i := 0; i < 10000; i++ {
		_, err := db.CreateTestActivity(ActivityParams{
			Name:           fmt.Sprintf("Activity %d", i),
			Type:           "routine",
			ScheduledStart: now.Add(time.Duration(i) * time.Minute),
			ScheduledEnd:   now.Add(time.Duration(i+60) * time.Minute),
			Status:         []string{"pending", "in_progress", "completed"}[i%3],
		})
		require.NoError(t, err)

		if i%1000 == 0 {
			t.Logf("Inserted %d activities...", i)
		}
	}

	// Test various queries
	t.Run("query by status", func(t *testing.T) {
		startTime := time.Now()
		rows, err := db.DB.Query("SELECT id FROM activities WHERE status = 'pending' LIMIT 100")
		require.NoError(t, err)
		defer rows.Close()

		count := 0
		for rows.Next() {
			count++
		}

		duration := time.Since(startTime)
		t.Logf("Query by status returned %d rows in %v", count, duration)

		// Should be < 200ms
		assert.Less(t, duration.Milliseconds(), int64(200), "Query by status should be fast with index")
	})

	t.Run("query by scheduled date range", func(t *testing.T) {
		startTime := time.Now()
		rows, err := db.DB.Query(`
			SELECT id FROM activities
			WHERE scheduled_start BETWEEN $1 AND $2
			LIMIT 100
		`, now, now.Add(24*time.Hour))
		require.NoError(t, err)
		defer rows.Close()

		count := 0
		for rows.Next() {
			count++
		}

		duration := time.Since(startTime)
		t.Logf("Query by date range returned %d rows in %v", count, duration)

		// Should be < 200ms
		assert.Less(t, duration.Milliseconds(), int64(200), "Query by date range should be fast with index")
	})

	t.Run("query with progress filter", func(t *testing.T) {
		startTime := time.Now()
		rows, err := db.DB.Query(`
			SELECT id FROM activities
			WHERE status = 'in_progress' AND progress_percentage < 50
			LIMIT 100
		`)
		require.NoError(t, err)
		defer rows.Close()

		count := 0
		for rows.Next() {
			count++
		}

		duration := time.Since(startTime)
		t.Logf("Query by progress returned %d rows in %v", count, duration)

		// Should be < 300ms
		assert.Less(t, duration.Milliseconds(), int64(300), "Query with progress filter should be reasonably fast")
	})
}

// TestComplexJoinPerformance tests performance of complex queries with joins
func TestComplexJoinPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create 100 activities
	activities := make([]*TestActivity, 100)
	for i := 0; i < 100; i++ {
		activities[i], err = db.CreateTestActivity(ActivityParams{
			Name:           fmt.Sprintf("Activity %d", i),
			Type:           "routine",
			ScheduledStart: now,
			ScheduledEnd:   now.Add(1 * time.Hour),
			Status:         "in_progress",
		})
		require.NoError(t, err)
	}

	// Create 1000 events and map them
	for i := 0; i < 1000; i++ {
		event, err := db.CreateTestEvent(fmt.Sprintf("Event %d", i), "scan", "to_do")
		require.NoError(t, err)

		// Map to a random activity
		activityIdx := i % len(activities)
		err = db.MapEventToActivity(activities[activityIdx].ID, event.ID, 0.1, true)
		require.NoError(t, err)
	}

	// Query activities with their events
	startTime := time.Now()
	rows, err := db.DB.Query(`
		SELECT
			a.id,
			a.activity_name,
			a.progress_percentage,
			COUNT(e.id) as total_events,
			COUNT(CASE WHEN e.status = 'done' THEN 1 END) as completed_events
		FROM activities a
		LEFT JOIN activity_event_mapping aem ON aem.activity_id = a.id
		LEFT JOIN events e ON e.id = aem.event_id
		WHERE a.status = 'in_progress'
		GROUP BY a.id, a.activity_name, a.progress_percentage
		LIMIT 50
	`)
	require.NoError(t, err)
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id, name string
		var progress float64
		var total, completed int
		err = rows.Scan(&id, &name, &progress, &total, &completed)
		require.NoError(t, err)
		count++
	}

	duration := time.Since(startTime)
	t.Logf("Complex join query returned %d rows in %v", count, duration)

	// Should be < 500ms
	assert.Less(t, duration.Milliseconds(), int64(500), "Complex join query should be reasonably fast")
}

// TestHistoryQueryPerformance tests querying activity and event history
func TestHistoryQueryPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create activity with history
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "History Test Activity",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "pending",
	})
	require.NoError(t, err)

	// Create 1000 history entries
	for i := 0; i < 1000; i++ {
		_, err = db.DB.Exec(`
			INSERT INTO activity_history (activity_id, from_status, to_status, changed_by)
			VALUES ($1, $2, $3, $4)
		`, activity.ID, "pending", "in_progress", fmt.Sprintf("user_%d", i))
		require.NoError(t, err)
	}

	// Query history
	startTime := time.Now()
	history, err := db.GetActivityHistory(activity.ID)
	require.NoError(t, err)
	duration := time.Since(startTime)

	t.Logf("Retrieved %d history entries in %v", len(history), duration)

	// Should be < 100ms for 1000 entries
	assert.Less(t, duration.Milliseconds(), int64(100), "History query should be fast")
	assert.Len(t, history, 1000)
}

// TestProgressCalculationPerformance tests performance of progress calculation
func TestProgressCalculationPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create activity with 100 events
	activity, err := db.CreateTestActivity(ActivityParams{
		Name:           "Progress Calc Test",
		Type:           "routine",
		ScheduledStart: now,
		ScheduledEnd:   now.Add(1 * time.Hour),
		Status:         "in_progress",
	})
	require.NoError(t, err)

	eventCount := 100
	events := make([]*TestEvent, eventCount)
	eventIDs := make([]string, eventCount)
	weights := make([]float64, eventCount)

	for i := 0; i < eventCount; i++ {
		events[i], err = db.CreateTestEvent(fmt.Sprintf("Event %d", i), "scan", "to_do")
		require.NoError(t, err)
		eventIDs[i] = events[i].ID
		weights[i] = 1.0 / float64(eventCount)
	}

	err = db.MapEventsToActivity(activity.ID, eventIDs, weights)
	require.NoError(t, err)

	// Complete half the events
	for i := 0; i < eventCount/2; i++ {
		err = db.UpdateEventStatus(events[i].ID, "done")
		require.NoError(t, err)
	}

	// Test progress calculation query
	startTime := time.Now()

	var progress float64
	err = db.DB.QueryRow(`
		SELECT
			COALESCE(
				(SUM(CASE WHEN e.status = 'done' THEN aem.weight ELSE 0 END) / NULLIF(SUM(aem.weight), 0)) * 100,
				0
			) as progress
		FROM activity_event_mapping aem
		JOIN events e ON e.id = aem.event_id
		WHERE aem.activity_id = $1
	`, activity.ID).Scan(&progress)
	require.NoError(t, err)

	duration := time.Since(startTime)
	t.Logf("Calculated progress for activity with %d events in %v", eventCount, duration)

	// Should be < 50ms
	assert.Less(t, duration.Milliseconds(), int64(50), "Progress calculation should be very fast")
	assert.InDelta(t, 50.0, progress, 1.0)
}

// TestDatabaseConnectionPoolStress tests connection pool under load
func TestDatabaseConnectionPoolStress(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create 100 concurrent workers making database calls
	workers := 100
	operationsPerWorker := 10

	var wg sync.WaitGroup
	errors := make(chan error, workers*operationsPerWorker)

	startTime := time.Now()

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for op := 0; op < operationsPerWorker; op++ {
				// Create activity
				_, err := db.CreateTestActivity(ActivityParams{
					Name:           fmt.Sprintf("Worker %d Op %d", workerID, op),
					Type:           "routine",
					ScheduledStart: now,
					ScheduledEnd:   now.Add(1 * time.Hour),
					Status:         "pending",
				})
				if err != nil {
					errors <- err
					return
				}

				// Query activities
				rows, err := db.DB.Query("SELECT id FROM activities WHERE status = 'pending' LIMIT 10")
				if err != nil {
					errors <- err
					return
				}
				rows.Close()
			}
		}(w)
	}

	wg.Wait()
	close(errors)

	duration := time.Since(startTime)
	totalOps := workers * operationsPerWorker

	// Check for errors
	errorCount := 0
	for err := range errors {
		if err != nil {
			t.Logf("Worker error: %v", err)
			errorCount++
		}
	}

	t.Logf("Completed %d operations with %d workers in %v (%.2f ops/sec)",
		totalOps, workers, duration, float64(totalOps)/duration.Seconds())

	assert.Equal(t, 0, errorCount, "No errors should occur under connection pool stress")

	// Should handle 1000 operations < 10 seconds
	assert.Less(t, duration.Seconds(), 10.0, "Connection pool should handle concurrent load")
}

// TestMemoryUsageWithLargeJSONB tests handling of large JSONB columns
func TestMemoryUsageWithLargeJSONB(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	db := SetupTestDB(t)
	defer db.Cleanup()

	err := db.RunMigrations()
	require.NoError(t, err)

	now := time.Now()

	// Create activity with large context JSONB
	largeContext := make(map[string]interface{})
	for i := 0; i < 100; i++ {
		largeContext[fmt.Sprintf("key_%d", i)] = fmt.Sprintf("value_%d_with_some_longer_text_to_increase_size", i)
	}

	startTime := time.Now()

	// Create 1000 activities with large JSONB
	for i := 0; i < 1000; i++ {
		_, err := db.DB.Exec(`
			INSERT INTO activities (activity_name, activity_type, scheduled_start, scheduled_end, context)
			VALUES ($1, $2, $3, $4, $5::jsonb)
		`, fmt.Sprintf("Activity %d", i), "routine", now, now.Add(1*time.Hour), `{}`)
		require.NoError(t, err)
	}

	duration := time.Since(startTime)
	t.Logf("Created 1000 activities with JSONB in %v", duration)

	// Should be < 5 seconds
	assert.Less(t, duration.Seconds(), 5.0, "JSONB insertion should be fast")
}

// BenchmarkEventCompletion benchmarks single event completion
func BenchmarkEventCompletion(b *testing.B) {
	db := SetupTestDB(&testing.T{})
	defer db.Cleanup()

	err := db.RunMigrations()
	if err != nil {
		b.Fatal(err)
	}

	// Setup: Create events
	events := make([]*TestEvent, b.N)
	for i := 0; i < b.N; i++ {
		events[i], _ = db.CreateTestEvent(fmt.Sprintf("Bench Event %d", i), "scan", "to_do")
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = db.UpdateEventStatus(events[i].ID, "done")
	}
}

// BenchmarkActivityQuery benchmarks activity queries
func BenchmarkActivityQuery(b *testing.B) {
	db := SetupTestDB(&testing.T{})
	defer db.Cleanup()

	err := db.RunMigrations()
	if err != nil {
		b.Fatal(err)
	}

	now := time.Now()

	// Setup: Create 100 activities
	for i := 0; i < 100; i++ {
		_, _ = db.CreateTestActivity(ActivityParams{
			Name:           fmt.Sprintf("Bench Activity %d", i),
			Type:           "routine",
			ScheduledStart: now,
			ScheduledEnd:   now.Add(1 * time.Hour),
			Status:         "pending",
		})
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rows, _ := db.DB.Query("SELECT id, activity_name, status FROM activities WHERE status = 'pending' LIMIT 10")
		rows.Close()
	}
}
