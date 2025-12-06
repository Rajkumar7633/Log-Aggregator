# Log Aggregator Service

A scalable, concurrent log aggregation microservice built with Go. This service accepts log events via HTTP API, processes them concurrently using a worker pool, and exposes real-time aggregated statistics.

## Features

- **Log Ingestion**: Accept log events via `POST /logs` endpoint
- **Concurrent Processing**: Worker pool pattern for efficient log processing
- **Real-time Statistics**: Get aggregated statistics via `GET /stats` endpoint
- **Service Filtering**: Filter statistics by service using `GET /stats?service=<name>`
- **Metrics Endpoint**: Expose Go runtime metrics via `GET /metrics` endpoint
- **Persistence**: Automatically flush metrics to `metrics.json` every 30 seconds
- **Background Cleanup**: Prune inactive services every hour
- **Graceful Shutdown**: Ensures all logs are processed before shutdown

## Requirements

- Go 1.21 or higher
- Standard library only (no external dependencies)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd log-aggregator
```

2. Build the application:
```bash
go build -o log-aggregator
```

## Configuration

The service can be configured using environment variables:

- `WORKERS`: Number of worker goroutines (default: 5)
- `PORT`: HTTP server port (default: 8080)

Example:
```bash
export WORKERS=10
export PORT=3000
```

## Running the Service

```bash
./log-aggregator
```

Or run directly with Go:
```bash
go run main.go
```

The service will start on port 8080 (or the port specified by `PORT` environment variable).

## API Endpoints

### POST /logs

Accepts log events in JSON format.

**Request Body:**
```json
{
  "service": "payments",
  "level": "error",
  "message": "failed to process transaction",
  "timestamp": "2025-12-05T10:30:00Z"
}
```

**Response:** `202 Accepted`

**Example:**
```bash
curl -X POST http://localhost:8080/logs \
  -H "Content-Type: application/json" \
  -d '{"service":"payments","level":"error","message":"payment failed","timestamp":"2025-12-05T11:30:00Z"}'
```

### GET /stats

Returns aggregated statistics.

**Response:**
```json
{
  "total_logs": 234,
  "per_service": {
    "payments": 120,
    "users": 80,
    "inventory": 34
  },
  "per_level": {
    "info": 100,
    "warn": 50,
    "error": 84
  },
  "last_updated": "2025-12-05T11:22:33Z"
}
```

**Example:**
```bash
curl http://localhost:8080/stats
```

### GET /stats?service=<name>

Returns filtered statistics for a specific service.

**Example:**
```bash
curl http://localhost:8080/stats?service=payments
```

**Response:**
```json
{
  "service": "payments",
  "log_count": 120,
  "last_timestamp": "2025-12-05T11:22:33Z"
}
```

### GET /metrics

Returns application metrics and Go runtime statistics.

**Example:**
```bash
curl http://localhost:8080/metrics
```

### GET /health

Health check endpoint.

**Example:**
```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "healthy"
}
```

## How to Test

### Running Tests

Run all tests:
```bash
go test ./...
```

Run tests with coverage (required for submission):
```bash
go test ./... -cover
```

Expected output:
```
ok  	log-aggregator/internal/api	coverage: 64.5% of statements
ok  	log-aggregator/internal/core	coverage: 94.9% of statements
ok  	log-aggregator/internal/storage	coverage: 85.7% of statements
```

Run tests with verbose output:
```bash
go test ./... -v
```

### Manual Testing

1. **Start the service:**
   ```bash
   ./log-aggregator
   ```

2. **Send test logs:**
   ```bash
   # Send multiple logs
   curl -X POST http://localhost:8080/logs \
     -H "Content-Type: application/json" \
     -d '{"service":"payments","level":"error","message":"payment failed","timestamp":"2025-12-05T11:30:00Z"}'
   
   curl -X POST http://localhost:8080/logs \
     -H "Content-Type: application/json" \
     -d '{"service":"users","level":"info","message":"user login successful","timestamp":"2025-12-05T11:31:00Z"}'
   ```

3. **Check statistics:**
   ```bash
   curl http://localhost:8080/stats
   ```

4. **Test service filtering:**
   ```bash
   curl http://localhost:8080/stats?service=payments
   ```

5. **Check metrics:**
   ```bash
   curl http://localhost:8080/metrics
   ```

6. **Verify persistence:**
   ```bash
   # Wait 30 seconds, then check
   cat metrics.json
   ```

## Architecture

### Components

- **main.go**: Application entry point, sets up HTTP server and graceful shutdown
- **internal/api/**: HTTP handlers and routing
  - `handler.go`: Request handlers for all endpoints
  - `router.go`: HTTP router setup with middleware
- **internal/core/**: Core business logic
  - `log.go`: Log entry parsing and validation
  - `processor.go`: Worker pool for concurrent log processing
  - `stats.go`: Statistics aggregation and management
- **internal/storage/**: Persistence layer
  - `file_writer.go`: Writes metrics to JSON file

### Concurrency Model

- Uses buffered channels for log queuing
- Worker pool pattern with configurable worker count
- Mutex-based synchronization for thread-safe statistics updates
- Graceful shutdown ensures all queued logs are processed

### Data Flow

1. Log events arrive via `POST /logs`
2. Logs are validated and pushed to buffered channel
3. Worker goroutines consume from channel and update statistics
4. Statistics are exposed via `GET /stats`
5. Metrics are periodically flushed to `metrics.json`

## Design Decisions

1. **Buffered Channels**: Used a buffered channel (1000 capacity) to handle bursts of log events without blocking
2. **Mutex Synchronization**: Used `sync.RWMutex` for efficient read-heavy statistics access
3. **Deep Copy in Snapshots**: Statistics snapshots create deep copies to prevent race conditions
4. **Graceful Shutdown**: Workers process remaining logs in channel before exiting
5. **Periodic Persistence**: Metrics are written to file every 30 seconds to prevent data loss
6. **Background Cleanup**: Inactive services are pruned hourly to prevent memory bloat

## Log Entry Validation

- `service`: Required, non-empty string
- `level`: Required, must be one of: `info`, `warn`, `error`
- `message`: Required, non-empty string
- `timestamp`: Optional, defaults to current time if not provided

## Performance Considerations

- Worker pool size should be tuned based on expected load
- Channel buffer size (1000) can be adjusted for high-throughput scenarios
- Statistics use read locks for concurrent reads, write locks only for updates
- Background cleanup prevents unbounded memory growth

## License

This project is part of a GoLang assignment.

