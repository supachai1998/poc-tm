-- Migration: 009_seed_data.sql
-- Description: Seed test data for development and testing
-- Created: 2025-11-07

BEGIN;

-- ========================================
-- SEED ROUTINES
-- ========================================

-- Routine: Daily warehouse receiving
INSERT INTO routines (
    routine_name,
    description,
    schedule_cron,
    schedule_config,
    activities_template,
    is_active
) VALUES (
    'Daily Warehouse Receiving',
    'รับสินค้าจากคลังทุกวันทำการ',
    '0 9 * * MON-FRI',
    '{"timezone": "Asia/Bangkok", "skip_holidays": true}'::jsonb,
    '{
        "activity_name": "รับสินค้าจากคลัง - {{store_name}}",
        "activity_type": "routine",
        "priority": "high",
        "sla_hours": 2,
        "events": [
            {"event_name": "Scan incoming shipment", "event_type": "scan", "weight": 0.3, "sequence_order": 1},
            {"event_name": "Verify item count", "event_type": "check", "weight": 0.3, "sequence_order": 2},
            {"event_name": "Move to storage area", "event_type": "move", "weight": 0.4, "sequence_order": 3}
        ]
    }'::jsonb,
    true
),
(
    'Evening Inventory Check',
    'ตรวจนับสต็อกสินค้าช่วงเย็น',
    '0 18 * * *',
    '{"timezone": "Asia/Bangkok"}'::jsonb,
    '{
        "activity_name": "Inventory Check - {{section}}",
        "activity_type": "routine",
        "priority": "normal",
        "sla_hours": 1,
        "events": [
            {"event_name": "Count products", "event_type": "check", "weight": 0.6, "sequence_order": 1},
            {"event_name": "Update system", "event_type": "fill", "weight": 0.4, "sequence_order": 2}
        ]
    }'::jsonb,
    true
);

-- ========================================
-- SEED LIVE ACTIVITY TRIGGERS
-- ========================================

-- Trigger: Purchase Order Arrival
INSERT INTO live_activity_triggers (
    trigger_name,
    trigger_type,
    matching_rules,
    activity_template,
    events_template,
    is_active
) VALUES (
    'Purchase Order Arrival',
    'webhook',
    '{
        "source": "wms",
        "event_type": "po_arrival",
        "conditions": {
            "status": "pending_receipt"
        }
    }'::jsonb,
    '{
        "activity_name": "Process PO: {{po_number}}",
        "activity_type": "live",
        "priority": "high",
        "sla_hours": 4
    }'::jsonb,
    '[
        {
            "event_name": "Scan PO barcode",
            "event_type": "scan",
            "is_required": true,
            "weight": 0.2
        },
        {
            "event_name": "Verify PO items",
            "event_type": "check",
            "is_required": true,
            "weight": 0.3
        },
        {
            "event_name": "Quality inspection",
            "event_type": "check",
            "is_required": true,
            "weight": 0.2
        },
        {
            "event_name": "Update inventory",
            "event_type": "fill",
            "is_required": true,
            "weight": 0.3
        }
    ]'::jsonb,
    true
);

-- ========================================
-- SEED SAMPLE ACTIVITIES
-- ========================================

-- Activity 1: Morning receiving task
INSERT INTO activities (
    activity_name,
    activity_type,
    scheduled_start,
    scheduled_end,
    status,
    sla_deadline,
    assigned_to,
    priority,
    context
) VALUES (
    'รับสินค้าจากคลัง - Store A',
    'routine',
    NOW() + INTERVAL '1 hour',
    NOW() + INTERVAL '3 hours',
    'pending',
    NOW() + INTERVAL '3 hours',
    'user_warehouse_001',
    'high',
    '{"store_name": "Store A", "location": "Warehouse Section B"}'::jsonb
) RETURNING id AS activity_1_id;

-- Store the activity ID for later use
DO $$
DECLARE
    v_activity_1_id UUID;
    v_event_1_id UUID;
    v_event_2_id UUID;
    v_event_3_id UUID;
BEGIN
    -- Get the activity we just created
    SELECT id INTO v_activity_1_id FROM activities WHERE activity_name = 'รับสินค้าจากคลัง - Store A';

    -- Create events for this activity
    INSERT INTO events (event_name, event_type, status, source_type)
    VALUES ('Scan incoming shipment', 'scan', 'to_do', 'scanner')
    RETURNING id INTO v_event_1_id;

    INSERT INTO events (event_name, event_type, status, source_type)
    VALUES ('Verify item count', 'check', 'to_do', 'manual')
    RETURNING id INTO v_event_2_id;

    INSERT INTO events (event_name, event_type, status, source_type)
    VALUES ('Move to storage area', 'move', 'to_do', 'manual')
    RETURNING id INTO v_event_3_id;

    -- Map events to activity
    INSERT INTO activity_event_mapping (activity_id, event_id, weight, sequence_order, is_required)
    VALUES
        (v_activity_1_id, v_event_1_id, 0.30, 1, true),
        (v_activity_1_id, v_event_2_id, 0.30, 2, true),
        (v_activity_1_id, v_event_3_id, 0.40, 3, true);

    -- Update total_events_count
    UPDATE activities SET total_events_count = 3 WHERE id = v_activity_1_id;
END $$;

-- Activity 2: Afternoon inventory check
INSERT INTO activities (
    activity_name,
    activity_type,
    scheduled_start,
    scheduled_end,
    status,
    sla_deadline,
    assigned_to,
    priority,
    context
) VALUES (
    'Inventory Check - Electronics Section',
    'routine',
    NOW() + INTERVAL '8 hours',
    NOW() + INTERVAL '9 hours',
    'pending',
    NOW() + INTERVAL '9 hours',
    'user_inventory_002',
    'normal',
    '{"section": "Electronics", "expected_items": 150}'::jsonb
);

DO $$
DECLARE
    v_activity_2_id UUID;
    v_event_4_id UUID;
    v_event_5_id UUID;
BEGIN
    SELECT id INTO v_activity_2_id FROM activities WHERE activity_name = 'Inventory Check - Electronics Section';

    INSERT INTO events (event_name, event_type, status, source_type)
    VALUES ('Count products', 'check', 'to_do', 'manual')
    RETURNING id INTO v_event_4_id;

    INSERT INTO events (event_name, event_type, status, source_type)
    VALUES ('Update system', 'fill', 'to_do', 'system')
    RETURNING id INTO v_event_5_id;

    INSERT INTO activity_event_mapping (activity_id, event_id, weight, sequence_order, is_required)
    VALUES
        (v_activity_2_id, v_event_4_id, 0.60, 1, true),
        (v_activity_2_id, v_event_5_id, 0.40, 2, true);

    UPDATE activities SET total_events_count = 2 WHERE id = v_activity_2_id;
END $$;

-- Activity 3: Live activity - In Progress with some events completed
INSERT INTO activities (
    activity_name,
    activity_type,
    scheduled_start,
    scheduled_end,
    status,
    sla_deadline,
    assigned_to,
    priority,
    context
) VALUES (
    'Process PO: PO-2025-001',
    'live',
    NOW() - INTERVAL '30 minutes',
    NOW() + INTERVAL '3.5 hours',
    'in_progress',
    NOW() + INTERVAL '4 hours',
    'user_receiving_003',
    'high',
    '{"po_number": "PO-2025-001", "supplier": "Acme Corp", "items_count": 50}'::jsonb
);

DO $$
DECLARE
    v_activity_3_id UUID;
    v_event_6_id UUID;
    v_event_7_id UUID;
    v_event_8_id UUID;
    v_event_9_id UUID;
BEGIN
    SELECT id INTO v_activity_3_id FROM activities WHERE activity_name = 'Process PO: PO-2025-001';

    -- Event 1: Completed
    INSERT INTO events (event_name, event_type, status, started_at, completed_at, performer, source_type)
    VALUES ('Scan PO barcode', 'scan', 'done', NOW() - INTERVAL '25 minutes', NOW() - INTERVAL '24 minutes', 'user_receiving_003', 'scanner')
    RETURNING id INTO v_event_6_id;

    -- Event 2: Completed
    INSERT INTO events (event_name, event_type, status, started_at, completed_at, performer, source_type)
    VALUES ('Verify PO items', 'check', 'done', NOW() - INTERVAL '20 minutes', NOW() - INTERVAL '10 minutes', 'user_receiving_003', 'manual')
    RETURNING id INTO v_event_7_id;

    -- Event 3: In Progress
    INSERT INTO events (event_name, event_type, status, started_at, performer, source_type)
    VALUES ('Quality inspection', 'check', 'in_progress', NOW() - INTERVAL '5 minutes', 'user_qa_004', 'manual')
    RETURNING id INTO v_event_8_id;

    -- Event 4: To Do
    INSERT INTO events (event_name, event_type, status, source_type)
    VALUES ('Update inventory', 'fill', 'to_do', 'system')
    RETURNING id INTO v_event_9_id;

    INSERT INTO activity_event_mapping (activity_id, event_id, weight, sequence_order, is_required)
    VALUES
        (v_activity_3_id, v_event_6_id, 0.20, 1, true),
        (v_activity_3_id, v_event_7_id, 0.30, 2, true),
        (v_activity_3_id, v_event_8_id, 0.20, 3, true),
        (v_activity_3_id, v_event_9_id, 0.30, 4, true);

    UPDATE activities SET total_events_count = 4 WHERE id = v_activity_3_id;

    -- The trigger should automatically calculate progress (50% based on weights)
END $$;

COMMIT;

-- ========================================
-- VERIFICATION QUERIES
-- ========================================

-- Verify activities with their progress
-- SELECT
--     a.activity_name,
--     a.activity_type,
--     a.status,
--     a.total_events_count,
--     a.completed_events_count,
--     a.progress_percentage,
--     a.scheduled_start,
--     a.assigned_to
-- FROM activities a
-- ORDER BY a.scheduled_start;

-- Verify events and their mappings
-- SELECT
--     e.event_name,
--     e.event_type,
--     e.status,
--     a.activity_name,
--     aem.weight,
--     aem.sequence_order
-- FROM events e
-- JOIN activity_event_mapping aem ON aem.event_id = e.id
-- JOIN activities a ON a.id = aem.activity_id
-- ORDER BY a.activity_name, aem.sequence_order;

-- Verify history entries
-- SELECT
--     eh.changed_at,
--     e.event_name,
--     eh.from_status,
--     eh.to_status,
--     eh.notes
-- FROM event_history eh
-- JOIN events e ON e.id = eh.event_id
-- ORDER BY eh.changed_at DESC;
