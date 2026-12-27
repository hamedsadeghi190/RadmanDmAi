# Meta / Instagram Messaging Integration Notes

**Verified against Meta developer documentation on 2026-12-27.** Re-check before each release because permissions, products, and endpoint behavior can change.

## Supported integration direction

Use the Instagram API with Instagram Login and its Business Login flow for newly onboarded eligible Professional accounts where available. The current documented permission names for this setup include:

- `instagram_business_basic`
- `instagram_business_manage_messages`

Meta also documents a Facebook Login / Messenger Platform path with a linked Facebook Page and a different permission set (including `instagram_basic`, `instagram_manage_messages`, and `pages_manage_metadata`). Do not mix the two token hosts, login flows, or permission names. Keep the chosen integration mode explicit in configuration and persisted account metadata.

## Messaging limitations

- The Messaging API is for eligible Instagram Professional accounts, not ordinary consumer accounts.
- App Review / Advanced Access is required to serve people who are not app-role testers.
- The recipient must initiate the conversation before the app can message them under the documented messaging rules.
- Meta's message object documentation describes attachment fields and shared items, but a post URL shared in a DM is not equivalent to an authorization grant to download that post's original media.
- Only retrieve media URLs or attachment bytes returned through documented, authorized API fields. Do not crawl Instagram pages, scrape HTML, use private endpoints, or follow arbitrary links.
- Some shared post/Reel references may be represented as URLs only; the application must show `unsupported` or `needs_manual_review` if no supported authorized retrieval method is returned.

## Webhook configuration

1. Configure the Instagram webhook product and subscribe to the documented messaging fields in Meta App Dashboard.
2. Expose `GET /api/v1/webhooks/instagram` for the `hub.mode`, `hub.verify_token`, and `hub.challenge` verification handshake.
3. Expose `POST /api/v1/webhooks/instagram` over HTTPS.
4. Validate `X-Hub-Signature-256` using the Meta App Secret and the exact raw request body.
5. Persist events durably before returning HTTP 200; deduplicate deliveries and process asynchronously.
6. Subscribe each connected account using the endpoint and fields specified by the selected login/API setup.

## Official references

- [Instagram Messaging API](https://developers.facebook.com/docs/messenger-platform/instagram/)
- [Instagram API with Instagram Login](https://developers.facebook.com/docs/instagram-platform/instagram-api-with-instagram-login/)
- [Meta webhook setup for Instagram](https://developers.facebook.com/docs/graph-api/webhooks/getting-started/webhooks-for-instagram/)
- [Message Graph API reference](https://developers.facebook.com/docs/graph-api/reference/message/)

## Current implementation boundary

The repository currently implements the webhook verification handshake, signature verification, payload persistence, and URL classification. OAuth account linking, subscription management, full webhook event normalization, worker dispatch, and media storage are not yet complete. Do not enable production onboarding until those modules and Meta App Review are complete.
