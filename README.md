# goroutine lab

## Quick Start

### 1. Start PostgreSQL and Redis

```bash
docker compose up -d
```

This will start:
- PostgreSQL on `localhost:5432`
- Redis on `localhost:6379`

### 2. Install Dependencies

```bash
go mod download
```

### 3. Run the Service

```bash
go run main.go
```

The service will:
- Connect to PostgreSQL and run migrations
- Connect to Redis
- Start 5 worker goroutines
- Start HTTP server on `:8080`

## API Endpoints

### Create Job
```bash
curl -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "type": "send_email",
    "attributes": {
      "email": "user@goroutine.com",
      "subject": "Hello goroutine",
      "body": "testing email"
    }
  }'
```

### Get Job
```bash
curl http://localhost:8080/api/v1/jobs/?job_id=<JOB_ID>
```

### Get All Jobs
```bash
curl http://localhost:8080/api/v1/jobs
```

## Job Types

- `send_email` - Requires: `email`, `subject`, `body`
- `send_sms` - Requires: `phone_number`, `message`
- `send_push_notification` - Requires: `device_token`, `message`

## Graceful Shutdown

Press `CTRL+C` to gracefully shutdown:
- Stops accepting new HTTP requests
- Waits for current requests to complete
- Stops all worker goroutines
- Closes database connections

# goroutine-lab
# goroutine-lab
