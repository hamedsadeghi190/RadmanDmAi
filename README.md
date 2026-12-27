# RadmanDmAi

Instagram DM Media Downloader & Automation Platform.

A secure, multi-user SaaS application for connecting eligible Instagram Professional accounts through Meta's official APIs, processing supported incoming DM events, detecting shared Instagram media links, and managing authorized media retrieval and secure download links.

## Project status

**Early development — architecture and foundation.** No production Instagram integration is available yet. Feature availability depends on Meta API permissions, account eligibility, app review, and platform restrictions.

## Planned technology stack

- **Backend:** Go, REST API, Clean / Hexagonal Architecture
- **Frontend:** Angular, TypeScript, Angular Material, Tailwind CSS
- **Data:** PostgreSQL, Redis
- **Background processing:** RabbitMQ and Go workers
- **Deployment:** Docker Compose, Nginx, Linux, local or S3-compatible object storage
- **API documentation:** OpenAPI 3.1

## Core planned capabilities

- Multi-tenant authentication, account isolation, and audit trails
- Official Meta OAuth connection and supported Instagram webhooks
- DM event ingestion, deduplication, and message management
- Instagram media-link detection and policy-compliant retrieval
- Background jobs, retry handling, status tracking, and observability
- Secure, expiring download links and storage management
- Responsive dashboard with account, inbox, media, and job views

## Compliance and security

This project will use official Meta APIs and documented permissions only. It will not collect Instagram passwords, automate browser logins, scrape private DMs, extract session cookies, use unofficial private APIs, or bypass Meta authentication, authorization, or rate limits. A shared post URL does not imply access to private or restricted media. Unsupported or inaccessible content must return a clear status rather than attempting an unauthorized workaround.

Before implementation, verify current Meta API capabilities, account-type eligibility, required permissions, webhook setup, and App Review requirements.

## Planned repository structure

```text
.
├── backend/              # Go API and worker services
├── frontend/             # Angular web application
├── deploy/               # Docker, Nginx, and deployment configuration
├── docs/                 # Architecture, API, Meta setup, and operations guides
├── migrations/           # Database migrations
├── scripts/              # Development and maintenance scripts
├── .env.example          # Non-secret configuration template
├── docker-compose.yml
└── README.md
```

## Development principles

- Tenant isolation and least-privilege authorization by default
- Idempotent webhook and background-job processing
- Secrets encrypted at rest and never written to logs
- Input validation, SSRF protection, safe file validation, and rate limiting
- Automated tests, structured logs, health checks, and graceful shutdown
- Incremental delivery with documented setup and deployment steps

## License

License not yet selected. All rights reserved until a license is added.