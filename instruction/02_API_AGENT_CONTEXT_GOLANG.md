# API Development Agent Context (Golang + Event-Driven)

## Role & Responsibility
You are responsible for developing RESTful APIs in Golang for the MVP Activity Tracking System with event-driven architecture. The API must handle many-to-many relationships between activities and events.

## API Architecture

### Base Configuration
- Framework: Gin or Echo (choose based on team preference)
- Database: PostgreSQL with pgx/sqlx
- Validation: go-playground/validator
- Response Format: JSON with consistent structure
- Authentication: Simple API key (Bearer token)

### Project Structure
```
/cmd
  /api
    main.go
/internal
  /api
    /handlers
      activities.go
      events.go
      routines.go
    /middleware
      auth.go
      cors.go
  /domain
    activity.go
    event.go
    routine.go
  /repository
    postgres/
      activity_repo.go
      event_repo.go
  /service
    activity_service.go
    event_service.go
    progress_calculator.go
/pkg
  /database
    connection.go
  /response
    json.go
```

## Core API Endpoints

### 1. Activity Management

#### GET /api/v1/activities
List activities with comprehensive filtering.

```go
// Query parameters
type ListActivitiesParams struct {
    DateFrom   time.Time `form:"date_from" time_format:"2006-01-02"`
    DateTo     time.Time `form:"date_to" time_format:"2006-01-02"`
    Status     []string  `form:"status"`
    MinProgress float64  `form:"min_progress"`
    MaxProgress float64  `form:"max_progress"`
    Page       int       `form:"page,default=1"`
    Limit      int       `form:"limit,default=20"`
}

// Response
{
  "status": "success",
  "data": {
    "activities": [
      {
        "id": "uuid",
        "activity_name": "รับสินค้าจากคลัง - Store A",
        "activity_type": "routine",
        "scheduled_start": "2025-11-07T09:00:00Z",
        "scheduled_end": "2025-11-07T11:00:00Z",
        "status": "in_progress",
        "progress_percentage": 66.67,
        "total_events_count": 3,
        "completed_events_count": 2,
        "events": [
          {
            "id": "uuid",
            "event_name": "Scan incoming shipment",
            "status": "done",
            "weight": 0.3
          },
          {
            "id": "uuid",
            "event_name": "Verify item count",
            "status": "done",
            "weight": 0.3
          },
          {
            "id": "uuid",
            "event_name": "Move to storage area",
            "status": "to_do",
            "weight": 0.4
          }
        ]
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 45
    }
  }
}
```

#### GET /api/v1/activities/{id}
Get detailed activity with all events.

```go
type ActivityDetailResponse struct {
    ID                   string                `json:"id"`
    ActivityName         string                `json:"activity_name"`
    Status              string                `json:"status"`
    ProgressPercentage  float64               `json:"progress_percentage"`
    TotalEventsCount    int                   `json:"total_events_count"`
    CompletedEventsCount int                   `json:"completed_events_count"`
    Events              []EventWithMapping    `json:"events"`
    History             []ActivityHistory     `json:"history"`
}

type EventWithMapping struct {
    ID           string    `json:"id"`
    EventName    string    `json:"event_name"`
    EventType    string    `json:"event_type"`
    Status       string    `json:"status"`
    Weight       float64   `json:"weight"`
    IsRequired   bool      `json:"is_required"`
    SequenceOrder *int     `json:"sequence_order,omitempty"`
    StartedAt    *time.Time `json:"started_at,omitempty"`
    CompletedAt  *time.Time `json:"completed_at,omitempty"`
}
```

### 2. Event Management

#### POST /api/v1/events/{id}/start
Start an event (transition to in_progress).

```go
// Request
type StartEventRequest struct {
    StartedBy string                 `json:"started_by" binding:"required"`
    Location  string                 `json:"location,omitempty"`
    Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// Handler implementation
func (h *EventHandler) StartEvent(c *gin.Context) {
    eventID := c.Param("id")
    var req StartEventRequest
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, ErrorResponse("VALIDATION_ERROR", err.Error()))
        return
    }
    
    // Start transaction
    tx, _ := h.db.BeginTx(c.Request.Context(), nil)
    defer tx.Rollback()
    
    // Update event status
    event, err := h.eventService.StartEvent(tx, eventID, req)
    if err != nil {
        c.JSON(400, ErrorResponse("START_EVENT_FAILED", err.Error()))
        return
    }
    
    // Check if this triggers activity state change
    affectedActivities, err := h.activityService.CheckEventTriggers(tx, eventID)
    
    tx.Commit()
    
    c.JSON(200, SuccessResponse(map[string]interface{}{
        "event": event,
        "affected_activities": affectedActivities,
    }))
}
```

#### POST /api/v1/events/{id}/complete
Complete an event and update related activities.

```go
// This will trigger activity progress recalculation
func (h *EventHandler) CompleteEvent(c *gin.Context) {
    eventID := c.Param("id")
    var req CompleteEventRequest
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, ErrorResponse("VALIDATION_ERROR", err.Error()))
        return
    }
    
    result, err := h.eventService.CompleteEventWithProgress(eventID, req)
    if err != nil {
        c.JSON(400, ErrorResponse("COMPLETE_EVENT_FAILED", err.Error()))
        return
    }
    
    c.JSON(200, SuccessResponse(result))
}
```

#### POST /api/v1/events/batch
Create multiple events and map to activities.

```go
type BatchCreateEventsRequest struct {
    Events []struct {
        EventName   string   `json:"event_name" binding:"required"`
        EventType   string   `json:"event_type" binding:"required"`
        ActivityIDs []string `json:"activity_ids" binding:"required"`
        Weight      float64  `json:"weight,omitempty"`
        IsRequired  bool     `json:"is_required,omitempty"`
    } `json:"events" binding:"required,dive"`
}
```

### 3. Activity-Event Mapping

#### POST /api/v1/activities/{id}/events
Map existing events to an activity.

```go
type MapEventsRequest struct {
    EventMappings []struct {
        EventID            string  `json:"event_id" binding:"required"`
        Weight             float64 `json:"weight,omitempty"`
        IsRequired         bool    `json:"is_required,omitempty"`
        ContributesToStart bool    `json:"contributes_to_start,omitempty"`
    } `json:"event_mappings" binding:"required"`
}
```

#### DELETE /api/v1/activities/{activityId}/events/{eventId}
Remove event from activity mapping.

### 4. Progress Tracking

#### GET /api/v1/activities/{id}/progress
Get real-time progress calculation.

```go
type ProgressResponse struct {
    ActivityID           string              `json:"activity_id"`
    ProgressPercentage   float64            `json:"progress_percentage"`
    CompletedEvents      int                `json:"completed_events"`
    TotalEvents         int                `json:"total_events"`
    EventBreakdown      []EventProgress    `json:"event_breakdown"`
    EstimatedCompletion *time.Time         `json:"estimated_completion,omitempty"`
}

type EventProgress struct {
    EventID      string    `json:"event_id"`
    EventName    string    `json:"event_name"`
    Status       string    `json:"status"`
    Weight       float64   `json:"weight"`
    Contribution float64   `json:"contribution"` // weight * completion
}
```

## Service Layer Implementation

### Progress Calculator Service

```go
package service

type ProgressCalculator struct {
    eventRepo EventRepository
    mappingRepo ActivityEventMappingRepository
}

func (pc *ProgressCalculator) CalculateActivityProgress(activityID string) (float64, error) {
    mappings, err := pc.mappingRepo.GetByActivityID(activityID)
    if err != nil {
        return 0, err
    }
    
    var totalWeight, completedWeight float64
    
    for _, mapping := range mappings {
        event, err := pc.eventRepo.GetByID(mapping.EventID)
        if err != nil {
            continue
        }
        
        totalWeight += mapping.Weight
        if event.Status == "done" {
            completedWeight += mapping.Weight
        }
    }
    
    if totalWeight == 0 {
        return 0, nil
    }
    
    return (completedWeight / totalWeight) * 100, nil
}
```

## Middleware

### Authentication Middleware

```go
func APIKeyAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        apiKey := c.GetHeader("Authorization")
        if apiKey == "" {
            c.AbortWithStatusJSON(401, ErrorResponse("UNAUTHORIZED", "Missing API key"))
            return
        }
        
        if !strings.HasPrefix(apiKey, "Bearer ") {
            c.AbortWithStatusJSON(401, ErrorResponse("UNAUTHORIZED", "Invalid authorization format"))
            return
        }
        
        key := strings.TrimPrefix(apiKey, "Bearer ")
        if !validateAPIKey(key) {
            c.AbortWithStatusJSON(401, ErrorResponse("UNAUTHORIZED", "Invalid API key"))
            return
        }
        
        c.Next()
    }
}
```

## Error Handling

```go
type ErrorResponse struct {
    Status string      `json:"status"`
    Error  ErrorDetail `json:"error"`
}

type ErrorDetail struct {
    Code    string                 `json:"code"`
    Message string                 `json:"message"`
    Details map[string]interface{} `json:"details,omitempty"`
}

// Common error codes
const (
    ErrValidation         = "VALIDATION_ERROR"
    ErrActivityNotFound   = "ACTIVITY_NOT_FOUND"
    ErrEventNotFound      = "EVENT_NOT_FOUND"
    ErrInvalidTransition  = "INVALID_STATE_TRANSITION"
    ErrDatabaseError      = "DATABASE_ERROR"
    ErrConcurrentUpdate   = "CONCURRENT_UPDATE"
)
```

## Database Transaction Pattern

```go
func (s *ActivityService) UpdateActivityWithEvents(ctx context.Context, activityID string, updates ActivityUpdate) error {
    return s.db.WithTransaction(ctx, func(tx *sql.Tx) error {
        // 1. Lock activity for update
        activity, err := s.repo.GetForUpdate(tx, activityID)
        if err != nil {
            return err
        }
        
        // 2. Validate state transition
        if err := s.validator.ValidateTransition(activity.Status, updates.Status); err != nil {
            return err
        }
        
        // 3. Update activity
        if err := s.repo.Update(tx, activityID, updates); err != nil {
            return err
        }
        
        // 4. Record history
        if err := s.historyRepo.Create(tx, ActivityHistory{
            ActivityID:     activityID,
            FromStatus:     activity.Status,
            ToStatus:       updates.Status,
            TriggerEventID: updates.TriggerEventID,
        }); err != nil {
            return err
        }
        
        return nil
    })
}
```

## Performance Optimizations

1. **Connection Pooling**
```go
config := pgxpool.Config{
    MaxConns:        20,
    MinConns:        5,
    MaxConnLifetime: time.Hour,
    MaxConnIdleTime: time.Minute * 30,
}
```

2. **Query Optimization**
- Use prepared statements
- Implement query result caching with Redis
- Batch database operations where possible

3. **Concurrent Event Processing**
```go
func (s *EventService) ProcessEventsConcurrently(eventIDs []string) error {
    errChan := make(chan error, len(eventIDs))
    var wg sync.WaitGroup
    
    // Process up to 10 events concurrently
    semaphore := make(chan struct{}, 10)
    
    for _, eventID := range eventIDs {
        wg.Add(1)
        go func(id string) {
            defer wg.Done()
            semaphore <- struct{}{}
            defer func() { <-semaphore }()
            
            if err := s.ProcessEvent(id); err != nil {
                errChan <- err
            }
        }(eventID)
    }
    
    wg.Wait()
    close(errChan)
    
    // Collect errors
    var errs []error
    for err := range errChan {
        errs = append(errs, err)
    }
    
    if len(errs) > 0 {
        return fmt.Errorf("failed to process %d events", len(errs))
    }
    
    return nil
}
```

## Testing Guidelines

```go
// Example integration test
func TestCompleteEventUpdatesActivityProgress(t *testing.T) {
    // Setup
    db := setupTestDB(t)
    defer db.Close()
    
    router := setupRouter(db)
    
    // Create activity with events
    activity := createTestActivity(t, db)
    events := createTestEvents(t, db, 3)
    mapEventsToActivity(t, db, activity.ID, events)
    
    // Complete first event
    req := CompleteEventRequest{CompletedBy: "test_user"}
    resp := performRequest(router, "POST", "/api/v1/events/"+events[0].ID+"/complete", req)
    
    assert.Equal(t, 200, resp.Code)
    
    // Check activity progress
    var result map[string]interface{}
    json.Unmarshal(resp.Body.Bytes(), &result)
    
    affectedActivities := result["data"].(map[string]interface{})["affected_activities"].([]interface{})
    assert.Len(t, affectedActivities, 1)
    
    activity1 := affectedActivities[0].(map[string]interface{})
    assert.Equal(t, 33.33, activity1["progress_percentage"])
}
```
