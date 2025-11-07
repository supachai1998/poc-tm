# Activity Tracking System - REST API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
All API endpoints (except `/health`) require Bearer token authentication:
```
Authorization: Bearer <your-api-key>
```

## Endpoints

### Health Check
Check if the API is running.

**GET** `/health`

**Response:**
```json
{
  "status": "healthy",
  "time": "2025-11-07T10:00:00Z"
}
```

---

### Activities

#### List Activities
Get activities with filtering and pagination.

**GET** `/api/v1/activities`

**Query Parameters:**
- `date_from` (string): Filter by scheduled start date (format: YYYY-MM-DD)
- `date_to` (string): Filter by scheduled end date (format: YYYY-MM-DD)
- `status` (array): Filter by status (pending, in_progress, completed, failed, cancelled)
- `min_progress` (float): Minimum progress percentage
- `max_progress` (float): Maximum progress percentage
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 20)

**Example Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/activities?status=in_progress&page=1&limit=10" \
  -H "Authorization: Bearer your-api-key"
```

**Response:**
```json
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
          }
        ]
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 45
    }
  }
}
```

---

#### Get Activity Detail
Get detailed activity information with events and history.

**GET** `/api/v1/activities/:id`

**Example Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/activities/123e4567-e89b-12d3-a456-426614174000" \
  -H "Authorization: Bearer your-api-key"
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "id": "uuid",
    "activity_name": "รับสินค้าจากคลัง - Store A",
    "status": "in_progress",
    "progress_percentage": 66.67,
    "total_events_count": 3,
    "completed_events_count": 2,
    "events": [
      {
        "id": "uuid",
        "event_name": "Scan incoming shipment",
        "event_type": "scan",
        "status": "done",
        "weight": 0.3,
        "is_required": true,
        "sequence_order": 1,
        "started_at": "2025-11-07T09:05:00Z",
        "completed_at": "2025-11-07T09:10:00Z"
      }
    ],
    "history": [
      {
        "id": "uuid",
        "activity_id": "uuid",
        "changed_at": "2025-11-07T09:05:00Z",
        "changed_by": "system",
        "from_status": "pending",
        "to_status": "in_progress",
        "trigger_event_id": "uuid"
      }
    ]
  }
}
```

---

#### Get Activity Progress
Get real-time progress calculation for an activity.

**GET** `/api/v1/activities/:id/progress`

**Example Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/activities/123e4567-e89b-12d3-a456-426614174000/progress" \
  -H "Authorization: Bearer your-api-key"
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "activity_id": "uuid",
    "progress_percentage": 66.67,
    "completed_events": 2,
    "total_events": 3,
    "event_breakdown": [
      {
        "event_id": "uuid",
        "event_name": "Scan incoming shipment",
        "status": "done",
        "weight": 0.3,
        "contribution": 0.3
      },
      {
        "event_id": "uuid",
        "event_name": "Verify item count",
        "status": "done",
        "weight": 0.3,
        "contribution": 0.3
      },
      {
        "event_id": "uuid",
        "event_name": "Move to storage area",
        "status": "to_do",
        "weight": 0.4,
        "contribution": 0.0
      }
    ]
  }
}
```

---

#### Map Events to Activity
Add existing events to an activity with mapping configuration.

**POST** `/api/v1/activities/:id/events`

**Request Body:**
```json
{
  "event_mappings": [
    {
      "event_id": "uuid",
      "weight": 0.3,
      "is_required": true,
      "contributes_to_start": true,
      "contributes_to_complete": true,
      "sequence_order": 1
    }
  ]
}
```

**Example Request:**
```bash
curl -X POST "http://localhost:8080/api/v1/activities/123e4567-e89b-12d3-a456-426614174000/events" \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "event_mappings": [
      {
        "event_id": "event-uuid-1",
        "weight": 0.5,
        "is_required": true
      }
    ]
  }'
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "message": "Events mapped successfully",
    "activity_id": "uuid",
    "events_count": 1
  }
}
```

---

#### Unmap Event from Activity
Remove an event from an activity.

**DELETE** `/api/v1/activities/:activityId/events/:eventId`

**Example Request:**
```bash
curl -X DELETE "http://localhost:8080/api/v1/activities/activity-uuid/events/event-uuid" \
  -H "Authorization: Bearer your-api-key"
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "message": "Event unmapped successfully",
    "activity_id": "uuid",
    "event_id": "uuid"
  }
}
```

---

### Events

#### Get Event
Get event details by ID.

**GET** `/api/v1/events/:id`

**Example Request:**
```bash
curl -X GET "http://localhost:8080/api/v1/events/123e4567-e89b-12d3-a456-426614174000" \
  -H "Authorization: Bearer your-api-key"
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "id": "uuid",
    "event_name": "Scan incoming shipment",
    "event_type": "scan",
    "status": "to_do",
    "created_at": "2025-11-07T09:00:00Z",
    "updated_at": "2025-11-07T09:00:00Z"
  }
}
```

---

#### Start Event
Transition event from to_do to in_progress.

**POST** `/api/v1/events/:id/start`

**Request Body:**
```json
{
  "started_by": "user@example.com",
  "location": "Warehouse A",
  "metadata": {
    "scanner_id": "SCAN-001"
  }
}
```

**Example Request:**
```bash
curl -X POST "http://localhost:8080/api/v1/events/123e4567-e89b-12d3-a456-426614174000/start" \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "started_by": "john.doe@company.com",
    "location": "Warehouse A"
  }'
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "event": {
      "id": "uuid",
      "status": "in_progress",
      "started_at": "2025-11-07T09:05:00Z"
    },
    "affected_activities": [
      {
        "progress_percentage": 30.0,
        "status": "in_progress"
      }
    ]
  }
}
```

---

#### Complete Event
Transition event from in_progress to done.

**POST** `/api/v1/events/:id/complete`

**Request Body:**
```json
{
  "completed_by": "user@example.com",
  "quantity": 100,
  "location": "Warehouse A",
  "metadata": {
    "notes": "All items verified"
  }
}
```

**Example Request:**
```bash
curl -X POST "http://localhost:8080/api/v1/events/123e4567-e89b-12d3-a456-426614174000/complete" \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "completed_by": "john.doe@company.com",
    "quantity": 50
  }'
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "event": {
      "id": "uuid",
      "status": "done",
      "completed_at": "2025-11-07T09:15:00Z"
    },
    "affected_activities": [
      {
        "progress_percentage": 100.0,
        "status": "completed"
      }
    ]
  }
}
```

---

#### Batch Create Events
Create multiple events at once.

**POST** `/api/v1/events/batch`

**Request Body:**
```json
{
  "events": [
    {
      "event_name": "Scan incoming goods",
      "event_type": "scan",
      "activity_ids": ["uuid-1", "uuid-2"],
      "weight": 0.3,
      "is_required": true
    },
    {
      "event_name": "Move to storage",
      "event_type": "move",
      "activity_ids": ["uuid-1"],
      "weight": 0.7,
      "is_required": true
    }
  ]
}
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "message": "Events created successfully",
    "event_ids": ["uuid-1", "uuid-2"],
    "events_count": 2
  }
}
```

---

## Error Responses

All errors follow this format:

```json
{
  "status": "error",
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message",
    "details": {
      "field": "additional context"
    }
  }
}
```

### Error Codes

- `VALIDATION_ERROR`: Invalid request data
- `ACTIVITY_NOT_FOUND`: Activity ID not found
- `EVENT_NOT_FOUND`: Event ID not found
- `INVALID_STATE_TRANSITION`: Invalid state transition
- `DATABASE_ERROR`: Database operation failed
- `CONCURRENT_UPDATE`: Concurrent modification detected
- `UNAUTHORIZED`: Missing or invalid API key
- `INTERNAL_SERVER_ERROR`: Server error

---

## Examples

### Complete Workflow Example

```bash
# 1. List pending activities
curl -X GET "http://localhost:8080/api/v1/activities?status=pending" \
  -H "Authorization: Bearer your-api-key"

# 2. Start an event (activity auto-transitions to in_progress)
curl -X POST "http://localhost:8080/api/v1/events/event-uuid/start" \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"started_by": "john.doe@company.com"}'

# 3. Check progress
curl -X GET "http://localhost:8080/api/v1/activities/activity-uuid/progress" \
  -H "Authorization: Bearer your-api-key"

# 4. Complete the event (activity auto-updates progress)
curl -X POST "http://localhost:8080/api/v1/events/event-uuid/complete" \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"completed_by": "john.doe@company.com"}'

# 5. Verify activity completed
curl -X GET "http://localhost:8080/api/v1/activities/activity-uuid" \
  -H "Authorization: Bearer your-api-key"
```

---

## State Machine Behavior

### Event States
- `to_do` → `in_progress` → `done`
- `in_progress` ↔ `to_do` (can revert)
- `done` → `to_do` (can reopen)

### Activity States
- `pending` → `in_progress` (when first event starts with contributes_to_start=true)
- `in_progress` → `completed` (when all required events are done and progress=100%)
- `pending` → `cancelled` (manual)
- `in_progress` → `failed` (manual)

### Auto-State Transitions
- When an event transitions to `in_progress` with `contributes_to_start=true`, the activity auto-transitions from `pending` to `in_progress`
- When all required events are `done` and progress reaches 100%, the activity auto-transitions to `completed`
- Activity progress is automatically recalculated after every event state change
