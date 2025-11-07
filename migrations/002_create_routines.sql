-- Migration: 002_create_routines.sql
-- Description: Create routines table for recurring task templates
-- Created: 2025-11-07

BEGIN;

-- Table: routines
-- Purpose: Store recurring task templates that generate activities based on schedule
CREATE TABLE routines (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    routine_name VARCHAR(255) NOT NULL,
    description TEXT,
    schedule_cron VARCHAR(100) NOT NULL,
    schedule_config JSONB DEFAULT '{}',
    activities_template JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Add comment for documentation
COMMENT ON TABLE routines IS 'Recurring task templates that generate activities based on schedule';
COMMENT ON COLUMN routines.schedule_cron IS 'Cron expression for schedule (e.g., 0 9 * * MON-FRI)';
COMMENT ON COLUMN routines.activities_template IS 'JSONB template for generating activities';
COMMENT ON COLUMN routines.schedule_config IS 'Additional schedule configuration';

COMMIT;
