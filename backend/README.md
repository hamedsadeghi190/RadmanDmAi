# Go Backend

Initial API entrypoint and health check are in `cmd/api`.

## Run locally

```bash
cd backend
go run ./cmd/api
```

Then visit `http://localhost:8080/health/live`.

## Next implementation milestones

1. Configuration loading and structured logging
2. HTTP routing, request IDs, recovery, CORS, and rate limiting
3. PostgreSQL migrations and repository interfaces
4. Authentication, refresh-token rotation, and tenant authorization
5. Meta OAuth and webhook verification after reviewing current official API requirements
6. RabbitMQ worker, idempotent event processing, and media pipeline
