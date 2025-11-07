package domain

import "time"

// Routine represents a recurring task template
type Routine struct {
	ID                 string    `json:"id" db:"id"`
	RoutineName        string    `json:"routine_name" db:"routine_name"`
	Description        string    `json:"description,omitempty" db:"description"`
	ScheduleCron       string    `json:"schedule_cron" db:"schedule_cron"`
	ScheduleConfig     Metadata  `json:"schedule_config,omitempty" db:"schedule_config"`
	ActivitiesTemplate Metadata  `json:"activities_template" db:"activities_template"`
	IsActive           bool      `json:"is_active" db:"is_active"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" db:"updated_at"`
}

// LiveActivityTrigger represents configuration for live activity creation
type LiveActivityTrigger struct {
	ID               string    `json:"id" db:"id"`
	TriggerName      string    `json:"trigger_name" db:"trigger_name"`
	TriggerType      string    `json:"trigger_type" db:"trigger_type"`
	MatchingRules    Metadata  `json:"matching_rules" db:"matching_rules"`
	ActivityTemplate Metadata  `json:"activity_template" db:"activity_template"`
	EventsTemplate   Metadata  `json:"events_template" db:"events_template"`
	IsActive         bool      `json:"is_active" db:"is_active"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}
