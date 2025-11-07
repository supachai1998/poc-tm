# Integration Test Agent Context

## Role & Responsibility
You are responsible for creating comprehensive integration tests that verify the entire MVP Activity Tracking System works correctly end-to-end. Focus on real-world scenarios and edge cases.

## Testing Architecture

### Test Environment Setup
- Database: PostgreSQL test instance with migrations
- API Server: Test server with isolated configuration
- Scheduler: Mock scheduler with controllable time
- State Machine: Full state machine with test hooks

## Test Scenarios

### 1. Routine Lifecycle Tests

```typescript
describe('Routine Lifecycle', () => {
  let testDb: TestDatabase;
  let api: TestAPIClient;
  let scheduler: MockScheduler;
  
  beforeEach(async () => {
    testDb = await TestDatabase.create();
    await testDb.runMigrations();
    api = new TestAPIClient();
    scheduler = new MockScheduler();
  });
  
  afterEach(async () => {
    await testDb.cleanup();
  });
  
  test('Create routine and verify activity generation', async () => {
    // 1. Create a routine via API
    const routine = await api.post('/api/v1/routines', {
      routine_name: 'Test Daily Task',
      schedule_cron: '0 9 * * *', // 9 AM daily
      activities_template: [
        {
          name: 'Morning Check',
          type: 'inspection',
          offset_minutes: 0,
          duration_minutes: 60,
          sla_minutes: 90
        }
      ]
    });
    
    expect(routine.status).toBe(201);
    expect(routine.data.id).toBeDefined();
    
    // 2. Trigger scheduler at 9 AM
    await scheduler.setTime('2025-11-07 09:00:00');
    await scheduler.tick();
    
    // 3. Verify activity was created
    const activities = await api.get('/api/v1/activities?date=2025-11-07');
    expect(activities.data.length).toBe(1);
    expect(activities.data[0].activity_name).toContain('Morning Check');
    expect(activities.data[0].status).toBe('pending');
    expect(activities.data[0].scheduled_start).toBe('2025-11-07T09:00:00Z');
  });
  
  test('Handle routine with dependencies', async () => {
    // Create routine with dependent activities
    const routine = await api.post('/api/v1/routines', {
      routine_name: 'Multi-step Process',
      schedule_cron: '0 14 * * *', // 2 PM
      activities_template: [
        {
          name: 'Step 1: Prepare',
          type: 'preparation',
          offset_minutes: 0,
          duration_minutes: 30,
          sla_minutes: 45
        },
        {
          name: 'Step 2: Execute',
          type: 'execution',
          offset_minutes: 30,
          duration_minutes: 60,
          sla_minutes: 90,
          depends_on: 'Step 1: Prepare'
        }
      ]
    });
    
    // Trigger scheduler
    await scheduler.setTime('2025-11-07 14:00:00');
    await scheduler.tick();
    
    // Verify both activities created with proper relationships
    const activities = await api.get('/api/v1/activities?routine_id=' + routine.data.id);
    expect(activities.data.length).toBe(2);
    
    const step1 = activities.data.find(a => a.activity_name.includes('Step 1'));
    const step2 = activities.data.find(a => a.activity_name.includes('Step 2'));
    
    expect(step2.parent_activity_id).toBe(step1.id);
    expect(step2.scheduled_start).toBe('2025-11-07T14:30:00Z');
  });
});
```

### 2. State Transition Tests

```typescript
describe('Activity State Transitions', () => {
  test('Complete activity workflow with SLA tracking', async () => {
    // Create an activity
    const activity = await createTestActivity({
      scheduled_start: '2025-11-07T10:00:00Z',
      scheduled_end: '2025-11-07T11:00:00Z',
      sla_deadline: '2025-11-07T11:30:00Z'
    });
    
    // 1. Start activity on time
    await mockTime.set('2025-11-07T10:05:00Z');
    const startRes = await api.post(`/api/v1/activities/${activity.id}/start`, {
      started_by: 'test_user'
    });
    
    expect(startRes.data.status).toBe('in_progress');
    expect(startRes.data.actual_start).toBe('2025-11-07T10:05:00Z');
    
    // 2. Check SLA status during execution
    await mockTime.set('2025-11-07T11:00:00Z');
    const midCheck = await api.get(`/api/v1/activities/${activity.id}`);
    expect(midCheck.data.sla_status).toBe('warning'); // 30 min before deadline
    
    // 3. Complete activity
    await mockTime.set('2025-11-07T11:15:00Z');
    const completeRes = await api.post(`/api/v1/activities/${activity.id}/complete`, {
      completed_by: 'test_user',
      metadata: { items_processed: 100 }
    });
    
    expect(completeRes.data.status).toBe('completed');
    expect(completeRes.data.sla_status).toBe('on_time'); // Completed before 11:30
    expect(completeRes.data.actual_end).toBe('2025-11-07T11:15:00Z');
    
    // 4. Verify history
    const history = await api.get(`/api/v1/activities/${activity.id}`);
    expect(history.data.history).toHaveLength(2);
    expect(history.data.history[0].from_status).toBe('pending');
    expect(history.data.history[0].to_status).toBe('in_progress');
    expect(history.data.history[1].from_status).toBe('in_progress');
    expect(history.data.history[1].to_status).toBe('completed');
  });
  
  test('Handle SLA breach scenario', async () => {
    const activity = await createTestActivity({
      scheduled_start: '2025-11-07T15:00:00Z',
      sla_deadline: '2025-11-07T16:00:00Z'
    });
    
    // Start late
    await mockTime.set('2025-11-07T15:30:00Z');
    await api.post(`/api/v1/activities/${activity.id}/start`);
    
    // Complete after SLA deadline
    await mockTime.set('2025-11-07T16:30:00Z');
    const result = await api.post(`/api/v1/activities/${activity.id}/complete`);
    
    expect(result.data.sla_status).toBe('breached');
    
    // Verify breach recorded in history
    const history = await testDb.query(
      'SELECT * FROM activity_history WHERE activity_id = $1',
      [activity.id]
    );
    const completionRecord = history.rows.find(h => h.to_status === 'completed');
    expect(completionRecord.metadata.sla_status).toBe('breached');
  });
});
```

### 3. Edge Case Tests

```typescript
describe('Edge Cases and Error Handling', () => {
  test('Prevent invalid state transitions', async () => {
    const activity = await createTestActivity({ status: 'pending' });
    
    // Try to complete without starting
    const response = await api.post(
      `/api/v1/activities/${activity.id}/complete`,
      { completed_by: 'test_user' }
    );
    
    expect(response.status).toBe(400);
    expect(response.data.error.code).toBe('INVALID_STATE_TRANSITION');
    expect(response.data.error.message).toContain('Cannot transition from pending to completed');
  });
  
  test('Handle concurrent updates', async () => {
    const activity = await createTestActivity({ status: 'pending' });
    
    // Simulate two users trying to start the same activity
    const [response1, response2] = await Promise.all([
      api.post(`/api/v1/activities/${activity.id}/start`, { started_by: 'user1' }),
      api.post(`/api/v1/activities/${activity.id}/start`, { started_by: 'user2' })
    ]);
    
    // One should succeed, one should fail
    const success = response1.status === 200 ? response1 : response2;
    const failure = response1.status === 200 ? response2 : response1;
    
    expect(success.status).toBe(200);
    expect(failure.status).toBe(409);
    expect(failure.data.error.code).toBe('CONCURRENT_UPDATE');
  });
  
  test('Recover from scheduler crash', async () => {
    // Create routine that should run every hour
    const routine = await createTestRoutine({
      schedule_cron: '0 * * * *',
      last_run: '2025-11-07T08:00:00Z'
    });
    
    // Simulate scheduler was down for 3 hours
    await mockTime.set('2025-11-07T11:30:00Z');
    
    // Start scheduler with recovery
    const scheduler = new Scheduler({ enableRecovery: true });
    await scheduler.initialize();
    
    // Should detect and handle missed schedules
    const activities = await api.get(
      `/api/v1/activities?routine_id=${routine.id}&date=2025-11-07`
    );
    
    // Should have activities for 9:00, 10:00, 11:00
    expect(activities.data.length).toBe(3);
    expect(activities.data[0].scheduled_start).toContain('09:00');
    expect(activities.data[1].scheduled_start).toContain('10:00');
    expect(activities.data[2].scheduled_start).toContain('11:00');
  });
});
```

### 4. Live Activity Tests

```typescript
describe('Live Activity Creation', () => {
  test('Create and process urgent activity', async () => {
    // Setup trigger
    await api.post('/api/v1/triggers', {
      trigger_name: 'Urgent Order Handler',
      trigger_type: 'event',
      matching_rules: {
        event_type: 'urgent_order',
        conditions: { priority: 'express' }
      },
      activity_template: {
        name: 'Process Urgent Order',
        type: 'live',
        duration_minutes: 30,
        sla_minutes: 45,
        priority: 'urgent'
      }
    });
    
    // Send matching event
    const event = {
      event_type: 'urgent_order',
      priority: 'express',
      order_id: 'ORD-12345',
      customer: 'VIP-001'
    };
    
    const response = await api.post('/api/v1/activities/live', event);
    
    expect(response.status).toBe(201);
    expect(response.data.activity_type).toBe('live');
    expect(response.data.priority).toBe('urgent');
    expect(response.data.context.order_id).toBe('ORD-12345');
    
    // Verify activity can be processed normally
    await api.post(`/api/v1/activities/${response.data.id}/start`);
    await api.post(`/api/v1/activities/${response.data.id}/complete`);
    
    const final = await api.get(`/api/v1/activities/${response.data.id}`);
    expect(final.data.status).toBe('completed');
  });
});
```

### 5. Performance Tests

```typescript
describe('Performance and Load Tests', () => {
  test('Handle bulk activity creation', async () => {
    // Create 100 routines
    const routines = await Promise.all(
      Array.from({ length: 100 }, (_, i) => 
        createTestRoutine({
          routine_name: `Routine ${i}`,
          schedule_cron: '0 * * * *'
        })
      )
    );
    
    // Trigger scheduler
    const startTime = Date.now();
    await scheduler.tick();
    const duration = Date.now() - startTime;
    
    // Should create 100 activities within 5 seconds
    expect(duration).toBeLessThan(5000);
    
    const activities = await testDb.query(
      'SELECT COUNT(*) FROM activities WHERE created_at > NOW() - INTERVAL \'1 minute\''
    );
    expect(activities.rows[0].count).toBe('100');
  });
  
  test('Query performance with large dataset', async () => {
    // Insert 10,000 activities
    await seedLargeDataset(10000);
    
    // Test timeline query performance
    const startTime = Date.now();
    const response = await api.get('/api/v1/activities?date=2025-11-07&status=pending');
    const queryTime = Date.now() - startTime;
    
    expect(queryTime).toBeLessThan(200); // Must respond within 200ms
    expect(response.status).toBe(200);
  });
});
```

## Test Utilities

### Database Test Helper

```typescript
class TestDatabase {
  async runMigrations() {
    const migrations = await fs.readdir('./migrations');
    for (const file of migrations.sort()) {
      const sql = await fs.readFile(`./migrations/${file}`, 'utf8');
      await this.client.query(sql);
    }
  }
  
  async cleanup() {
    // Drop all tables in reverse order
    await this.client.query(`
      DROP TABLE IF EXISTS activity_history CASCADE;
      DROP TABLE IF EXISTS activities CASCADE;
      DROP TABLE IF EXISTS live_activity_triggers CASCADE;
      DROP TABLE IF EXISTS routines CASCADE;
    `);
  }
  
  async seed(data: SeedData) {
    // Insert test data
  }
}
```

### Time Control Helper

```typescript
class MockTimeController {
  private currentTime: Date;
  
  set(time: string | Date) {
    this.currentTime = typeof time === 'string' ? new Date(time) : time;
    // Override Date constructor and Date.now()
    jest.spyOn(global, 'Date').mockImplementation(() => this.currentTime);
    jest.spyOn(Date, 'now').mockReturnValue(this.currentTime.getTime());
  }
  
  advance(minutes: number) {
    this.currentTime = new Date(this.currentTime.getTime() + minutes * 60000);
  }
  
  reset() {
    jest.restoreAllMocks();
  }
}
```

## Test Data Generators

```typescript
const testDataFactory = {
  routine: (overrides = {}) => ({
    routine_name: faker.company.bs() + ' Task',
    schedule_cron: '0 9 * * *',
    activities_template: [
      {
        name: faker.hacker.verb() + ' ' + faker.hacker.noun(),
        type: faker.helpers.arrayElement(['inspection', 'execution', 'preparation']),
        duration_minutes: faker.number.int({ min: 30, max: 120 }),
        sla_minutes: faker.number.int({ min: 60, max: 180 })
      }
    ],
    is_active: true,
    ...overrides
  }),
  
  activity: (overrides = {}) => ({
    activity_name: faker.company.catchPhrase(),
    activity_type: 'routine',
    scheduled_start: faker.date.future(),
    scheduled_end: faker.date.future(),
    status: 'pending',
    priority: faker.helpers.arrayElement(['low', 'normal', 'high']),
    ...overrides
  })
};
```

## CI/CD Integration

```yaml
# .github/workflows/integration-tests.yml
name: Integration Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    
    services:
      postgres:
        image: postgres:14
        env:
          POSTGRES_PASSWORD: test
          POSTGRES_DB: activity_test
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 5432:5432
    
    steps:
      - uses: actions/checkout@v2
      
      - name: Setup Node.js
        uses: actions/setup-node@v2
        with:
          node-version: '18'
          
      - name: Install dependencies
        run: npm ci
        
      - name: Run migrations
        run: npm run migrate:test
        env:
          DATABASE_URL: postgresql://postgres:test@localhost:5432/activity_test
          
      - name: Run integration tests
        run: npm run test:integration
        env:
          DATABASE_URL: postgresql://postgres:test@localhost:5432/activity_test
          
      - name: Upload coverage
        uses: codecov/codecov-action@v1
```

## Test Checklist

- [ ] All happy path scenarios work end-to-end
- [ ] State transitions are validated correctly
- [ ] SLA calculations are accurate
- [ ] Concurrent updates are handled properly
- [ ] Scheduler recovery works as expected
- [ ] Performance meets requirements (< 200ms response)
- [ ] Database constraints are enforced
- [ ] API error responses follow standard format
- [ ] All edge cases return appropriate errors
- [ ] System handles high load gracefully
