-- Migration: 001_create_extensions.sql
-- Description: Enable UUID generation extension for PostgreSQL
-- Created: 2025-11-07

BEGIN;

-- Enable UUID extension for generating UUIDs
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

COMMIT;
