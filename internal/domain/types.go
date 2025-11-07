package domain

import "time"

// ActivityStatus represents the state of an activity
type ActivityStatus string

const (
	ActivityPending    ActivityStatus = "pending"
	ActivityInProgress ActivityStatus = "in_progress"
	ActivityCompleted  ActivityStatus = "completed"
	ActivityFailed     ActivityStatus = "failed"
	ActivityCancelled  ActivityStatus = "cancelled"
)

// EventStatus represents the state of an event
type EventStatus string

const (
	EventToDo       EventStatus = "to_do"
	EventInProgress EventStatus = "in_progress"
	EventDone       EventStatus = "done"
)

// SLAStatus represents the SLA state
type SLAStatus string

const (
	SLAOnTime   SLAStatus = "on_time"
	SLAWarning  SLAStatus = "warning"
	SLABreached SLAStatus = "breached"
)

// ActivityType represents the type of activity
type ActivityType string

const (
	ActivityTypeRoutine    ActivityType = "routine"
	ActivityTypeLive       ActivityType = "live"
	ActivityTypeEscalation ActivityType = "escalation"
)

// EventType represents different event types
type EventType string

const (
	EventTypeScan  EventType = "scan"
	EventTypeMove  EventType = "move"
	EventTypeCheck EventType = "check"
	EventTypeFill  EventType = "fill"
)

// Priority levels
type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityNormal   Priority = "normal"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

// Valid activity transitions
var ActivityTransitions = map[ActivityStatus][]ActivityStatus{
	ActivityPending: {
		ActivityInProgress,
		ActivityCancelled,
	},
	ActivityInProgress: {
		ActivityCompleted,
		ActivityFailed,
	},
	ActivityCompleted: {}, // Terminal state
	ActivityFailed:    {}, // Terminal state
	ActivityCancelled: {}, // Terminal state
}

// Valid event transitions
var EventTransitions = map[EventStatus][]EventStatus{
	EventToDo: {
		EventInProgress,
	},
	EventInProgress: {
		EventDone,
		EventToDo, // Allow reverting to to_do
	},
	EventDone: {
		EventToDo, // Allow re-opening if needed
	},
}

// Metadata represents flexible JSON data
type Metadata map[string]interface{}

// PaginationParams represents pagination query parameters
type PaginationParams struct {
	Page  int `form:"page,default=1"`
	Limit int `form:"limit,default=20"`
}

// PaginationInfo represents pagination metadata in responses
type PaginationInfo struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

// DateRange represents a time range filter
type DateRange struct {
	From *time.Time
	To   *time.Time
}
