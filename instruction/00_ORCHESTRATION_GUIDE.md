# MVP Activity Tracking System - Multi-Agent Orchestration Guide

## System Overview
This MVP focuses on core activity tracking functionality without multi-tenant support, dashboards, or notifications. The system tracks scheduled and live activities through their lifecycle with SLA monitoring.

## Agent Architecture

### 1. Database Schema Agent
**File**: `01_DATABASE_AGENT_CONTEXT.md`
**Responsibility**: Database design and migrations
**Dependencies**: None
**Output**: SQL migration files

### 2. API Development Agent  
**File**: `02_API_AGENT_CONTEXT.md`
**Responsibility**: RESTful API endpoints
**Dependencies**: Database schema
**Output**: API server code

### 3. Scheduler Service Agent
**File**: `03_SCHEDULER_AGENT_CONTEXT.md`  
**Responsibility**: Cron-based activity generation
**Dependencies**: Database schema, Activity state machine
**Output**: Background scheduler service

### 4. State Machine Agent
**File**: `04_STATE_MACHINE_AGENT_CONTEXT.md`
**Responsibility**: Activity state transitions and SLA logic
**Dependencies**: Database schema
**Output**: State machine library/module

### 5. Integration Test Agent
**File**: `05_INTEGRATION_TEST_AGENT_CONTEXT.md`
**Responsibility**: End-to-end testing
**Dependencies**: All other components
**Output**: Test suite

## Development Workflow

### Phase 1: Database Setup (Week 1, Days 1-2)
```bash
# Agent: Database Schema Agent
# Task: Create database schema
Input: 01_DATABASE_AGENT_CONTEXT.md
Output: 
  - migrations/001_create_tables.sql
  - migrations/002_create_indexes.sql
  - migrations/003_seed_data.sql
```

### Phase 2: Core Logic (Week 1, Days 3-5)
```bash
# Agent: State Machine Agent
# Task: Implement state machine
Input: 04_STATE_MACHINE_AGENT_CONTEXT.md
Output:
  - src/state-machine/activity-state-machine.ts
  - src/state-machine/sla-calculator.ts
  - src/state-machine/validators.ts
```

### Phase 3: API Development (Week 2, Days 1-3)
```bash
# Agent: API Development Agent
# Task: Build REST APIs
Input: 02_API_AGENT_CONTEXT.md
Output:
  - src/api/routes/routines.ts
  - src/api/routes/activities.ts
  - src/api/middleware/validation.ts
  - src/api/server.ts
```

### Phase 4: Scheduler Service (Week 2, Days 4-5)
```bash
# Agent: Scheduler Service Agent
# Task: Create background scheduler
Input: 03_SCHEDULER_AGENT_CONTEXT.md
Output:
  - src/scheduler/routine-scheduler.ts
  - src/scheduler/activity-creator.ts
  - src/scheduler/distributed-lock.ts
```

### Phase 5: Integration Testing (Week 3)
```bash
# Agent: Integration Test Agent
# Task: Write comprehensive tests
Input: 05_INTEGRATION_TEST_AGENT_CONTEXT.md
Output:
  - tests/integration/routine-lifecycle.test.ts
  - tests/integration/state-transitions.test.ts
  - tests/integration/edge-cases.test.ts
  - tests/integration/performance.test.ts
```

## Communication Between Agents

### Shared Interfaces
```typescript
// interfaces/activity.ts - Shared by all agents
interface Activity {
  id: string;
  activity_name: string;
  status: 'pending' | 'in_progress' | 'completed' | 'failed' | 'cancelled';
  scheduled_start: Date;
  scheduled_end: Date;
  sla_deadline: Date;
  // ... other fields
}

// interfaces/routine.ts - Used by Scheduler and API agents
interface Routine {
  id: string;
  routine_name: string;
  schedule_cron: string;
  activities_template: ActivityTemplate[];
  // ... other fields
}
```

### Event Bus (Optional for MVP)
```typescript
// events/activity-events.ts
export enum ActivityEvents {
  STATE_CHANGED = 'activity:state_changed',
  SLA_WARNING = 'activity:sla_warning',
  SLA_BREACHED = 'activity:sla_breached'
}
```

## Deployment Architecture

```
┌─────────────────┐     ┌─────────────────┐
│   API Server    │     │Scheduler Service│
│   (Port 3000)   │     │  (Background)   │
└────────┬────────┘     └────────┬────────┘
         │                       │
         └───────────┬───────────┘
                     │
              ┌──────▼──────┐
              │  PostgreSQL  │
              │  Database    │
              └─────────────┘
```

## Environment Configuration

### Development
```env
NODE_ENV=development
DB_HOST=localhost
DB_PORT=5432
DB_NAME=activity_tracking_dev
API_PORT=3000
LOG_LEVEL=debug
```

### Testing
```env
NODE_ENV=test
DB_HOST=localhost
DB_PORT=5432
DB_NAME=activity_tracking_test
API_PORT=3001
LOG_LEVEL=error
```

### Production
```env
NODE_ENV=production
DB_HOST=prod-db.internal
DB_PORT=5432
DB_NAME=activity_tracking
API_PORT=3000
LOG_LEVEL=info
```

## Quick Start Commands

```bash
# 1. Database setup
psql -U postgres -c "CREATE DATABASE activity_tracking_dev"
psql -U postgres -d activity_tracking_dev -f migrations/001_create_tables.sql

# 2. Install dependencies
npm install

# 3. Run tests
npm test

# 4. Start services
npm run dev:api      # Terminal 1
npm run dev:scheduler # Terminal 2

# 5. Test API
curl http://localhost:3000/health
```

## Success Criteria

1. **Core Functionality**
   - ✓ Routines create activities on schedule
   - ✓ Activities transition through states correctly
   - ✓ SLA tracking works accurately
   - ✓ Live activities can be created

2. **Performance**
   - ✓ API response < 200ms
   - ✓ Handle 1000 concurrent activities
   - ✓ Scheduler processes 100 routines/minute

3. **Reliability**
   - ✓ State transitions are atomic
   - ✓ No duplicate activities from scheduler
   - ✓ Graceful recovery from failures

## Next Steps After MVP

1. **Phase 2**: Add notification system
2. **Phase 3**: Build dashboard UI
3. **Phase 4**: Implement multi-tenant support
4. **Phase 5**: Add advanced analytics

## Troubleshooting Guide

### Common Issues

1. **Scheduler not creating activities**
   - Check cron expression syntax
   - Verify routine is active
   - Check scheduler logs for errors

2. **Invalid state transitions**
   - Review state machine rules
   - Check for concurrent updates
   - Verify activity status in DB

3. **SLA calculations incorrect**
   - Verify timezone settings
   - Check scheduled vs actual times
   - Review SLA deadline calculation

## Contact for Questions

Each agent context file is self-contained with all necessary information. For integration questions, refer to shared interfaces and this orchestration guide.
