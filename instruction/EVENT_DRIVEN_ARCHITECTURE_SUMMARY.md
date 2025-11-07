# MVP Activity Tracking System - Event-Driven Architecture Update

## 🔄 Architecture Changes Summary

### Major Updates from Original Design

1. **Technology Stack**: Node.js/TypeScript → **Golang**
2. **State Model**: Simple Activity States → **Event-Driven with M:M Relationship**
3. **Progress Tracking**: Time-based → **Event Completion-based**

## 📊 New Data Model

```
┌─────────────┐          ┌──────────────────────┐          ┌──────────┐
│  Activities │ ←────┤ activity_event_mapping ├────→ │  Events  │
└─────────────┘          └──────────────────────┘          └──────────┘
       ↓                                                          ↓
┌─────────────┐                                            ┌──────────┐
│  Activity   │                                            │  Event   │
│  History    │                                            │  History │
└─────────────┘                                            └──────────┘
```

### Key Relationships
- **1 Activity** can have **Many Events** (e.g., รับสินค้าจากคลัง has: scan, verify, move)
- **1 Event** can affect **Many Activities** (e.g., one scan event completes multiple receiving activities)
- **Progress** = Sum of (completed event weights) / Sum of (total event weights) × 100

## 🚀 Example Scenarios

### Scenario 1: รับสินค้าจากคลัง (Receive Goods from Warehouse)
```yaml
Activity: "รับสินค้าจากคลัง - Store A"
Total Events: 3
Events:
  - name: "Scan incoming shipment"
    type: "scan"
    weight: 0.3 (30%)
    status: "to_do"
    
  - name: "Verify item count"
    type: "check"
    weight: 0.3 (30%)
    status: "to_do"
    
  - name: "Move to storage area"
    type: "move"
    weight: 0.4 (40%)
    status: "to_do"
```

### Scenario 2: เติมสินค้าตาม Tote (Fill Products to Tote)
```yaml
Activity: "เติมสินค้าตาม Tote - Aisle 5"
Total Events: Multiple (based on items)
Events:
  - name: "Scan tote QR"
    type: "scan"
    weight: 0.1
    is_required: true
    
  - name: "Pick item SKU-001"
    type: "pick"
    weight: 0.3
    
  - name: "Pick item SKU-002"
    type: "pick"
    weight: 0.3
    
  - name: "Confirm completion"
    type: "confirm"
    weight: 0.3
    is_required: true
```

## 🏗️ Implementation Guide

### Phase 1: Database & Core Models
```bash
# Files to create:
- migrations/001_create_events_tables.sql
- internal/domain/event.go
- internal/domain/activity_event_mapping.go
```

### Phase 2: Event State Machine
```bash
# Core components:
- internal/statemachine/event_state_machine.go
- internal/statemachine/progress_calculator.go
- internal/service/event_service.go
```

### Phase 3: API Endpoints
```bash
# New endpoints:
POST   /api/v1/events/{id}/start
POST   /api/v1/events/{id}/complete
POST   /api/v1/activities/{id}/events    # Map events
GET    /api/v1/activities/{id}/progress  # Real-time progress
```

## 📝 Updated Context Files

### New/Updated Files Created:
1. **[01_DATABASE_AGENT_CONTEXT_GOLANG.md](computer:///mnt/user-data/outputs/01_DATABASE_AGENT_CONTEXT_GOLANG.md)**
   - Added: events, activity_event_mapping, event_history tables
   - Modified: activities table with progress fields
   - Includes progress calculation trigger

2. **[02_API_AGENT_CONTEXT_GOLANG.md](computer:///mnt/user-data/outputs/02_API_AGENT_CONTEXT_GOLANG.md)**
   - Golang implementation with Gin/Echo
   - Event management endpoints
   - Batch event processing
   - Progress tracking APIs

3. **[04_STATE_MACHINE_AGENT_CONTEXT_GOLANG.md](computer:///mnt/user-data/outputs/04_STATE_MACHINE_AGENT_CONTEXT_GOLANG.md)**
   - Event-driven state transitions
   - Progress calculation based on event weights
   - Concurrent event processing
   - Activity auto-completion logic

### Files Still Valid (with minor Golang adjustments needed):
- 03_SCHEDULER_AGENT_CONTEXT.md (needs Golang conversion)
- 05_INTEGRATION_TEST_AGENT_CONTEXT.md (needs Golang test framework)

## 🎯 Key Implementation Points

### 1. Event Weight System
```go
// Example: Activity with 3 events
Event 1: Scan (weight 0.3) → Complete → Progress: 30%
Event 2: Check (weight 0.3) → Complete → Progress: 60%
Event 3: Move (weight 0.4) → Complete → Progress: 100% → Activity: Completed
```

### 2. State Transition Logic
```go
// Event completes → Recalculate activity progress
// If all required events done AND progress >= 100% → Complete activity
// Events can be re-opened if needed (done → to_do)
```

### 3. Concurrent Processing
```go
// Process multiple events simultaneously
// Use database transactions for consistency
// Limit concurrent workers to prevent overload
```

## 🔨 Development Checklist

- [ ] Create Golang project structure
- [ ] Setup PostgreSQL with new schema
- [ ] Implement event state machine
- [ ] Build event-driven APIs
- [ ] Add progress calculation logic
- [ ] Create activity-event mapping endpoints
- [ ] Implement concurrent event processing
- [ ] Write integration tests
- [ ] Performance optimization

## 💡 Benefits of Event-Driven Approach

1. **Granular Tracking**: Track individual actions (scan, pick, move)
2. **Flexible Progress**: Events have different weights/importance
3. **Real-time Updates**: Progress updates as events complete
4. **Audit Trail**: Complete history of who did what, when
5. **Parallel Work**: Multiple people can work on different events
6. **Reusable Events**: One event can contribute to multiple activities

This architecture provides a solid foundation for complex warehouse operations tracking!
