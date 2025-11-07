-- verify_schema.sql
-- Script to verify database schema after migrations
-- Run this after migrations to ensure everything is set up correctly

-- ========================================
-- 1. CHECK TABLES
-- ========================================
\echo '========================================='
\echo 'TABLES'
\echo '========================================='
SELECT
    table_name,
    (SELECT COUNT(*) FROM information_schema.columns WHERE table_name = t.table_name) as column_count
FROM information_schema.tables t
WHERE table_schema = 'public'
  AND table_type = 'BASE TABLE'
ORDER BY table_name;

\echo ''

-- ========================================
-- 2. CHECK TRIGGERS
-- ========================================
\echo '========================================='
\echo 'TRIGGERS'
\echo '========================================='
SELECT
    trigger_name,
    event_object_table as table_name,
    event_manipulation as event,
    action_timing as timing
FROM information_schema.triggers
WHERE trigger_schema = 'public'
ORDER BY event_object_table, trigger_name;

\echo ''

-- ========================================
-- 3. CHECK FUNCTIONS
-- ========================================
\echo '========================================='
\echo 'FUNCTIONS'
\echo '========================================='
SELECT
    routine_name as function_name,
    routine_type as type
FROM information_schema.routines
WHERE routine_schema = 'public'
  AND routine_type = 'FUNCTION'
ORDER BY routine_name;

\echo ''

-- ========================================
-- 4. CHECK INDEXES
-- ========================================
\echo '========================================='
\echo 'INDEXES'
\echo '========================================='
SELECT
    tablename,
    indexname,
    indexdef
FROM pg_indexes
WHERE schemaname = 'public'
ORDER BY tablename, indexname;

\echo ''

-- ========================================
-- 5. CHECK FOREIGN KEYS
-- ========================================
\echo '========================================='
\echo 'FOREIGN KEYS'
\echo '========================================='
SELECT
    tc.table_name,
    kcu.column_name,
    ccu.table_name AS foreign_table_name,
    ccu.column_name AS foreign_column_name,
    rc.delete_rule
FROM information_schema.table_constraints AS tc
JOIN information_schema.key_column_usage AS kcu
    ON tc.constraint_name = kcu.constraint_name
    AND tc.table_schema = kcu.table_schema
JOIN information_schema.constraint_column_usage AS ccu
    ON ccu.constraint_name = tc.constraint_name
    AND ccu.table_schema = tc.table_schema
JOIN information_schema.referential_constraints AS rc
    ON rc.constraint_name = tc.constraint_name
WHERE tc.constraint_type = 'FOREIGN KEY'
  AND tc.table_schema = 'public'
ORDER BY tc.table_name, kcu.column_name;

\echo ''

-- ========================================
-- 6. TABLE DETAILS
-- ========================================
\echo '========================================='
\echo 'TABLE: routines'
\echo '========================================='
\d routines

\echo ''
\echo '========================================='
\echo 'TABLE: activities'
\echo '========================================='
\d activities

\echo ''
\echo '========================================='
\echo 'TABLE: events'
\echo '========================================='
\d events

\echo ''
\echo '========================================='
\echo 'TABLE: activity_event_mapping'
\echo '========================================='
\d activity_event_mapping

\echo ''
\echo '========================================='
\echo 'TABLE: event_history'
\echo '========================================='
\d event_history

\echo ''
\echo '========================================='
\echo 'TABLE: activity_history'
\echo '========================================='
\d activity_history

\echo ''
\echo '========================================='
\echo 'TABLE: live_activity_triggers'
\echo '========================================='
\d live_activity_triggers

\echo ''

-- ========================================
-- 7. DATA COUNTS (if seed data was loaded)
-- ========================================
\echo '========================================='
\echo 'DATA COUNTS'
\echo '========================================='
SELECT 'routines' as table_name, COUNT(*) as count FROM routines
UNION ALL
SELECT 'activities', COUNT(*) FROM activities
UNION ALL
SELECT 'events', COUNT(*) FROM events
UNION ALL
SELECT 'activity_event_mapping', COUNT(*) FROM activity_event_mapping
UNION ALL
SELECT 'event_history', COUNT(*) FROM event_history
UNION ALL
SELECT 'activity_history', COUNT(*) FROM activity_history
UNION ALL
SELECT 'live_activity_triggers', COUNT(*) FROM live_activity_triggers;

\echo ''

-- ========================================
-- 8. SAMPLE DATA (if seed data was loaded)
-- ========================================
\echo '========================================='
\echo 'SAMPLE: Activities with Progress'
\echo '========================================='
SELECT
    activity_name,
    activity_type,
    status,
    total_events_count,
    completed_events_count,
    progress_percentage || '%' as progress,
    assigned_to
FROM activities
ORDER BY created_at;

\echo ''
\echo '========================================='
\echo 'SAMPLE: Events by Activity'
\echo '========================================='
SELECT
    a.activity_name,
    e.event_name,
    e.event_type,
    e.status,
    aem.weight,
    aem.sequence_order
FROM events e
JOIN activity_event_mapping aem ON aem.event_id = e.id
JOIN activities a ON a.id = aem.activity_id
ORDER BY a.activity_name, aem.sequence_order;

\echo ''
\echo '========================================='
\echo 'VERIFICATION COMPLETE'
\echo '========================================='
\echo 'Schema verification finished.'
\echo 'Check for any errors or missing objects above.'
\echo ''
