package domain

import (
	"time"
)

// Activity represents the core activity entity
type Activity struct {
	ID               string          `json:"id" db:"id"`
	RoutineID        *string         `json:"routine_id,omitempty" db:"routine_id"`
	ParentActivityID *string         `json:"parent_activity_id,omitempty" db:"parent_activity_id"`
	ActivityName     string          `json:"activity_name" db:"activity_name"`
	ActivityType     ActivityType    `json:"activity_type" db:"activity_type"`
	ScheduledStart   time.Time       `json:"scheduled_start" db:"scheduled_start"`
	ScheduledEnd     time.Time       `json:"scheduled_end" db:"scheduled_end"`
	Status           ActivityStatus  `json:"status" db:"status"`
	SLAStatus        SLAStatus       `json:"sla_status" db:"sla_status"`
	SLADeadline      *time.Time      `json:"sla_deadline,omitempty" db:"sla_deadline"`
	TotalEventsCount int             `json:"total_events_count" db:"total_events_count"`
	CompletedEventsCount int         `json:"completed_events_count" db:"completed_events_count"`
	ProgressPercentage float64       `json:"progress_percentage" db:"progress_percentage"`
	AssignedTo       *string         `json:"assigned_to,omitempty" db:"assigned_to"`
	Priority         Priority        `json:"priority" db:"priority"`
	Context          Metadata        `json:"context,omitempty" db:"context"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" db:"updated_at"`
}

// ActivityUpdate represents fields that can be updated
type ActivityUpdate struct {
	Status               *ActivityStatus `json:"status,omitempty"`
	SLAStatus            *SLAStatus      `json:"sla_status,omitempty"`
	ProgressPercentage   float64         `json:"progress_percentage,omitempty"`
	CompletedEventsCount int             `json:"completed_events_count,omitempty"`
	TotalEventsCount     int             `json:"total_events_count,omitempty"`
	AssignedTo           *string         `json:"assigned_to,omitempty"`
	Priority             *Priority       `json:"priority,omitempty"`
	Context              Metadata        `json:"context,omitempty"`
	TriggerEventID       *string         `json:"trigger_event_id,omitempty"`
	ActualEnd            *time.Time      `json:"actual_end,omitempty"`
	UpdatedAt            time.Time       `json:"updated_at"`
}

// ActivityHistory represents historical status changes
type ActivityHistory struct {
	ID             string    `json:"id" db:"id"`
	ActivityID     string    `json:"activity_id" db:"activity_id"`
	ChangedAt      time.Time `json:"changed_at" db:"changed_at"`
	ChangedBy      string    `json:"changed_by" db:"changed_by"`
	FromStatus     string    `json:"from_status" db:"from_status"`
	ToStatus       string    `json:"to_status" db:"to_status"`
	TriggerEventID *string   `json:"trigger_event_id,omitempty" db:"trigger_event_id"`
	Notes          string    `json:"notes,omitempty" db:"notes"`
	Metadata       Metadata  `json:"metadata,omitempty" db:"metadata"`
}

// ActivityDetailResponse represents detailed activity view
type ActivityDetailResponse struct {
	Activity
	Events  []EventWithMapping `json:"events"`
	History []ActivityHistory  `json:"history"`
}

// ListActivitiesParams represents query parameters for listing activities
type ListActivitiesParams struct {
	DateFrom    *time.Time       `form:"date_from" time_format:"2006-01-02"`
	DateTo      *time.Time       `form:"date_to" time_format:"2006-01-02"`
	Status      []ActivityStatus `form:"status"`
	MinProgress *float64         `form:"min_progress"`
	MaxProgress *float64         `form:"max_progress"`
	PaginationParams
}

// ListActivitiesResponse represents the response for listing activities
type ListActivitiesResponse struct {
	Activities []ActivityWithEvents `json:"activities"`
	Pagination PaginationInfo       `json:"pagination"`
}

// ActivityWithEvents represents activity with its events
type ActivityWithEvents struct {
	Activity
	Events []EventSummary `json:"events"`
}

// EventSummary represents a summary of an event for activity list
type EventSummary struct {
	ID        string      `json:"id"`
	EventName string      `json:"event_name"`
	Status    EventStatus `json:"status"`
	Weight    float64     `json:"weight"`
}
