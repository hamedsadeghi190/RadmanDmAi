# RadmanDmAi

Instagram DM Media Downloader & Automation Platform.

A multi-user SaaS application for connecting eligible Instagram Professional accounts through Meta's official APIs, ingesting supported incoming DM events, detecting shared Instagram media references, and managing authorized media retrieval and secure download links.

## Project status

**Active development — core foundation and initial vertical slices are committed.** The repository currently includes Go API services, PostgreSQL migrations, account registration/login, Instagram Login OAuth flow, webhook verification and ingestion, initial DM normalization, media processing, local storage, expiring download links, and Angular dashboard/inbox/account/media screens.

It is **not production-ready**. No live Meta App Review, business verification, production webhook, or real-account end-to-end test has been completed. Do not promise full automatic downloads for arbitrary shared post/Reel URLs.

## Technology

- Backend: Go 1.27, REST API, modular / Clean Architecture foundations
- Frontend: Angular 22, strict TypeScript, standalone components, Angular Material, Tailwind CSS
- Data: PostgreSQL, Redis-backed authentication rate limiting, RabbitMQ durable media queue
- Infrastructure: Redis-backed authentication rate limiting, PostgreSQL transactional outbox, RabbitMQ publisher confirms, dedicated media worker, and dead-letter queue
- Storage: local filesystem or S3-compatible storage (AWS S3 / MinIO); selectable via STORAGE_DRIVER. For local MinIO, use the Compose s3 profile.
- Deployment: Docker Compose, Nginx, Linux
- API contract: OpenAPI 3.1 in api/openapi.yaml

## Implemented capabilities

- User registration/login with PBKDF2-SHA256 password hashes, HMAC-signed access JWTs, rotating refresh tokens, and HttpOnly SameSite refresh cookies
- Tenant-scoped account, inbox, dashboard, and media API foundations
- Instagram Business Login OAuth initiation and callback, single-use expiring state, long-lived token exchange, AES-256-GCM token encryption, account listing/disconnection, and webhook subscription attempt
- Meta webhook challenge verification, raw-body HMAC-SHA256 validation, durable idempotent event storage
- Background normalization of supported incoming message webhook events into tenant-scoped messages and attachment metadata
- Transactional outbox for media jobs, RabbitMQ publisher confirms, a dedicated worker binary, and a dead-letter queue for malformed messages
- Instagram post/Reel URL classification; shared post URLs without authorized media bytes are marked for manual review
- Media worker with HTTPS-only Meta CDN host allowlist, public-IP DNS checks, redirects disabled, file size/signature validation, retry scheduling, and local storage; worker runs as a separate process and consumes durable RabbitMQ messages
- Expiring tokenized download links with optional maximum download count, link revocation on deletion, and tenant-scoped media management
- Angular login/registration, dashboard metrics, Instagram accounts, DM inbox, and media library screens

## Important Meta limitations

The platform uses official Meta APIs only. It does not collect Instagram passwords, automate browser login, scrape private DMs, extract session cookies, use unofficial private endpoints, or bypass authentication, permissions, rate limits, or content access restrictions.

Only eligible Professional accounts and permissions approved by Meta are supported. A shared post/Reel URL does not itself grant permission or technical access to download the original media. Media is downloaded only from supported, authorized attachment URLs returned by the API. Unsupported/private references must remain unavailable or require manual review.

## Next engineering milestones

1. Add queue metrics, alerting, and integration tests for outbox publishing, redelivery, and dead-letter handling.
2. Finish media retention, signed-link audit, and scheduled cleanup of soft-deleted objects.
3. Add real-time inbox updates, advanced filtering, and scalable pagination.
4. Complete audit events, remote permission revocation, and remaining security hardening.
5. Add integration/E2E tests, verify Meta OAuth/webhooks with approved test accounts, and complete App Review.
6. Validate Docker Compose runtime and service-to-service behavior; add production Nginx/TLS, backups, metrics, and deployment runbooks.

## Documentation

See docs/development.md and docs/meta-integration.md.

## License

No license has been selected yet. All rights reserved until a license is added.

### Media retention and object cleanup

Each tenant can configure `user_settings.media_retention_days` (1–3650 days); accounts without a settings row use the 90-day default. The worker periodically tombstones expired media, revokes its download links, adjusts storage usage, writes an audit event, and enqueues physical object deletion in the database transaction. User-initiated media deletion uses the same durable cleanup queue. Physical deletion is delayed by 10 minutes to avoid racing active downloads; failed object-store deletions are retried with bounded exponential backoff, and expired worker leases are reclaimed after a crash. Cleanup queue rows are removed only after the object store confirms deletion.
