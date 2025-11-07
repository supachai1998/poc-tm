# Activity Tracking System - MVP API (Golang)

A REST API for tracking activities and events with event-driven state machine architecture. Built with Go, Gin framework, and PostgreSQL.

## Features

- **Event-Driven Architecture**: Activities automatically update based on event state changes
- **Many-to-Many Relationships**: Events can be shared across multiple activities
- **Weighted Progress Calculation**: Real-time progress tracking based on event weights
- **State Machine**: Automatic state transitions with validation
- **SLA Tracking**: Monitor activity deadlines and calculate SLA status
- **Concurrent Event Processing**: Handle multiple events with semaphores
- **Transaction Safety**: ACID compliance with row-level locking (SELECT FOR UPDATE)

## Project Structure

```
/cmd
  /api
    main.go                     # Server entry point
/internal
  /api
    /handlers
      activities.go             # Activity HTTP handlers
      events.go                 # Event HTTP handlers
    /middleware
      auth.go                   # API key authentication
      cors.go                   # CORS middleware
      error_handler.go          # Error handling & logging
  /domain
    types.go                    # Common types & constants
    activity.go                 # Activity domain models
    event.go                    # Event domain models
    routine.go                  # Routine domain models
  /repository
    /postgres
      activity_repo.go          # Activity data access
      event_repo.go             # Event data access
      mapping_repo.go           # Mapping data access
  /service
    activity_service.go         # Activity business logic
    event_service.go            # Event business logic
    progress_calculator.go      # Progress calculation
  /statemachine
    validator.go                # State transition validation
    sla_calculator.go           # SLA calculations
    event_state_machine.go      # Event state machine (auto-generated)
/pkg
  /database
    connection.go               # PostgreSQL connection pooling
  /response
    json.go                     # Standardized JSON responses
```

## Prerequisites

- Go 1.24+
- PostgreSQL 14+
- Database schema (see Database Agent deliverables)

## Installation

1. Clone the repository:
```bash
cd /Users/supachai1998/code/poc/poc-tm
```

2. Install dependencies:
```bash
go mod download
```

3. Configure environment variables:
```bash
cp .env.example .env
# Edit .env with your database credentials
```

4. Run database migrations (ensure database schema is created first):
```bash
# See instruction/01_DATABASE_AGENT_CONTEXT_GOLANG.md for schema
```

## Running the API

### Development Mode
```bash
go run cmd/api/main.go
```

### Production Build
```bash
go build -o bin/api cmd/api/main.go
./bin/api
```

The server will start on `http://localhost:8080` (or the port specified in PORT environment variable).

## Configuration

Environment variables (see `.env.example`):

```bash
# Server
PORT=8080

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=activity_tracking

# Security
API_KEY=your-secret-api-key-here

# Environment
ENV=development
```

## API Documentation

See [API_DOCUMENTATION.md](./API_DOCUMENTATION.md) for complete API reference.

### Quick Start

1. **Check health**:
```bash
curl http://localhost:8080/health
```

2. **List activities**:
```bash
curl -H "Authorization: Bearer your-api-key" \
  http://localhost:8080/api/v1/activities
```

3. **Start an event**:
```bash
curl -X POST \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"started_by": "john.doe@company.com"}' \
  http://localhost:8080/api/v1/events/{event-id}/start
```

4. **Complete an event**:
```bash
curl -X POST \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"completed_by": "john.doe@company.com"}' \
  http://localhost:8080/api/v1/events/{event-id}/complete
```

## API Endpoints

### Activities
- `GET /api/v1/activities` - List activities with filtering & pagination
- `GET /api/v1/activities/:id` - Get activity detail with events & history
- `GET /api/v1/activities/:id/progress` - Get real-time progress calculation
- `POST /api/v1/activities/:id/events` - Map events to activity
- `DELETE /api/v1/activities/:activityId/events/:eventId` - Unmap event

### Events
- `GET /api/v1/events/:id` - Get event detail
- `POST /api/v1/events/:id/start` - Start event (to_do → in_progress)
- `POST /api/v1/events/:id/complete` - Complete event (in_progress → done)
- `POST /api/v1/events/batch` - Create multiple events

## State Machine Behavior

### Event States
```
to_do → in_progress → done
  ↑         ↓
  └─────────┘
```

### Activity States
```
pending → in_progress → completed
    ↓           ↓
cancelled    failed
```

### Auto-Transitions
- **Activity starts**: When first event with `contributes_to_start=true` transitions to `in_progress`
- **Activity completes**: When all required events are `done` and progress reaches 100%
- **Progress updates**: Automatically recalculated after every event state change

## Architecture Highlights

### 1. Connection Pooling
```go
MaxConns:        20
MinConns:        5
MaxConnLifetime: 1 hour
MaxConnIdleTime: 30 minutes
```

### 2. Transaction Safety
- SERIALIZABLE isolation level for state transitions
- Row-level locking with `SELECT FOR UPDATE`
- Automatic rollback on errors

### 3. Progress Calculation
```go
progress = (sum of completed event weights / sum of total weights) * 100
```

### 4. Concurrent Processing
- Semaphore-based concurrency control (max 10 workers)
- Thread-safe batch event processing
- Goroutine-based event publishing

## Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/service/...
```

## Error Handling

All errors follow standardized format:
```json
{
  "status": "error",
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable message",
    "details": {...}
  }
}
```

Error codes: `VALIDATION_ERROR`, `ACTIVITY_NOT_FOUND`, `EVENT_NOT_FOUND`, `INVALID_STATE_TRANSITION`, `DATABASE_ERROR`, `CONCURRENT_UPDATE`, `UNAUTHORIZED`, `INTERNAL_SERVER_ERROR`

## Performance Considerations

1. **Database Indexes**: Ensure indexes on `activities.status`, `events.status`, and `activity_event_mapping(activity_id, event_id)`
2. **Connection Pooling**: Adjust pool size based on load
3. **Query Optimization**: Use prepared statements (built-in with pgx)
4. **Caching**: Consider Redis for frequently accessed data (future enhancement)

## Security

- **API Key Authentication**: Bearer token required for all endpoints (except `/health`)
- **Environment Variables**: Sensitive data stored in environment
- **Input Validation**: Gin validator for request validation
- **SQL Injection**: Prevented using parameterized queries with pgx

## Deployment

### Docker (Recommended)
```dockerfile
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o bin/api cmd/api/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/api .
EXPOSE 8080
CMD ["./api"]
```

### Kubernetes
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: activity-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: activity-api
  template:
    metadata:
      labels:
        app: activity-api
    spec:
      containers:
      - name: api
        image: activity-api:latest
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          value: postgres-service
        - name: API_KEY
          valueFrom:
            secretKeyRef:
              name: api-secrets
              key: api-key
```

## Integration with Other Components

- **Database Agent**: Requires schema from `instruction/01_DATABASE_AGENT_CONTEXT_GOLANG.md`
- **Scheduler Agent**: Can trigger activity creation via API
- **State Machine**: Built-in, see `internal/statemachine/`
- **Integration Tests**: See `instruction/05_INTEGRATION_TEST_AGENT_CONTEXT.md`

## Dependencies

- **gin-gonic/gin**: HTTP web framework
- **jackc/pgx/v5**: PostgreSQL driver with connection pooling
- **google/uuid**: UUID generation

## Contributing

This is an MVP implementation. Future enhancements:
- [ ] WebSocket support for real-time updates
- [ ] Redis caching layer
- [ ] GraphQL API
- [ ] Metrics & monitoring (Prometheus)
- [ ] Distributed tracing (OpenTelemetry)

## License

Internal use only.

## Support

For issues or questions, contact the development team.
