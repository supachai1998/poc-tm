# State Machine Package Index

Quick navigation guide for the state machine implementation.

## 📋 Quick Start

**New to this package?** Start here:
1. Read [README.md](README.md) - Comprehensive usage guide
2. Review [ARCHITECTURE.md](ARCHITECTURE.md) - System design and flow diagrams
3. Check [example_test.go](example_test.go) - Code examples

**Ready to integrate?** Go to:
- [IMPLEMENTATION_SUMMARY.md](IMPLEMENTATION_SUMMARY.md) - Integration requirements

## 📁 File Guide

### Core Implementation (Go Files)

| File | Lines | Purpose | Key Components |
|------|-------|---------|----------------|
| [types.go](types.go) | 213 | Type definitions | States, DTOs, Interfaces |
| [validators.go](validators.go) | 264 | Validation logic | TransitionValidator, Error types |
| [sla_calculator.go](sla_calculator.go) | 194 | SLA calculations | SLACalculator, SLAMetrics |
| [progress_calculator.go](progress_calculator.go) | 251 | Progress logic | ProgressCalculator, ProgressStats |
| [event_state_machine.go](event_state_machine.go) | 422 | Event transitions | EventStateMachine, BatchProcessor |
| [activity_state_machine.go](activity_state_machine.go) | 365 | Activity transitions | ActivityStateMachine |

### Documentation (Markdown Files)

| File | Purpose | Audience |
|------|---------|----------|
| [README.md](README.md) | Usage guide, API docs, examples | Developers using the package |
| [ARCHITECTURE.md](ARCHITECTURE.md) | System design, diagrams, flows | System architects, senior devs |
| [IMPLEMENTATION_SUMMARY.md](IMPLEMENTATION_SUMMARY.md) | Feature checklist, integration guide | Integration teams |
| [INDEX.md](INDEX.md) | This file - navigation guide | Everyone |

### Tests & Examples

| File | Purpose |
|------|---------|
| [example_test.go](example_test.go) | Usage examples and patterns |

## 🎯 Common Tasks

### I want to...

**Transition an event state**
→ See [event_state_machine.go](event_state_machine.go) - `TransitionEventState()`
→ Example: [README.md#1-event-state-transitions](README.md)

**Transition an activity state**
→ See [activity_state_machine.go](activity_state_machine.go) - `TransitionActivityState()`
→ Example: [README.md#2-activity-state-transitions](README.md)

**Calculate progress**
→ See [progress_calculator.go](progress_calculator.go) - `CalculateProgress()`
→ Example: [README.md#3-progress-calculation](README.md)

**Calculate SLA status**
→ See [sla_calculator.go](sla_calculator.go) - `CalculateCurrentSLA()`
→ Example: [README.md#4-sla-calculation](README.md)

**Process events in batch**
→ See [event_state_machine.go](event_state_machine.go) - `EventBatchProcessor`
→ Example: [README.md#5-batch-event-processing](README.md)

**Validate transitions**
→ See [validators.go](validators.go) - `TransitionValidator`
→ Example: [example_test.go](example_test.go)

**Understand the data flow**
→ See [ARCHITECTURE.md#event-transition-flow](ARCHITECTURE.md)

**Implement repositories**
→ See [README.md#repository-interface-requirements](README.md)
→ See [types.go](types.go) - Repository interfaces

## 📊 Component Overview

### State Machine Components

```
EventStateMachine
├── Handles event transitions (to_do → in_progress → done)
├── Triggers cascading activity updates
├── Calculates progress automatically
└── Publishes state change events

ActivityStateMachine
├── Handles activity transitions
├── Manages SLA status
├── Supports force transitions
└── Provides status queries

ProgressCalculator
├── Weighted progress calculation
├── Auto-completion detection
├── Required event validation
└── Weight validation

SLACalculator
├── Real-time SLA status
├── Deadline tracking
├── Warning thresholds
└── Comprehensive metrics

TransitionValidator
├── State transition rules
├── Business rule enforcement
├── Grace period handling
└── Error generation
```

## 🔍 Find By...

### By State Type

**Event States** (`to_do`, `in_progress`, `done`)
- Definition: [types.go](types.go) - `EventStatus`
- Transitions: [types.go](types.go) - `EventTransitions`
- Machine: [event_state_machine.go](event_state_machine.go)
- Validation: [validators.go](validators.go) - `ValidateEventTransition`

**Activity States** (`pending`, `in_progress`, `completed`, `failed`, `cancelled`)
- Definition: [types.go](types.go) - `ActivityStatus`
- Transitions: [types.go](types.go) - `ActivityTransitions`
- Machine: [activity_state_machine.go](activity_state_machine.go)
- Validation: [validators.go](validators.go) - `ValidateActivityTransition`

**SLA States** (`on_time`, `warning`, `breached`)
- Definition: [types.go](types.go) - `SLAStatus`
- Calculator: [sla_calculator.go](sla_calculator.go)
- Flow: [ARCHITECTURE.md#sla-calculation-example](ARCHITECTURE.md)

### By Feature

**Progress Tracking**
- Calculator: [progress_calculator.go](progress_calculator.go)
- Types: [types.go](types.go) - `ProgressStats`, `ProgressDetails`
- Example: [ARCHITECTURE.md#progress-calculation-logic](ARCHITECTURE.md)

**Transaction Safety**
- Implementation: [event_state_machine.go](event_state_machine.go) - `TransitionEventState`
- Guarantees: [ARCHITECTURE.md#transaction-guarantees](ARCHITECTURE.md)
- Pattern: SERIALIZABLE isolation + SELECT FOR UPDATE

**Event Publishing**
- Interface: [types.go](types.go) - `EventPublisher`
- Implementation: [event_state_machine.go](event_state_machine.go) - `InMemoryEventPublisher`
- Usage: [README.md#6-event-publishing](README.md)

**Batch Processing**
- Processor: [event_state_machine.go](event_state_machine.go) - `EventBatchProcessor`
- Architecture: [ARCHITECTURE.md#concurrent-processing-architecture](ARCHITECTURE.md)
- Example: [example_test.go](example_test.go)

### By Error Type

**InvalidTransitionError** - Invalid state transition
→ [validators.go](validators.go)

**BusinessRuleViolationError** - Business rule violation
→ [validators.go](validators.go)

**ConcurrentUpdateError** - Concurrent modification
→ [validators.go](validators.go)

**WeightValidationError** - Weight sum validation
→ [progress_calculator.go](progress_calculator.go)

## 📈 Metrics & Monitoring

**SLA Metrics**
- Type: [sla_calculator.go](sla_calculator.go) - `SLAMetrics`
- Fields: Status, elapsed time, remaining time, breach info
- Usage: `slaCalc.GetSLAMetrics()`

**Progress Stats**
- Type: [types.go](types.go) - `ProgressStats`
- Fields: Total/completed weights and counts
- Usage: `progressCalc.CalculateProgress()`

**Activity Status**
- Type: [activity_state_machine.go](activity_state_machine.go) - `ActivityStatusInfo`
- Includes: State, progress, SLA, timestamps
- Usage: `activitySM.GetActivityStatus()`

## 🔗 Integration Points

**Database Layer**
- Repositories: [types.go](types.go) - `EventRepository`, `ActivityRepository`, etc.
- Requirements: [README.md#repository-interface-requirements](README.md)

**Event System**
- Publisher: [types.go](types.go) - `EventPublisher`
- Events: [types.go](types.go) - `StateChangeEvent`

**API Layer**
- Entry points: State machines
- DTOs: [types.go](types.go)

## 📚 Learning Path

### Beginner
1. Read [README.md](README.md) introduction
2. Review state definitions in [types.go](types.go)
3. Study [example_test.go](example_test.go)

### Intermediate
1. Understand [ARCHITECTURE.md](ARCHITECTURE.md) flow diagrams
2. Review [event_state_machine.go](event_state_machine.go) implementation
3. Study transaction handling patterns

### Advanced
1. Review concurrent processing in [event_state_machine.go](event_state_machine.go)
2. Understand isolation levels and locking
3. Study [IMPLEMENTATION_SUMMARY.md](IMPLEMENTATION_SUMMARY.md) for integration

## 🎓 Key Concepts

**Cascading Updates**
- Event completion → Activity progress update → Possible state change
- Flow: [ARCHITECTURE.md#data-flow-event-completion](ARCHITECTURE.md)

**Weighted Progress**
- Events have weights (must sum to 1.0)
- Progress = (completed weight / total weight) × 100
- Logic: [ARCHITECTURE.md#progress-calculation-logic](ARCHITECTURE.md)

**Auto-Completion**
- Conditions: 100% progress + all required events done
- Automatic: activity transitions to completed
- Implementation: [progress_calculator.go](progress_calculator.go)

**Transaction Isolation**
- Level: SERIALIZABLE
- Locking: SELECT FOR UPDATE
- Guarantees: [ARCHITECTURE.md#transaction-guarantees](ARCHITECTURE.md)

## 🚀 Performance

**Batch Processing**
- Concurrent workers (configurable)
- Thread-safe result collection
- See: [event_state_machine.go](event_state_machine.go) - `EventBatchProcessor`

**Optimizations**
- Minimal lock duration
- Single transaction per event
- Efficient queries
- Details: [IMPLEMENTATION_SUMMARY.md#performance-considerations](IMPLEMENTATION_SUMMARY.md)

## 📞 Support

**Questions about usage?**
→ Check [README.md](README.md) examples

**Questions about design?**
→ See [ARCHITECTURE.md](ARCHITECTURE.md) diagrams

**Questions about integration?**
→ Read [IMPLEMENTATION_SUMMARY.md](IMPLEMENTATION_SUMMARY.md)

**Need to understand the code?**
→ Files are well-commented, start with [types.go](types.go)

---

**Package**: `github.com/supachai1998/poc-tm/internal/statemachine`
**Version**: 1.0.0
**Status**: Production Ready
**Last Updated**: 2025-11-07
