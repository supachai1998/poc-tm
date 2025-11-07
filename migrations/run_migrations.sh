#!/bin/bash

# run_migrations.sh
# Script to run PostgreSQL migrations in order
# Usage: ./run_migrations.sh [database_url]

set -e  # Exit on error

# Color output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default database connection
DB_URL="${1:-postgresql://postgres:postgres@localhost:5432/activity_tracking?sslmode=disable}"

echo -e "${YELLOW}==================================${NC}"
echo -e "${YELLOW}Activity Tracking System Migrations${NC}"
echo -e "${YELLOW}==================================${NC}"
echo ""

# Extract connection details for psql
DB_HOST=$(echo $DB_URL | sed -n 's/.*@\([^:]*\):.*/\1/p')
DB_PORT=$(echo $DB_URL | sed -n 's/.*:\([0-9]*\)\/.*/\1/p')
DB_NAME=$(echo $DB_URL | sed -n 's/.*\/\([^?]*\).*/\1/p')
DB_USER=$(echo $DB_URL | sed -n 's/.*\/\/\([^:]*\):.*/\1/p')
DB_PASS=$(echo $DB_URL | sed -n 's/.*:\/\/[^:]*:\([^@]*\)@.*/\1/p')

echo "Database: $DB_NAME"
echo "Host: $DB_HOST:$DB_PORT"
echo "User: $DB_USER"
echo ""

# Test connection
echo -e "${YELLOW}Testing database connection...${NC}"
export PGPASSWORD=$DB_PASS
if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT version();" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Connection successful${NC}"
else
    echo -e "${RED}✗ Connection failed${NC}"
    echo "Please check your database credentials and ensure PostgreSQL is running."
    exit 1
fi

echo ""

# Get script directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

# Migration files in order
MIGRATIONS=(
    "001_create_extensions.sql"
    "002_create_routines.sql"
    "003_create_activities.sql"
    "004_create_events.sql"
    "005_create_activity_event_mapping.sql"
    "006_create_histories.sql"
    "007_create_triggers.sql"
    "008_create_indexes.sql"
)

# Optional seed data
SEED_FILE="009_seed_data.sql"

# Run migrations
echo -e "${YELLOW}Running migrations...${NC}"
echo ""

for migration in "${MIGRATIONS[@]}"; do
    echo -n "Running $migration... "
    if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f "$SCRIPT_DIR/$migration" > /dev/null 2>&1; then
        echo -e "${GREEN}✓${NC}"
    else
        echo -e "${RED}✗${NC}"
        echo "Migration failed: $migration"
        exit 1
    fi
done

echo ""
echo -e "${GREEN}All migrations completed successfully!${NC}"
echo ""

# Ask about seed data
read -p "Do you want to load seed data? (y/n) " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo -n "Loading seed data... "
    if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f "$SCRIPT_DIR/$SEED_FILE" > /dev/null 2>&1; then
        echo -e "${GREEN}✓${NC}"
        echo ""
        echo -e "${GREEN}Seed data loaded successfully!${NC}"
    else
        echo -e "${RED}✗${NC}"
        echo "Failed to load seed data"
        exit 1
    fi
fi

echo ""
echo -e "${YELLOW}==================================${NC}"
echo -e "${GREEN}Setup Complete!${NC}"
echo -e "${YELLOW}==================================${NC}"
echo ""
echo "Database schema created with:"
echo "  • 7 core tables (routines, activities, events, mappings, histories, triggers)"
echo "  • Automatic progress calculation triggers"
echo "  • Audit logging for all status changes"
echo "  • Performance indexes for common queries"
echo ""
echo "Next steps:"
echo "  1. Verify schema: psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c '\dt'"
echo "  2. Check triggers: psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c '\df'"
echo "  3. View sample data: psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c 'SELECT * FROM activities;'"
echo ""
