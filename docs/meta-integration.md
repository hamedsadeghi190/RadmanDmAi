# Meta / Instagram Messaging Integration Notes

Documentation review date: 2026-12-27. Re-check before each release because permissions, products, and endpoint behavior can change.

## Supported integration direction

The current implementation uses Instagram API with Instagram Login / Business Login for eligible Professional accounts. Requested permissions:

- instagram_business_basic
- instagram_business_manage_messages

Meta also documents a Facebook Login / Messenger Platform path with a linked Facebook Page and a different permission set (including instagram_basic, instagram_manage_messages, and pages_manage_metadata). Do not mix the token hosts, login flows, or permission names.

## Messaging limitations

- The Messaging API is for eligible Instagram Professional accounts, not ordinary consumer accounts.
- App Review / Advanced Access is required to serve people who are not app-role testers.
- The recipient must initiate the conversation before the app can message them under documented messaging rules.
- A post URL shared in a DM is not equivalent to an authorization grant to download that post's original media.
- Only retrieve media URLs or attachment bytes returned through documented, authorized API fields. Do not crawl Instagram pages, scrape HTML, use private endpoints, or follow arbitrary links.
- A shared post/Reel reference may be represented as a URL only; it is marked needs_manual_review because a page URL alone is not a supported media byte source.

## Configure Meta App

1. Create a Meta app and add the Instagram product with Instagram Login / Business Login.
2. Configure the exact OAuth redirect URI from META_REDIRECT_URI.
3. Request instagram_business_basic and instagram_business_manage_messages.
4. Complete business verification and App Review / Advanced Access as required for accounts outside app roles.
5. Configure the Instagram webhook callback as https://your-domain.example/api/v1/webhooks/instagram.
6. Use the same random value for Meta's webhook verify token and META_WEBHOOK_VERIFY_TOKEN.
7. Set META_APP_SECRET, META_APP_ID, and META_TOKEN_ENCRYPTION_KEY. Never place these in Angular environment files.
8. Ensure messaging webhook fields are enabled and subscribe each connected account.

## Implemented integration behavior

- OAuth state is cryptographically random, stored hashed, expires after ten minutes, and is consumed once.
- Authorization tokens are exchanged server-side and encrypted with AES-256-GCM before database persistence.
- The app attempts to subscribe the connected account to the messages webhook field.
- Incoming webhook POST bodies are verified with X-Hub-Signature-256 using the exact raw body before durable persistence.
- Event ingestion is deduplicated and message normalization is tenant-scoped.
- Media worker downloads only authorized attachment URLs from allowlisted Meta CDN hosts. It does not fetch Instagram post/Reel pages.

## Operational caveats

- The OAuth and webhook integration has not yet been validated against a live Meta developer app in this repository.
- Token refresh, explicit remote permission revocation, complete permission-health monitoring, and RabbitMQ outbox dispatch remain pending.
- A connected account can be shown as subscription_required if Meta rejects the webhook subscription call.
- Do not enable public customer onboarding until Meta App Review, business verification, security tests, and live webhook tests are complete.

## Official references

- https://developers.facebook.com/docs/messenger-platform/instagram/
- https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/
- https://developers.facebook.com/docs/graph-api/webhooks/getting-started/webhooks-for-instagram/
- https://developers.facebook.com/docs/graph-api/reference/message/