# Local Development

## Prerequisites

- Docker Engine and Docker Compose v2
- Git
- For running components outside Docker: Go 1.27.5 and Node.js 26

## Start the stack

1. Clone the repository.
2. Copy .env.example to .env.
3. Set unique local values for POSTGRES_PASSWORD, RABBITMQ_PASSWORD, and JWT_SECRET.
4. Generate a 32-byte token-encryption key with openssl rand -base64 32 and set META_TOKEN_ENCRYPTION_KEY.
5. Add Meta app credentials and callback configuration when you are ready to test OAuth.
6. Run docker compose up --build.

The stack starts PostgreSQL, Redis, RabbitMQ, the Go API, a separate media worker, and the Angular frontend. Local filesystem storage is the default. To run MinIO for S3-compatible development, set STORAGE_DRIVER=s3 in .env and run docker compose --profile s3 up --build. The MinIO console is available at http://localhost:9001. When running Go binaries directly on the host instead of in Compose, set S3_ENDPOINT=http://localhost:9000. The API and worker create the configured bucket if it does not exist. The API owns webhook ingestion and the transactional outbox dispatcher. The worker consumes durable media-processing messages and also polls PostgreSQL as a recovery path if RabbitMQ is temporarily unavailable.

## Development endpoints

| Service | URL |
|---|---|
| Angular application | http://localhost:8088 |
| Go API liveness | http://localhost:8080/health/live |
| Go API readiness | http://localhost:8080/health/ready |
| RabbitMQ management | http://localhost:15672 |
| PostgreSQL | localhost:5432 |
| Redis | localhost:6379 |
| Public download endpoint | http://localhost:8080/downloads/{token} |

The API and worker apply embedded SQL migrations during startup. The webhook endpoint is /api/v1/webhooks/instagram; configure its public HTTPS URL and matching verify token in Meta App Dashboard before testing delivery. Set META_REDIRECT_URI to the exact public OAuth callback URL registered in Meta. In production, PUBLIC_DOWNLOAD_BASE_URL must be an HTTPS origin without a trailing /downloads path.

## Run backend checks

From the backend directory, run:

```sh
go mod tidy
go test ./...
go vet ./...
```

## Run frontend

From the frontend directory, run:

```sh
npm install
npm start
```

## Current implementation boundaries

- Account authentication and Instagram OAuth routes are implemented, but live OAuth must be validated against a configured Meta app and eligible test account.
- Webhook deliveries are persisted and normalized asynchronously by a PostgreSQL-backed processor. Redis is used for fixed-window authentication rate limiting (20 requests per minute per source IP).
- Media jobs are inserted with outbox events in the same PostgreSQL transaction. The dispatcher publishes persistent RabbitMQ messages with publisher confirms. The dedicated worker acknowledges successfully handled jobs, retries transient failures through the database schedule, and routes malformed queue messages to a dead-letter queue.
- The worker also polls the database periodically, so a temporary RabbitMQ outage does not make queued media jobs permanently unavailable.
- Media processing only accepts HTTPS URLs on allowlisted Meta CDN hostnames and validates public DNS destinations and file signatures. Arbitrary Instagram post/Reel page URLs are not fetched.
- Media persistence is behind an object-store interface. STORAGE_DRIVER=local uses the shared Docker media volume; STORAGE_DRIVER=s3 uses AWS S3 or MinIO with path-style-compatible endpoint support and a bucket created at startup. Keep the bucket private; downloads are streamed through the authenticated application endpoint. Automated retention cleanup and bucket lifecycle policy remain pending.
- CI runs Go tests, Go vet, the Angular production build, and the API/worker Docker image build. Docker Compose runtime integration and service-to-service smoke tests remain pending.

### Media retention and object cleanup

Each tenant can configure `user_settings.media_retention_days` (1–3650 days); accounts without a settings row use the 90-day default. The worker periodically tombstones expired media, revokes its download links, adjusts storage usage, writes an audit event, and enqueues physical object deletion in the database transaction. User-initiated media deletion uses the same durable cleanup queue. Physical deletion is delayed by 10 minutes to avoid racing active downloads; failed object-store deletions are retried with bounded exponential backoff, and expired worker leases are reclaimed after a crash. Cleanup queue rows are removed only after the object store confirms deletion.
