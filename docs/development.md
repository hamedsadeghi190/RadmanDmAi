# Local Development

## Prerequisites

- Docker Engine and Docker Compose v2
- Git
- For running components outside Docker: Go 1.27.5 and Node.js 26

## Start the stack

1. Clone the repository.
2. Copy `.env.example` to `.env`.
3. Set unique local values for `POSTGRES_PASSWORD` and `RABBITMQ_PASSWORD`.
4. Run:

```bash
docker compose up --build
```

The current development endpoints are:

| Service | URL |
|---|---|
| Angular application | http://localhost:8088 |
| Go API liveness | http://localhost:8080/health/live |
| Go API readiness | http://localhost:8080/health/ready |
| RabbitMQ management | http://localhost:15672 |
| PostgreSQL | localhost:5432 |
| Redis | localhost:6379 |

The API applies embedded SQL migrations during startup. The webhook endpoint is `/api/v1/webhooks/instagram`; configure its HTTPS public URL and matching verify token in Meta App Dashboard before testing Meta delivery.

## Run backend tests

```bash
cd backend
go test ./...
go vet ./...
```

## Run frontend

```bash
cd frontend
npm install
npm start
```

## Current implementation status

The repository has a running-service foundation, PostgreSQL schema/migrations, liveness/readiness endpoints, Meta webhook challenge and HMAC signature validation, durable webhook payload storage, and a conservative Instagram post/Reel URL classifier. Authentication, OAuth account connection, normalized DM extraction, RabbitMQ worker execution, file storage/download links, complete API resources, and production CI/CD remain implementation milestones. Do not treat the dashboard's blank metric values as live metrics.
