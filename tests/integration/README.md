# Integration Tests for MVP Activity Tracking System

This directory contains comprehensive integration tests for the event-driven activity tracking system with many-to-many relationships between activities and events.

## Test Coverage

### 1. Activity-Event Workflow Tests (`activity_event_workflow_test.go`)
Tests the core workflow of activities with multiple events:
- Creating activities with multiple events
- Event completion updates activity progress
- Activity auto-completion when all required events are done
- Events shared across multiple activities
- Event weights and contribution calculation
- Complex warehouse scenarios (Thai language support)
- Event sequence ordering

**Key Test Cases:**
- `TestActivityWithMultipleEvents` - Basic 3-event workflow
- `TestEventSharedAcrossMultipleActivities` - One event affecting multiple activities
- `TestEventWeightsAndContribution` - Different weight importance
- `TestComplexWarehouseScenario` - Real warehouse scenario with required/optional events

### 2. State Transitions Tests (`state_transitions_test.go`)
Tests state machine validation and transitions:
- Valid and invalid activity state transitions
- Valid and invalid event state transitions
- State transition history recording
- Event transitions triggering activity transitions
- Concurrent update handling
- SLA status transitions
- Event re-opening and progress reversion
- Force transition for admin overrides

**Key Test Cases:**
- `TestValidActivityStateTransitions` - All valid/invalid activity transitions
- `TestValidEventStateTransitions` - All valid/invalid event transitions
- `TestEventTriggersActivityTransition` - Event causing activity state change
- `TestActivitySLAStatusTransitions` - SLA status lifecycle

### 3. Progress Calculation Tests (`progress_calculation_test.go`)
Tests progress calculation logic:
- Basic progress with equal weights
- Unequal weight progress calculation
- Required vs optional events
- Progress recalculation on event re-open
- Zero-weight events handling
- Progress rounding and precision
- Multiple activities sharing one event
- Database trigger for automatic calculation

**Key Test Cases:**
- `TestBasicProgressCalculation` - Simple equal weight scenario
- `TestUnequalWeightProgressCalculation` - Complex weight distribution
- `TestProgressCalculationWithMixedRequiredOptional` - Required/optional mix
- `TestProgressWithMultipleActivitiesOneEvent` - Shared event progress impact

### 4. Edge Cases Tests (`edge_cases_test.go`)
Tests error handling and boundary conditions:
- Activity with no events
- Event not mapped to any activity
- Cascade delete behavior
- Duplicate event mappings
- Invalid weight values
- Progress over 100%
- SLA breach scenarios
- NULL and empty values
- Constraint violations
- Concurrent event completion
- Circular dependencies
- Very long strings
- Future timestamps

**Key Test Cases:**
- `TestActivityWithNoEvents` - Edge case of activity without events
- `TestDeleteEventMappedToActivity` - Cascade behavior
- `TestDuplicateEventMapping` - UNIQUE constraint enforcement
- `TestProgressOver100Percent` - Handling total weight > 1.0
- `TestConstraintViolations` - Database constraint enforcement

### 5. Performance Tests (`performance_test.go`)
Tests system performance under load:
- Bulk activity creation (1000+ activities)
- Bulk event creation (1000+ events)
- Bulk event mapping
- Concurrent event completion
- Query performance with large datasets (10,000+ records)
- Complex join performance
- History query performance
- Progress calculation performance
- Database connection pool stress
- Memory usage with large JSONB

**Key Test Cases:**
- `TestBulkActivityCreation` - Create 1000 activities < 10s
- `TestQueryPerformanceWithLargeDataset` - Query 10,000 records < 200ms
- `TestConcurrentEventCompletion` - 100 concurrent updates < 5s
- `TestDatabaseConnectionPoolStress` - 100 workers, 10 ops each

## Setup Requirements

### Prerequisites
- Go 1.24.1 or later
- Docker (for testcontainers or docker-compose)
- Make (optional, for convenience commands)

### Two Ways to Run Tests

#### Option 1: Automatic with Testcontainers (Recommended)
Tests automatically start a PostgreSQL container - no manual setup needed!

```bash
# Just run the tests - testcontainers handles everything
cd tests/integration
go test -v

# Or using make
make test
```

**How it works:**
- Tests detect no `TEST_DATABASE_URL` environment variable
- Automatically start a PostgreSQL 15 container
- Run all migrations
- Execute tests
- Clean up and remove container when done

**Benefits:**
- Zero manual setup
- Isolated test environment
- Works in CI/CD
- Perfect for local development

#### Option 2: Manual with Docker Compose
Use a persistent database for faster repeated test runs.

```bash
# Start PostgreSQL container
cd tests/integration
make docker-up

# Run tests
make docker-test

# Or manually
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/activity_test?sslmode=disable" go test -v

# Stop container when done
make docker-down
```

#### Option 3: Use External Database

Point tests to your own PostgreSQL instance.

```bash
# Set the database URL
export TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/activity_test?sslmode=disable"

# Run tests
cd tests/integration
go test -v

# Or using make
make test-with-external-db
```

## Quick Start

### Fastest Way (Recommended)

```bash
# Make sure Docker is running
cd tests/integration

# Run all tests - testcontainers handles everything!
make test

# Or just use go test directly
go test -v
```

### Available Make Commands

```bash
make help                    # Show all available commands
make test                    # Run all tests with testcontainers
make test-short              # Run tests excluding performance tests
make test-coverage           # Run tests with coverage report
make test-verbose            # Run tests with race detection
make docker-up               # Start PostgreSQL with docker-compose
make docker-down             # Stop PostgreSQL container
make docker-test             # Run tests using docker-compose
make test-with-external-db   # Run tests with external database
make ci                      # Run CI pipeline (coverage report)
```

Or use the default connection string if not set.

### Required Migrations
All migrations in the `/migrations` directory must be run before tests:
1. `001_create_extensions.sql` - UUID extension
2. `002_create_routines.sql` - Routines table
3. `003_create_activities.sql` - Activities table
4. Additional migrations for events, mappings, history tables (to be created by Database Agent)

### Required Database Tables
- `routines` - Routine templates
- `activities` - Core activity tracking
- `events` - Individual events
- `activity_event_mapping` - Many-to-many junction table
- `activity_history` - Activity state change audit
- `event_history` - Event state change audit
- `live_activity_triggers` - Trigger configurations

## Running Tests

### Run All Integration Tests
```bash
cd tests/integration
go test -v
```

### Run Specific Test File
```bash
go test -v -run TestActivityWithMultipleEvents
```

### Run Tests with Short Mode (Skip Performance Tests)
```bash
go test -v -short
```

### Run Performance Tests Only
```bash
go test -v -run Performance
```

### Run with Coverage
```bash
go test -v -cover -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Run Benchmarks
```bash
go test -bench=. -benchmem
```

## Test Dependencies

The tests use the following Go packages:

```go
require (
    github.com/google/uuid v1.5.0
    github.com/lib/pq v1.10.9
    github.com/stretchr/testify v1.8.4
)
```

Install dependencies:
```bash
go get github.com/google/uuid
go get github.com/lib/pq
go get github.com/stretchr/testify
```

## Test Helpers

### TestDatabase
Central test database helper with utilities:
- `SetupTestDB(t)` - Initialize test database connection
- `RunMigrations()` - Run all SQL migrations
- `Cleanup()` - Drop all tables and close connection
- `TruncateAll()` - Clear all data for test isolation

### Test Data Factories
- `CreateTestActivity()` - Create test activity
- `CreateTestEvent()` - Create test event
- `CreateTestEvents(count)` - Create multiple events
- `MapEventToActivity()` - Map event to activity
- `MapEventsToActivity()` - Map multiple events

### Assertion Helpers
- `AssertActivityProgress(t, activityID, expectedProgress)` - Assert progress percentage
- `AssertActivityStatus(t, activityID, expectedStatus)` - Assert activity status
- `AssertEventStatus(t, eventID, expectedStatus)` - Assert event status

## Expected Behavior Documentation

Many tests document expected behavior for features not yet implemented:

### Database Triggers
Tests assume automatic progress calculation via database trigger:
```sql
-- Trigger should update activity progress when event status changes
CREATE TRIGGER trigger_update_activity_progress
AFTER UPDATE OF status ON events
FOR EACH ROW
EXECUTE FUNCTION update_activity_progress();
```

### State Machine Validation
Tests document that state transitions should be validated:
- Invalid transitions should be rejected with error
- Concurrent updates should use SELECT FOR UPDATE
- Activity auto-completion when all required events done

### Progress Calculation
Tests document the progress calculation formula:
```
progress = (sum of completed event weights / sum of all event weights) * 100
```

Activity completes when:
1. All required events have status = 'done', AND
2. Progress >= 100% (or all events done)

## Performance Targets

Based on the test suite, these are the expected performance targets:

| Operation | Target | Test |
|-----------|--------|------|
| Create 1000 activities | < 10s | TestBulkActivityCreation |
| Create 1000 events | < 5s | TestBulkEventCreation |
| Create 1000 mappings | < 5s | TestBulkEventMapping |
| 100 concurrent event updates | < 5s | TestConcurrentEventCompletion |
| Query by status (10k records) | < 200ms | TestQueryPerformanceWithLargeDataset |
| Query by date range (10k records) | < 200ms | TestQueryPerformanceWithLargeDataset |
| Complex join query | < 500ms | TestComplexJoinPerformance |
| History query (1000 entries) | < 100ms | TestHistoryQueryPerformance |
| Progress calculation | < 50ms | TestProgressCalculationPerformance |

## Test Results Interpretation

### When All Tests Pass
The system correctly implements:
- Event-driven architecture
- Progress calculation
- State machine transitions
- Concurrent update handling
- Performance requirements

### When Tests Fail
Check:
1. **Migration Issues**: Ensure all migrations are run
2. **Missing Triggers**: Progress calculation trigger not implemented
3. **Missing Tables**: Events or mapping tables not created
4. **State Machine**: Validation logic not implemented
5. **Performance**: Database needs indexing or query optimization

## CI/CD Integration

These tests are designed to run in CI/CD pipelines:

```yaml
# Example GitHub Actions workflow
- name: Setup PostgreSQL
  uses: docker://postgres:14
  env:
    POSTGRES_PASSWORD: test
    POSTGRES_DB: activity_test

- name: Run Integration Tests
  run: |
    export TEST_DATABASE_URL="postgres://postgres:test@localhost:5432/activity_test"
    cd tests/integration
    go test -v -cover
```

## Future Enhancements

Potential test improvements:
1. Add tests for API endpoints when implemented
2. Add tests for scheduler integration
3. Add tests for live activity triggers
4. Add tests for routine-based activity generation
5. Add tests for WebSocket real-time updates
6. Add load testing with k6 or similar tools
7. Add chaos engineering tests (network failures, database crashes)

## Contributing

When adding new features:
1. Write integration tests first (TDD approach)
2. Document expected behavior in test comments
3. Update this README with new test descriptions
4. Ensure tests pass both locally and in CI/CD
5. Keep performance targets in mind

## Support

For questions or issues:
1. Check test comments for expected behavior
2. Review database schema in `/migrations`
3. Check context documents in `/instruction`
4. Review state machine logic in context files
