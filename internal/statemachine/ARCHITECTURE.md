# State Machine Architecture

## System Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                        Client Application                        │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                      State Machine Layer                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  ┌─────────────────────┐       ┌──────────────────────┐         │
│  │ EventStateMachine   │       │ ActivityStateMachine │         │
│  │                     │       │                      │         │
│  │ - TransitionEvent() │       │ - TransitionActivity│         │
│  │ - ProcessBatch()    │       │ - ForceTransition() │         │
│  │ - FindAffected()    │       │ - UpdateSLA()       │         │
│  └──────────┬──────────┘       └──────────┬───────────┘         │
│             │                              │                     │
│             └──────────┬───────────────────┘                     │
│                        │                                         │
│                        ▼                                         │
│  ┌─────────────────────────────────────────────────┐            │
│  │            Supporting Services                   │            │
│  ├─────────────────────────────────────────────────┤            │
│  │                                                  │            │
│  │  ┌────────────────┐  ┌──────────────────────┐  │            │
│  │  │ProgressCalc    │  │ SLACalculator        │  │            │
│  │  │                │  │                      │  │            │
│  │  │ - Calculate()  │  │ - CalculateSLA()     │  │            │
│  │  │ - AutoComplete │  │ - GetMetrics()       │  │            │
│  │  │ - Validate()   │  │ - MinutesUntil()     │  │            │
│  │  └────────────────┘  └──────────────────────┘  │            │
│  │                                                  │            │
│  │  ┌────────────────┐  ┌──────────────────────┐  │            │
│  │  │ Validator      │  │ EventPublisher       │  │            │
│  │  │                │  │                      │  │            │
│  │  │ - ValidateTx() │  │ - PublishEvent()     │  │            │
│  │  │ - ValidateRule │  │ - Subscribe()        │  │            │
│  │  └────────────────┘  └──────────────────────┘  │            │
│  │                                                  │            │
│  └─────────────────────────────────────────────────┘            │
│                                                                   │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Repository Layer                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  ┌──────────────┐  ┌──────────────┐  ┌───────────────────┐     │
│  │ EventRepo    │  │ ActivityRepo │  │ MappingRepo       │     │
│  │              │  │              │  │                   │     │
│  │ - GetByID()  │  │ - GetByID()  │  │ - GetByActivity() │     │
│  │ - Update()   │  │ - Update()   │  │ - GetByEvent()    │     │
│  │ - Lock()     │  │ - Lock()     │  │                   │     │
│  └──────┬───────┘  └──────┬───────┘  └──────┬────────────┘     │
│         │                  │                 │                   │
└─────────┼──────────────────┼─────────────────┼───────────────────┘
          │                  │                 │
          ▼                  ▼                 ▼
┌─────────────────────────────────────────────────────────────────┐
│                         Database                                 │
│                                                                   │
│  ┌──────────┐  ┌────────────┐  ┌──────────────┐  ┌──────────┐  │
│  │ events   │  │ activities │  │ activity_evt │  │ histories│  │
│  └──────────┘  └────────────┘  │  _mapping    │  └──────────┘  │
│                                 └──────────────┘                 │
└─────────────────────────────────────────────────────────────────┘
```

## Event Transition Flow

```
User/System Request
       │
       ▼
┌─────────────────────────────────────────────────────────────┐
│ EventStateMachine.TransitionEventState()                    │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  1. BEGIN TRANSACTION (SERIALIZABLE)                         │
│     │                                                         │
│     ▼                                                         │
│  2. SELECT FOR UPDATE (Lock Event Row)                       │
│     │                                                         │
│     ▼                                                         │
│  3. Validate Transition (Validator)                          │
│     │                                                         │
│     ▼                                                         │
│  4. Apply Business Rules                                     │
│     │                                                         │
│     ▼                                                         │
│  5. UPDATE Event (status, timestamps)                        │
│     │                                                         │
│     ▼                                                         │
│  6. INSERT INTO event_history                                │
│     │                                                         │
│     ▼                                                         │
│  7. Find Affected Activities (from mapping)                  │
│     │                                                         │
│     ▼                                                         │
│  8. For Each Activity:                                       │
│     │                                                         │
│     ├─► SELECT FOR UPDATE (Lock Activity Row)                │
│     │                                                         │
│     ├─► Calculate New Progress (ProgressCalculator)          │
│     │   │                                                     │
│     │   ├─► Get all events for activity                      │
│     │   ├─► Sum weights of completed events                  │
│     │   └─► Return percentage                                │
│     │                                                         │
│     ├─► Check Auto-Completion                                │
│     │   │                                                     │
│     │   ├─► Progress >= 100%?                                │
│     │   └─► All required events done?                        │
│     │                                                         │
│     ├─► Update Activity State if Triggered                   │
│     │   │                                                     │
│     │   ├─► pending -> in_progress (if start trigger)        │
│     │   └─► in_progress -> completed (if 100% + required)    │
│     │                                                         │
│     ├─► Calculate SLA Status (SLACalculator)                 │
│     │                                                         │
│     ├─► UPDATE activity                                      │
│     │                                                         │
│     └─► INSERT INTO activity_history (if state changed)      │
│                                                               │
│  9. COMMIT TRANSACTION                                       │
│     │                                                         │
│     ▼                                                         │
│ 10. Publish Events (EventPublisher)                          │
│     │                                                         │
│     ├─► event_state_change                                   │
│     ├─► activity_state_change (if any)                       │
│     └─► progress_update (if any)                             │
│                                                               │
│ 11. Return Result                                            │
│     │                                                         │
│     └─► EventTransitionResult {                              │
│           Event,                                             │
│           AffectedActivities[]                               │
│         }                                                     │
│                                                               │
└─────────────────────────────────────────────────────────────┘
```

## State Transition Diagrams

### Event States

```
┌─────────┐
│  to_do  │
└────┬────┘
     │ start()
     ▼
┌─────────────┐
│ in_progress │ ◄────────┐
└────┬────────┘          │
     │ complete()        │ revert()
     ▼                   │
┌─────────┐              │
│  done   │ ─────────────┘
└─────────┘   reopen()
```

### Activity States

```
┌─────────┐
│ pending │
└────┬────┘
     │ start()
     ├─────────────────┐
     │                 │ cancel()
     ▼                 ▼
┌─────────────┐   ┌───────────┐
│ in_progress │   │ cancelled │
└─────┬───────┘   └───────────┘
      │               (terminal)
      ├────────────┐
      │ complete() │ fail()
      ▼            ▼
┌───────────┐  ┌────────┐
│ completed │  │ failed │
└───────────┘  └────────┘
  (terminal)    (terminal)
```

### SLA States

```
┌──────────┐
│ on_time  │
└────┬─────┘
     │ time > 75%
     ▼
┌──────────┐
│ warning  │
└────┬─────┘
     │ time > 100%
     ▼
┌───────────┐
│ breached  │
└───────────┘
  (terminal)
```

## Data Flow: Event Completion

```
Event: "Install Software" → Status: done
                │
                ▼
        ┌───────────────┐
        │ Event Updated │
        │ Status: done  │
        │ Completed: T  │
        └───────┬───────┘
                │
                ▼
        ┌───────────────────────┐
        │ Find Affected Acts    │
        │ Activity: "Setup Lab" │
        └───────┬───────────────┘
                │
                ▼
        ┌───────────────────────────┐
        │ Calculate Progress        │
        │                           │
        │ Events:                   │
        │ ✓ Install Software (40%)  │
        │ ✓ Configure Network (30%) │
        │ ✗ Test System (30%)       │
        │                           │
        │ Progress: 70%             │
        └───────┬───────────────────┘
                │
                ▼
        ┌───────────────────────────┐
        │ Check Auto-Complete       │
        │                           │
        │ Progress: 70% < 100%      │
        │ Required Done: 2/3        │
        │                           │
        │ Result: NOT YET           │
        └───────┬───────────────────┘
                │
                ▼
        ┌───────────────────────────┐
        │ Update Activity           │
        │                           │
        │ Progress: 50% → 70%       │
        │ State: in_progress (same) │
        │ SLA: on_time → warning    │
        └───────┬───────────────────┘
                │
                ▼
        ┌───────────────────────────┐
        │ Publish Events            │
        │                           │
        │ - progress_update         │
        │   {activity-123, 70%}     │
        │                           │
        │ - event_state_change      │
        │   {event-456, done}       │
        └───────────────────────────┘
```

## Concurrent Processing Architecture

```
Batch Event Updates
       │
       ▼
┌─────────────────────────────┐
│ EventBatchProcessor         │
│                             │
│ Max Workers: 10             │
└──────────┬──────────────────┘
           │
           ├─────┬─────┬─────┬─────┬─── ... (up to 10 workers)
           │     │     │     │     │
           ▼     ▼     ▼     ▼     ▼
        ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
        │ W1│ │ W2│ │ W3│ │ W4│ │ W5│
        └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘
          │     │     │     │     │
          ├─────┴─────┴─────┴─────┤
          │                       │
          │    Each Worker:       │
          │                       │
          │  1. Acquire semaphore │
          │  2. Begin TX          │
          │  3. Process event     │
          │  4. Commit TX         │
          │  5. Release semaphore │
          │                       │
          └───────────┬───────────┘
                      │
                      ▼
              ┌───────────────┐
              │ Result Merger │
              │ (Thread-safe) │
              └───────┬───────┘
                      │
                      ▼
              ┌───────────────────┐
              │ BatchProcessResult│
              │                   │
              │ Success: []       │
              │ Failed: []        │
              │ Counts            │
              └───────────────────┘
```

## Progress Calculation Logic

```
Activity: "Deploy Application"

Events:
┌─────────────────────────┬────────┬──────────┬────────────┐
│ Event                   │ Weight │ Required │ Status     │
├─────────────────────────┼────────┼──────────┼────────────┤
│ Setup Infrastructure    │  0.25  │   Yes    │ ✓ done     │
│ Configure Database      │  0.20  │   Yes    │ ✓ done     │
│ Deploy Backend          │  0.30  │   Yes    │ ✗ to_do    │
│ Deploy Frontend         │  0.15  │   No     │ ✗ to_do    │
│ Run Integration Tests   │  0.10  │   No     │ ✗ to_do    │
└─────────────────────────┴────────┴──────────┴────────────┘
                                      Total = 1.00

Progress Calculation:
  Completed Weight = 0.25 + 0.20 = 0.45
  Total Weight = 1.00
  Progress = (0.45 / 1.00) × 100 = 45%

Auto-Complete Check:
  ✗ Progress < 100% (45% < 100%)
  ✗ All required events done? (2/3 done)

  Result: Cannot auto-complete yet

After "Deploy Backend" completes:
  Completed Weight = 0.25 + 0.20 + 0.30 = 0.75
  Progress = 75%

  ✗ Progress < 100%
  ✓ All required events done? (3/3 done)

  Result: Still cannot auto-complete (need 100%)

After all events complete:
  Completed Weight = 1.00
  Progress = 100%

  ✓ Progress >= 100%
  ✓ All required events done

  Result: AUTO-COMPLETE! ✓
  Activity transitions: in_progress → completed
```

## SLA Calculation Example

```
Activity Scheduled:
┌────────────────────────────────────────────────────────────┐
│                                                              │
│  Scheduled Start: 2025-01-01 09:00                          │
│  SLA Deadline:    2025-01-01 17:00  (8 hours)               │
│  Current Time:    2025-01-01 15:00  (6 hours elapsed)       │
│                                                              │
└────────────────────────────────────────────────────────────┘

Time Progress:
┌────────────────────────────────────────────────────────────┐
│                                                              │
│  09:00           12:00           15:00           17:00      │
│    ├───────────────┼───────────────┼───────────────┤        │
│    Start          │               Now           Deadline    │
│                   │                                          │
│  ◄────────────────┼──────────────►                          │
│    6 hours elapsed   2 hours left                           │
│                                                              │
│    75% warning threshold ▲                                  │
│                          │                                  │
│    Elapsed: 6/8 = 75%  ──┘                                  │
│                                                              │
└────────────────────────────────────────────────────────────┘

SLA Calculation:
  Total Duration = 17:00 - 09:00 = 8 hours
  Elapsed = 15:00 - 09:00 = 6 hours
  Percent Elapsed = 6/8 = 75%

  Warning Threshold = 75%

  Status Determination:
    ✗ Past deadline? (15:00 < 17:00)
    ✓ At warning threshold? (75% >= 75%)

  Result: SLA_WARNING ⚠️

  Minutes Until Breach: 120 minutes
  Is At Risk: true
```

## Component Responsibilities

### EventStateMachine
- Event state transitions
- Cascade to affected activities
- Progress recalculation
- Transaction coordination
- Event publishing

### ActivityStateMachine
- Direct activity transitions
- Force transitions for exceptions
- SLA status updates
- Status queries

### ProgressCalculator
- Weighted progress calculation
- Auto-completion detection
- Required event validation
- Weight validation

### SLACalculator
- Current SLA determination
- Final SLA calculation
- Time-based metrics
- Risk assessment

### TransitionValidator
- State transition validation
- Business rule enforcement
- Grace period checks
- Error generation

### EventPublisher
- Asynchronous notifications
- Subscriber management
- State change events
- Progress updates

## Transaction Guarantees

```
Transaction Lifecycle:
┌────────────────────────────────────────────────────────────┐
│                                                              │
│  BEGIN TRANSACTION (SERIALIZABLE)                           │
│    │                                                         │
│    ├─► Isolation: SERIALIZABLE                              │
│    │   - Prevents phantom reads                             │
│    │   - Prevents dirty reads                               │
│    │   - Prevents non-repeatable reads                      │
│    │                                                         │
│    ├─► Locking: SELECT FOR UPDATE                           │
│    │   - Row-level locks                                    │
│    │   - Prevents concurrent modifications                  │
│    │   - Released on commit/rollback                        │
│    │                                                         │
│    ├─► Atomicity:                                           │
│    │   - All updates succeed together                       │
│    │   - Or all rollback together                           │
│    │   - No partial updates                                 │
│    │                                                         │
│    ├─► Consistency:                                         │
│    │   - Validates transitions                              │
│    │   - Enforces business rules                            │
│    │   - Maintains referential integrity                    │
│    │                                                         │
│    └─► Durability:                                          │
│        - Changes persisted after commit                     │
│        - Survives system failures                           │
│        - Write-ahead logging                                │
│                                                              │
│  COMMIT/ROLLBACK                                            │
│    │                                                         │
│    └─► Locks released                                       │
│        Events published (only on commit)                    │
│                                                              │
└────────────────────────────────────────────────────────────┘
```

## Key Design Decisions

1. **SERIALIZABLE Isolation**: Prevents all concurrency anomalies
2. **SELECT FOR UPDATE**: Pessimistic locking for data consistency
3. **Single Transaction**: All cascading updates in one transaction
4. **Post-Commit Events**: Publish only after successful commit
5. **Weighted Progress**: Flexible importance assignment to events
6. **Auto-Completion**: Progress-driven state transitions
7. **SLA Tracking**: Time-based performance monitoring
8. **Batch Processing**: Concurrent event handling with controlled parallelism
9. **Type Safety**: Strong typing for all state transitions
10. **Error Types**: Specific errors for different failure modes
