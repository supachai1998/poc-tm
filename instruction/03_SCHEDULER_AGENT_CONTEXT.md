# Scheduler Service Agent Context

## Role & Responsibility
You are responsible for building the scheduler service that reads routines and creates activities based on cron schedules. This is a critical background service that must be reliable and fault-tolerant.

## Service Architecture

### Technology Stack
- Language: Node.js with TypeScript / Python with asyncio
- Scheduler Library: node-cron / APScheduler
- Database Connection: Connection pool with retries
- Monitoring: Health checks and metrics
- Deployment: Single instance for MVP (with lock mechanism)

## Core Components

### 1. Routine Scanner

Periodically scan active routines and schedule jobs.

```typescript
interface Routine {
  id: string;
  routine_name: string;
  schedule_cron: string;
  schedule_config: {
    timezone?: string;
    blackout_periods?: Array<{
      start: string;
      end: string;
    }>;
  };
  activities_template: ActivityTemplate[];
  is_active: boolean;
  last_run?: Date;
  next_run?: Date;
}

interface ActivityTemplate {
  name: string;
  type: string;
  offset_minutes: number;
  duration_minutes: number;
  sla_minutes: number;
  depends_on?: string;
  metadata?: Record<string, any>;
}
```

### 2. Job Scheduler

```typescript
class RoutineScheduler {
  private jobs: Map<string, ScheduledJob>;
  
  async initialize() {
    // Load all active routines on startup
    const routines = await this.loadActiveRoutines();
    
    for (const routine of routines) {
      await this.scheduleRoutine(routine);
    }
    
    // Set up routine rescan every 5 minutes
    this.startRoutineWatcher();
  }
  
  async scheduleRoutine(routine: Routine) {
    // Parse cron expression
    const cronTime = parseCron(routine.schedule_cron);
    
    // Apply timezone if specified
    const timezone = routine.schedule_config.timezone || 'UTC';
    
    // Create scheduled job
    const job = schedule.scheduleJob(
      routine.id,
      { rule: cronTime, tz: timezone },
      async () => {
        await this.executeRoutine(routine);
      }
    );
    
    this.jobs.set(routine.id, job);
  }
  
  async executeRoutine(routine: Routine) {
    try {
      // Create activities based on template
      const baseTime = new Date();
      const activities = [];
      
      for (const template of routine.activities_template) {
        const activity = await this.createActivityFromTemplate(
          routine,
          template,
          baseTime
        );
        activities.push(activity);
      }
      
      // Update last_run timestamp
      await this.updateRoutineLastRun(routine.id);
      
    } catch (error) {
      logger.error('Failed to execute routine', { 
        routine_id: routine.id, 
        error 
      });
    }
  }
}
```

### 3. Activity Creator

Transform templates into scheduled activities.

```typescript
async createActivityFromTemplate(
  routine: Routine,
  template: ActivityTemplate,
  baseTime: Date
): Promise<Activity> {
  const scheduledStart = addMinutes(baseTime, template.offset_minutes);
  const scheduledEnd = addMinutes(scheduledStart, template.duration_minutes);
  const slaDeadline = addMinutes(scheduledStart, template.sla_minutes);
  
  const activity = {
    routine_id: routine.id,
    activity_name: `${template.name} - ${format(baseTime, 'yyyy-MM-dd')}`,
    activity_type: 'routine',
    scheduled_start: scheduledStart,
    scheduled_end: scheduledEnd,
    sla_deadline: slaDeadline,
    status: 'pending',
    sla_status: 'on_time',
    priority: template.priority || 'normal',
    context: {
      template_name: template.name,
      routine_name: routine.routine_name,
      ...template.metadata
    }
  };
  
  // Handle dependencies
  if (template.depends_on) {
    // Link to parent activity
    activity.parent_activity_id = await this.findDependencyId(
      routine.id, 
      template.depends_on, 
      baseTime
    );
  }
  
  return await this.db.insertActivity(activity);
}
```

### 4. Concurrency Control

Prevent duplicate job execution in distributed environment.

```typescript
class DistributedLock {
  async acquireLock(key: string, ttl: number): Promise<boolean> {
    // Use database advisory lock or Redis
    const query = `
      INSERT INTO scheduler_locks (lock_key, locked_by, expires_at)
      VALUES ($1, $2, $3)
      ON CONFLICT (lock_key) 
      DO UPDATE SET 
        locked_by = $2,
        expires_at = $3
      WHERE scheduler_locks.expires_at < NOW()
    `;
    
    try {
      await db.query(query, [key, this.instanceId, new Date(Date.now() + ttl)]);
      return true;
    } catch (error) {
      return false;
    }
  }
  
  async releaseLock(key: string): Promise<void> {
    await db.query(
      'DELETE FROM scheduler_locks WHERE lock_key = $1 AND locked_by = $2',
      [key, this.instanceId]
    );
  }
}
```

### 5. Error Handling & Recovery

```typescript
class SchedulerService {
  private retryPolicy = {
    maxAttempts: 3,
    backoffMs: [1000, 5000, 30000]
  };
  
  async start() {
    // Graceful shutdown handler
    process.on('SIGTERM', async () => {
      logger.info('Scheduler shutting down...');
      await this.shutdown();
    });
    
    // Uncaught exception handler
    process.on('uncaughtException', (error) => {
      logger.error('Uncaught exception', error);
      // Don't exit - try to recover
      this.recoverFromError();
    });
    
    // Start with recovery check
    await this.checkMissedSchedules();
    await this.scheduler.initialize();
  }
  
  async checkMissedSchedules() {
    // Find routines that should have run during downtime
    const query = `
      SELECT * FROM routines 
      WHERE is_active = true 
      AND (last_run IS NULL OR last_run < NOW() - INTERVAL '1 day')
    `;
    
    const missedRoutines = await db.query(query);
    for (const routine of missedRoutines) {
      logger.warn('Detected missed schedule', { routine_id: routine.id });
      // Decide whether to run immediately or skip
      await this.handleMissedRoutine(routine);
    }
  }
}
```

## Configuration Management

### Environment Variables
```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=activity_tracking
DB_USER=scheduler_service
DB_PASS=secure_password
DB_POOL_SIZE=10

# Scheduler
SCHEDULER_INSTANCE_ID=scheduler-001
SCHEDULER_SCAN_INTERVAL=300000  # 5 minutes
SCHEDULER_LOCK_TTL=60000        # 1 minute
SCHEDULER_TIMEZONE=UTC

# Monitoring
HEALTH_CHECK_PORT=3001
METRICS_ENABLED=true
LOG_LEVEL=info
```

### Health Check Endpoint

```typescript
app.get('/health', async (req, res) => {
  const checks = {
    status: 'healthy',
    timestamp: new Date(),
    checks: {
      database: await checkDatabase(),
      scheduler: scheduler.isRunning(),
      jobs_count: scheduler.getJobCount(),
      last_scan: scheduler.getLastScanTime()
    }
  };
  
  const isHealthy = Object.values(checks.checks).every(v => v);
  res.status(isHealthy ? 200 : 503).json(checks);
});
```

## Monitoring & Logging

### Key Metrics
- Total routines scheduled
- Activities created per hour
- Failed routine executions
- Average schedule delay
- Lock acquisition failures
- Database connection pool stats

### Log Format
```json
{
  "timestamp": "2025-11-06T10:00:00Z",
  "level": "info",
  "service": "scheduler",
  "event": "routine_executed",
  "routine_id": "uuid",
  "activities_created": 2,
  "duration_ms": 145
}
```

## Deployment Considerations

1. **Single Instance**: Use distributed locks to ensure only one scheduler runs
2. **Restart Policy**: Always restart on failure
3. **Memory Limits**: Set appropriate limits (512MB for MVP)
4. **CPU**: Low CPU usage expected (0.1-0.2 cores)
5. **Database Connections**: Limit pool to 10 connections

## Testing Strategy

1. **Unit Tests**: Mock cron library and database
2. **Integration Tests**: Test with real PostgreSQL
3. **Chaos Testing**: Simulate failures and recovery
4. **Load Testing**: Verify handling of 1000+ routines
5. **Time Testing**: Test DST transitions and timezone handling
