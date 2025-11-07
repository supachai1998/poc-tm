package domain

import "time"

// Event represents an individual event entity
type Event struct {
	ID          string      `json:"id" db:"id"`
	EventName   string      `json:"event_name" db:"event_name"`
	EventType   EventType   `json:"event_type" db:"event_type"`
	Status      EventStatus `json:"status" db:"status"`
	StartedAt   *time.Time  `json:"started_at,omitempty" db:"started_at"`
	CompletedAt *time.Time  `json:"completed_at,omitempty" db:"completed_at"`
	Performer   *string     `json:"performer,omitempty" db:"performer"`
	Location    *string     `json:"location,omitempty" db:"location"`
	Quantity    *int        `json:"quantity,omitempty" db:"quantity"`
	Metadata    Metadata    `json:"metadata,omitempty" db:"metadata"`
	SourceType  *string     `json:"source_type,omitempty" db:"source_type"`
	SourceID    *string     `json:"source_id,omitempty" db:"source_id"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
}

// EventUpdate represents fields that can be updated
type EventUpdate struct {
	Status      EventStatus `json:"status,omitempty"`
	StartedAt   *time.Time  `json:"started_at,omitempty"`
	CompletedAt *time.Time  `json:"completed_at,omitempty"`
	Performer   *string     `json:"performer,omitempty"`
	Location    *string     `json:"location,omitempty"`
	Quantity    *int        `json:"quantity,omitempty"`
	Metadata    Metadata    `json:"metadata,omitempty"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// EventHistory represents historical event changes
type EventHistory struct {
	ID        string    `json:"id" db:"id"`
	EventID   string    `json:"event_id" db:"event_id"`
	ChangedAt time.Time `json:"changed_at" db:"changed_at"`
	ChangedBy string    `json:"changed_by" db:"changed_by"`
	FromStatus string   `json:"from_status" db:"from_status"`
	ToStatus   string   `json:"to_status" db:"to_status"`
	Notes      string   `json:"notes,omitempty" db:"notes"`
	Metadata   Metadata `json:"metadata,omitempty" db:"metadata"`
}

// ActivityEventMapping represents the many-to-many relationship
type ActivityEventMapping struct {
	ID                    string    `json:"id" db:"id"`
	ActivityID            string    `json:"activity_id" db:"activity_id"`
	EventID               string    `json:"event_id" db:"event_id"`
	IsRequired            bool      `json:"is_required" db:"is_required"`
	Weight                float64   `json:"weight" db:"weight"`
	SequenceOrder         *int      `json:"sequence_order,omitempty" db:"sequence_order"`
	ContributesToStart    bool      `json:"contributes_to_start" db:"contributes_to_start"`
	ContributesToComplete bool      `json:"contributes_to_complete" db:"contributes_to_complete"`
	CreatedAt             time.Time `json:"created_at" db:"created_at"`
}

// EventWithMapping represents an event with its mapping details
type EventWithMapping struct {
	Event
	IsRequired     bool   `json:"is_required"`
	Weight         float64 `json:"weight"`
	SequenceOrder  *int   `json:"sequence_order,omitempty"`
}

// StartEventRequest represents request to start an event
type StartEventRequest struct {
	StartedBy string   `json:"started_by" binding:"required"`
	Location  *string  `json:"location,omitempty"`
	Metadata  Metadata `json:"metadata,omitempty"`
}

// CompleteEventRequest represents request to complete an event
type CompleteEventRequest struct {
	CompletedBy string   `json:"completed_by" binding:"required"`
	Quantity    *int     `json:"quantity,omitempty"`
	Location    *string  `json:"location,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// BatchCreateEventsRequest represents batch event creation
type BatchCreateEventsRequest struct {
	Events []BatchEventItem `json:"events" binding:"required,dive"`
}

// BatchEventItem represents a single event in batch creation
type BatchEventItem struct {
	EventName   string   `json:"event_name" binding:"required"`
	EventType   EventType `json:"event_type" binding:"required"`
	ActivityIDs []string `json:"activity_ids" binding:"required"`
	Weight      float64  `json:"weight,omitempty"`
	IsRequired  bool     `json:"is_required,omitempty"`
}

// MapEventsRequest represents request to map events to activity
type MapEventsRequest struct {
	EventMappings []EventMappingItem `json:"event_mappings" binding:"required"`
}

// EventMappingItem represents a single event mapping
type EventMappingItem struct {
	EventID               string  `json:"event_id" binding:"required"`
	Weight                float64 `json:"weight,omitempty"`
	IsRequired            bool    `json:"is_required,omitempty"`
	ContributesToStart    bool    `json:"contributes_to_start,omitempty"`
	ContributesToComplete bool    `json:"contributes_to_complete,omitempty"`
	SequenceOrder         *int    `json:"sequence_order,omitempty"`
}

// ProgressResponse represents progress calculation response
type ProgressResponse struct {
	ActivityID          string          `json:"activity_id"`
	ProgressPercentage  float64         `json:"progress_percentage"`
	CompletedEvents     int             `json:"completed_events"`
	TotalEvents         int             `json:"total_events"`
	EventBreakdown      []EventProgress `json:"event_breakdown"`
	EstimatedCompletion *time.Time      `json:"estimated_completion,omitempty"`
}

// EventProgress represents progress contribution of a single event
type EventProgress struct {
	EventID      string      `json:"event_id"`
	EventName    string      `json:"event_name"`
	Status       EventStatus `json:"status"`
	Weight       float64     `json:"weight"`
	Contribution float64     `json:"contribution"` // weight * completion
}

// EventTransitionResult represents the result of an event state transition
type EventTransitionResult struct {
	Event              *Event           `json:"event"`
	AffectedActivities []ActivityUpdate `json:"affected_activities"`
}
