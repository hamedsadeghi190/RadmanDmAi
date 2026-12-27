# Initial Architecture

## System context

RadmanDmAi is a multi-tenant SaaS platform. Users authorize eligible Instagram Professional accounts through Meta's supported OAuth flow. Official webhooks deliver supported messaging events to the backend. The backend validates and deduplicates events, persists allowed message metadata, detects supported media URLs, and schedules permitted processing jobs. Workers update job state and store retrievable media only where access and platform rules permit. The Angular client presents account, inbox, media, and job status.

## Components

- **Angular SPA:** user workflows, API client, guarded routes, responsive dashboard
- **Go API:** authentication, tenant-scoped REST resources, OAuth callback, webhook endpoint
- **PostgreSQL:** users, connected accounts, webhook events, messages, media metadata, jobs, links, audit records
- **Redis:** cache, rate-limit counters, short-lived coordination (not source of truth)
- **RabbitMQ:** durable asynchronous job dispatch and retry/dead-letter handling
- **Worker:** idempotent job execution, authorized retrieval, validation, storage, and status updates
- **Object storage:** local development storage; S3-compatible storage for production

## Trust boundaries and controls

- Verify Meta webhook signatures and OAuth state; reject untrusted callbacks
- Encrypt credentials/tokens at rest and redact secrets from logs
- Scope every data access by authenticated tenant and resource ownership
- Treat user-supplied URLs and remote media as hostile; validate redirects, DNS/IP destinations, content type, size, and file signatures to mitigate SSRF and malicious files
- Never collect Instagram passwords or use browser automation, unofficial private endpoints, or access-control bypasses
- Use explicit statuses for unsupported, inaccessible, expired, or unauthorized media

## Processing lifecycle

`received -> validated -> deduplicated -> persisted -> classified -> queued (if eligible) -> processing -> completed | failed | unsupported | needs_authorization`

Webhook delivery and worker execution must be idempotent. Retry transient errors with bounded exponential backoff; route exhausted retries to a dead-letter queue. Keep audit and operational metadata while applying retention/deletion policies to message content and media.

## Important integration dependency

Meta API capabilities, Instagram account eligibility, messaging permissions, webhook subscriptions, media access rules, and App Review requirements can change. Confirm the current official documentation and access granted to the app before promising automatic DM ingestion or media download functionality.