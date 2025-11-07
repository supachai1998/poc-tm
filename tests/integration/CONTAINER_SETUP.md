# Container-Based Integration Testing Setup

This document describes the container-based testing infrastructure for the Activity Tracking System.

## Overview

The integration tests now support **automatic PostgreSQL container management** using testcontainers-go. This eliminates manual database setup and ensures consistent test environments.

## Architecture

### Test Modes

#### 1. Automatic Mode (Default - Recommended)
- **How**: Run `go test` without setting `TEST_DATABASE_URL`
- **Behavior**: Testcontainers automatically:
  - Pulls PostgreSQL 15 Alpine image (if not present)
  - Starts a fresh container for each test run
  - Exposes database on a random available port
  - Runs all migrations
  - Cleans up container after tests complete
- **Use Case**: Local development, CI/CD pipelines
- **Pros**: Zero configuration, isolated, repeatable
- **Cons**: Slightly slower due to container startup (~5-10 seconds)

#### 2. Manual Docker Compose Mode
- **How**: Use `make docker-up` then run tests
- **Behavior**: 
  - Starts persistent PostgreSQL container on port 5432
  - Container persists between test runs
  - Requires manual cleanup with `make docker-down`
- **Use Case**: Rapid test iterations during development
- **Pros**: Faster repeated runs (no container startup)
- **Cons**: Requires manual management, potential port conflicts

#### 3. External Database Mode
- **How**: Set `TEST_DATABASE_URL` environment variable
- **Behavior**: Tests connect to specified database
- **Use Case**: Testing against specific PostgreSQL versions, cloud databases
- **Pros**: Full control over database configuration
- **Cons**: Requires pre-existing database setup

## Quick Start Examples

### Run Tests (Automatic)

```bash
# Navigate to integration tests directory
cd tests/integration

# Run all tests - Docker handles everything
go test -v

# Or use make
make test
```

### Run Tests (Docker Compose)

```bash
cd tests/integration

# Start PostgreSQL container
make docker-up

# Run tests (multiple times if needed)
make test-short
make test-coverage

# Stop container when done
make docker-down
```

### Run Tests (External Database)

```bash
# Start your PostgreSQL instance (version 15+ recommended)
# Create database: activity_test

# Set connection string
export TEST_DATABASE_URL="postgres://user:pass@host:5432/activity_test?sslmode=disable"

# Run tests
cd tests/integration
go test -v
```

## Implementation Details

### Test Helper Changes

The `SetupTestDB` function in `test_helpers.go` now:

1. Checks for `TEST_DATABASE_URL` environment variable
2. If not set:
   - Creates a PostgreSQL container using testcontainers
   - Waits for database to be ready (healthcheck)
   - Returns connection details
3. If set:
   - Uses the provided connection string
4. Stores container reference for cleanup

### Cleanup Process

The `Cleanup()` method in `TestDatabase`:

1. Drops all test tables
2. Closes database connection
3. Terminates container (if started by tests)

### CI/CD Integration

For GitHub Actions, GitLab CI, or other CI systems:

```yaml
# Example GitHub Actions workflow
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.24'
      
      - name: Run integration tests
        run: |
          cd tests/integration
          go test -v -cover -coverprofile=coverage.out
```

No additional services needed - testcontainers uses Docker-in-Docker.

## Makefile Commands Reference

| Command | Description | Mode |
|---------|-------------|------|
| `make test` | Run all tests | Automatic (testcontainers) |
| `make test-short` | Skip performance tests | Automatic |
| `make test-coverage` | Generate coverage report | Automatic |
| `make test-verbose` | Run with race detection | Automatic |
| `make docker-up` | Start PostgreSQL container | Manual |
| `make docker-down` | Stop PostgreSQL container | Manual |
| `make docker-test` | Full docker-compose test cycle | Manual |
| `make docker-logs` | View PostgreSQL logs | Manual |
| `make test-with-external-db` | Use external database | External |
| `make ci` | CI/CD pipeline (coverage) | Automatic |
| `make help` | Show all commands | - |

## Dependencies

The following packages are required:

```go
github.com/testcontainers/testcontainers-go@latest
github.com/testcontainers/testcontainers-go/modules/postgres@latest
github.com/lib/pq
github.com/stretchr/testify
```

These are automatically installed via `go mod download`.

## Troubleshooting

### Docker Not Running

**Error**: `Cannot connect to the Docker daemon`

**Solution**: Start Docker Desktop or Docker daemon

```bash
# macOS
open -a Docker

# Linux
sudo systemctl start docker
```

### Port Already in Use (Docker Compose mode)

**Error**: `port 5432 already allocated`

**Solution**: Stop existing PostgreSQL or change port in `docker-compose.test.yml`

```bash
# Stop existing container
docker stop poc-tm-test-db

# Or change port in docker-compose.test.yml
ports:
  - "5433:5432"  # Use 5433 instead
```

### Container Cleanup Failed

**Error**: Container not removed after tests

**Solution**: Manually remove container

```bash
# List containers
docker ps -a | grep postgres

# Remove specific container
docker rm -f <container-id>

# Or remove all testcontainers
docker rm -f $(docker ps -a | grep testcontainers | awk '{print $1}')
```

### Slow Container Startup

**Issue**: Tests take long to start

**Solution**: Pre-pull PostgreSQL image

```bash
docker pull postgres:15-alpine
```

## Best Practices

1. **Use Automatic Mode for CI/CD**: Most reliable and consistent
2. **Use Docker Compose for Development**: Faster iteration cycles
3. **Run Tests in Parallel**: Use `go test -parallel=4` for faster execution
4. **Clean Up Resources**: Always use `t.Cleanup()` or `defer testDB.Cleanup()`
5. **Isolate Tests**: Use `TruncateAll()` between test cases
6. **Monitor Container Usage**: Check `docker ps` if tests fail unexpectedly

## Performance Considerations

### Container Startup Time
- First run: ~10-15 seconds (image pull + startup)
- Subsequent runs: ~5-7 seconds (startup only)
- Docker Compose: ~3 seconds (container already running)

### Test Execution Time
- All tests: ~30-60 seconds
- Short tests: ~10-20 seconds (no performance tests)
- Performance tests only: ~20-40 seconds

### Resource Usage
- Memory: ~100-200 MB per container
- Disk: ~150 MB (PostgreSQL 15 Alpine image)
- CPU: Minimal (idle most of the time)

## Migration from Manual Setup

If you previously used manual PostgreSQL setup:

1. **Stop Manual PostgreSQL** (if running on port 5432)
   ```bash
   brew services stop postgresql@15
   ```

2. **Remove TEST_DATABASE_URL** from environment
   ```bash
   unset TEST_DATABASE_URL
   ```

3. **Run Tests** (containers start automatically)
   ```bash
   cd tests/integration
   make test
   ```

4. **Optional**: Keep manual setup for other projects
   - Use different ports
   - Or use external database mode when needed

## Future Enhancements

Potential improvements:

- [ ] Container reuse between test runs (Testcontainers Ryuk)
- [ ] Parallel test execution with separate containers
- [ ] PostgreSQL version matrix testing (14, 15, 16)
- [ ] Custom database initialization scripts
- [ ] Snapshot/restore for faster test isolation
- [ ] Integration with test coverage tools
- [ ] Performance benchmarking against real database

## Additional Resources

- [Testcontainers Go Documentation](https://golang.testcontainers.org/)
- [Testcontainers PostgreSQL Module](https://golang.testcontainers.org/modules/postgres/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [Go Testing Documentation](https://pkg.go.dev/testing)
