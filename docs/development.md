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

The API applies embedded SQL migrations during startup. The webhook endpoint is /api/v1/webhooks/instagram; configure its public HTTPS URL and matching verify token in Meta App Dashboard before testing delivery. Set META_REDIRECT_URI to the exact public OAuth callback URL registered in Meta. In production, PUBLIC_DOWNLOAD_BASE_URL must be an HTTPS origin without a trailing /downloads path.

## Run backend checks

From the backend directory, run go test ./... and go vet ./....

## Run frontend

From the frontend directory, run npm install and npm start.

## Current implementation boundaries

- Account authentication and Instagram OAuth routes are implemented, but live OAuth must be validated against a configured Meta app and eligible test account.
- Webhook deliveries are persisted and normalized asynchronously by a PostgreSQL-backed worker. Redis is used for fixed-window authentication rate limiting (20 requests per minute per source IP). RabbitMQ is provisioned in Compose but job dispatch through RabbitMQ/outbox is not yet wired.
- Media jobs are processed by a DB-polling worker. It only accepts HTTPS URLs on allowlisted Meta CDN hostnames and validates public DNS destinations and file signatures. Arbitrary Instagram post/Reel page URLs are not fetched.
- The media library, expiring links, one-time limits, and local file serving are implemented. S3-compatible storage and automated retention cleanup remain pending.
- The CI workflow is committed, but GitHub Actions has not yet reported a run for this repository. A successful build/test result must not be assumed.