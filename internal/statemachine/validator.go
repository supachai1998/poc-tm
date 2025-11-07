package statemachine

import (
	"fmt"
	"time"

	"github.com/supachai1998/poc-tm/internal/domain"
)

// TransitionValidator validates state transitions
type TransitionValidator struct{}

// NewTransitionValidator creates a new validator
func NewTransitionValidator() *TransitionValidator {
	return &TransitionValidator{}
}

// InvalidTransitionError represents an invalid state transition
type InvalidTransitionError struct {
	From string
	To   string
	Type string // "activity" or "event"
}

func (e *InvalidTransitionError) Error() string {
	return fmt.Sprintf("invalid %s transition from %s to %s", e.Type, e.From, e.To)
}

// ValidateEventTransition validates an event state transition
func (tv *TransitionValidator) ValidateEventTransition(from, to domain.EventStatus) error {
	allowedTransitions, exists := domain.EventTransitions[from]
	if !exists {
		return fmt.Errorf("invalid source status: %s", from)
	}

	for _, allowed := range allowedTransitions {
		if allowed == to {
			return nil
		}
	}

	return &InvalidTransitionError{
		From: string(from),
		To:   string(to),
		Type: "event",
	}
}

// ValidateActivityTransition validates an activity state transition
func (tv *TransitionValidator) ValidateActivityTransition(from, to domain.ActivityStatus) error {
	allowedTransitions, exists := domain.ActivityTransitions[from]
	if !exists {
		return fmt.Errorf("invalid source status: %s", from)
	}

	for _, allowed := range allowedTransitions {
		if allowed == to {
			return nil
		}
	}

	return &InvalidTransitionError{
		From: string(from),
		To:   string(to),
		Type: "activity",
	}
}

// ValidateEventStart validates business rules for starting an event
func (tv *TransitionValidator) ValidateEventStart(event *domain.Event) error {
	// Cannot start event in the past (with 5-minute grace)
	graceTime := time.Now().Add(-5 * time.Minute)
	if event.CreatedAt.Before(graceTime) {
		return fmt.Errorf("cannot start event created more than 5 minutes ago")
	}

	return nil
}

// ValidateEventComplete validates business rules for completing an event
func (tv *TransitionValidator) ValidateEventComplete(event *domain.Event) error {
	if event.StartedAt == nil {
		return fmt.Errorf("cannot complete event that was never started")
	}

	// Validate minimum duration if specified
	if minDuration, ok := event.Metadata["minimum_duration_minutes"].(float64); ok {
		duration := time.Since(*event.StartedAt).Minutes()
		if duration < minDuration {
			return fmt.Errorf("event requires minimum %.0f minutes", minDuration)
		}
	}

	return nil
}
