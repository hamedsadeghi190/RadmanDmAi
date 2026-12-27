# RadmanDmAi

Instagram DM Media Downloader & Automation Platform.

A multi-user SaaS application for connecting eligible Instagram Professional accounts through Meta's official APIs, ingesting supported incoming DM events, detecting shared Instagram media references, and managing authorized media retrieval and secure download links.

## Project status

**Active development — core foundation and initial vertical slices are committed.** The repository currently includes Go API services, PostgreSQL migrations, account registration/login, Instagram Login OAuth flow, webhook verification and ingestion, initial DM normalization, media processing, local storage, expiring download links, and Angular dashboard/inbox/account/media screens.

It is **not production-ready**. No live Meta App Review, business verification, production webhook, or real-account end-to-end test has been completed. Do not promise full automatic downloads for arbitrary shared post/Reel URLs.

## Technology

- Backend: Go 1.27, REST API, modular / Clean Architecture foundations
- Frontend: Angular 22, strict TypeScript, standalone components, Angular Material, Tailwind CSS
- Data: PostgreSQL, Redis-backed authentication rate limiting
- Infrastructure: Redis-backed authentication rate limiting; RabbitMQ is provisioned in Docker Compose, but job dispatch is still pending
- Storage: local filesystem worker; S3-compatible adapter is pending
- Deployment: Docker Compose, Nginx, Linux
- API contract: OpenAPI 3.1 in api/openapi.yaml

## Implemented capabilities

- User registration/login with PBKDF2-SHA256 password hashes, HMAC-signed access JWTs, rotating refresh tokens, and HttpOnly SameSite refresh cookies
- Tenant-scoped account, inbox, dashboard, and media API foundations
- Instagram Business Login OAuth initiation and callback, single-use expiring state, long-lived token exchange, AES-256-GCM token encryption, account listing/disconnection, and webhook subscription attempt
- Meta webhook challenge verification, raw-body HMAC-SHA256 validation, durable idempotent event storage
- Background normalization of supported incoming message webhook events into tenant-scoped messages and attachment metadata
- Instagram post/Reel URL classification; shared post URLs without authorized media bytes are marked for manual review
- Media worker with HTTPS-only Meta CDN host allowlist, public-IP DNS checks, redirects disabled, file size/signature validation, retry scheduling, and local storage
- Expiring tokenized download links with optional maximum download count, link revocation on deletion, and tenant-scoped media management
- Angular login/registration, dashboard metrics, Instagram accounts, DM inbox, and media library screens

## Important Meta limitations

The platform uses official Meta APIs only. It does not collect Instagram passwords, automate browser login, scrape private DMs, extract session cookies, use unofficial private endpoints, or bypass authentication, permissions, rate limits, or content access restrictions.

Only eligible Professional accounts and permissions approved by Meta are supported. A shared post/Reel URL does not itself grant permission or technical access to download the original media. Media is downloaded only from supported, authorized attachment URLs returned by the API. Unsupported/private references must remain unavailable or require manual review.

## Next engineering milestones

1. Complete RabbitMQ outbox/dispatcher and dedicated worker process; add dead-letter handling and observability.
2. Finish media retention, S3-compatible storage, signed-link audit, and cleanup scheduling.
3. Add full processing jobs API/UI, real-time inbox updates, filtering, and pagination.
4. Add rate limiting, audit events, token refresh/revocation lifecycle, and security hardening.
5. Add integration/E2E tests, verify Meta OAuth/webhooks with approved test accounts, and complete App Review.
6. Validate Docker builds and CI on the configured Go/Node toolchains; add production Nginx/TLS, backups, metrics, and deployment runbooks.

## Documentation

See docs/development.md and docs/meta-integration.md.

## License

No license has been selected yet. All rights reserved until a license is added.