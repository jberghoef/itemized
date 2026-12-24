# Design: OAuth for the MCP Server

## Context

- `/mcp` is wrapped in `requireAuthMiddleware`, the same as `/api/`. MCP tools call REST routes in-process with the request context.
- Web login already covers local passwords and OIDC, including forced OIDC, auto-provisioning and admin group sync.
- `auth.IsAPITokenAuth` marks API token requests. Routes use it to withhold sensitive custom field values and to refuse changes to field definitions.
- SQLite runs with one open connection.
- The pairing flow (`/pair/:code`) already has an approve/deny page with rate limiting.

See proposal.md for motivation. The protocol reference is the MCP authorization specification, revision 2026-07-28.

## Goals / Non-Goals

**Goals:**
- A user connects an MCP client with only the MCP URL
- Works with any identity provider that works for web login today, and with local accounts
- No configuration needed at the identity provider

**Non-Goals:**
- OAuth for `/api/`
- Accepting tokens issued by an external provider
- Scopes per tool
- Home Assistant mode and demo mode

## Decisions

### 1. itemized issues its own tokens

itemized is both resource server and authorization server. The identity provider only signs people in.

*Rejected:* validating provider tokens (opaque tokens, per-application issuers and pairwise `sub` values differ per provider), and proxying to the provider's OAuth endpoints (still depends on its registration support).

### 2. Library: authelia.com/provider/oauth2 v0.4.8

It covers PKCE, refresh rotation, revocation, RFC 7591, CIMD, RFC 8707, RFC 8414, RFC 9207 and RFC 9728, and leaves storage, login and consent to us. Start from its OAuth 2.1 profile and run `ValidateOAuth21Profile` in a test.

Risks: it is v0.x with effectively one maintainer, CIMD was added on 2026-11-05, and it requires Go 1.27. The Go vulnerability database listed no entry for this module on 2026-12-24. Keep all imports in `internal/oauth/` so a replacement stays local.

*Rejected:* `ory/fosite` (no commits since July 2025), `zitadel/oidc` (no registration or CIMD server support found), `giantswarm/mcp-oauth` (built around an upstream provider, no SQLite store, heavy dependencies).

### 3. Opt-in, with a fixed issuer

`MCP_OAUTH_ENABLED=true` is read at startup and registers the routes. Without it they don't exist and `/mcp` behaves as today.

The Base URL is evaluated on every request, because an admin can change the stored setting while the server runs. Only a configured value counts (`BASE_URL` or the setting), never one derived from request headers. Without an `https` value the OAuth routes answer 404, `/mcp` sends no challenge and rejects OAuth tokens, and the system logs why. No restart is needed once one is saved. The provider instance is cached per Base URL.

Each grant records the issuer it was made for. A grant whose issuer differs from the current one is rejected for access and refresh, so changing the Base URL means authorizing again.

### 4. Endpoints

Relative to the Base URL:

- `/.well-known/oauth-protected-resource/mcp`
- `/.well-known/oauth-authorization-server`
- `/oauth/authorize`, `/oauth/token`, `/oauth/register`, `/oauth/revoke`

With a subpath, RFC 8414 and RFC 9728 put the well-known segment before the subpath, at the host root (`/.well-known/oauth-authorization-server/itemized`). itemized serves those forms too, and the docs say the reverse proxy must forward them.

A 401 from `/mcp` carries `WWW-Authenticate: Bearer resource_metadata="...", scope="mcp"`.

### 5. Consent in the web app

`/oauth/authorize` validates the request, keeps it in memory for 10 minutes and redirects to `/oauth/consent/:id`. The existing login screen handles signed-out users. The page shows the client name, the redirect host and the signed-in user, with a warning for loopback redirects.

Anyone can create a pending request, so the store is bounded like the pairing store: at most 100 entries, at most 5 per client IP, 2 KB per `state`, and the endpoint is rate limited per IP. A full store refuses new requests with 429.

Approval is a `POST` that requires a session cookie (never an API or OAuth token) and a same-origin request. Consent is asked on every authorization.

### 6. Tokens and clients

- One scope, `mcp`. PKCE `S256` is required.
- Tokens are opaque HMAC tokens with the prefix `ito_` (`ito_at_`, `ito_rt_`, `ito_ac_`), which must not start with the API token prefix `itm_`. Only signatures are stored. The HMAC secret is generated once and kept in its own table, not in `settings`.
- Access tokens last 1 hour. Refresh tokens rotate, with a 30 day limit from consent, matching web sessions.
- Using a rotated refresh token again revokes the grant. There is no grace period: the library applies one only to confidential or sender-constrained clients, and MCP clients are public without DPoP. A client that refreshes twice at once, or retries after a lost response, has to authorize again. We accept that over widening the replay window.
- Refresh tokens are issued without requiring `offline_access`.
- Every token is bound to the resource `<Base URL>/mcp`.
- CIMD documents are fetched with the library's special-use address guard. Registration is anonymous and rate limited per IP, and unused registrations are removed after 24 hours.

### 7. Authentication on /mcp

Bearer tokens starting with `ito_at_` are looked up as OAuth access tokens. Everything else, including `itm_` tokens, bearer session tokens and cookies, takes the current path. A valid one loads the user from the database (so role changes apply at once) and sets both `WithAuth` and `WithAPITokenAuth(true)`. The latter keeps sensitive custom fields hidden. `/api/` rejects OAuth tokens.

### 8. Registration defaults and loopback redirects

Library defaults would refuse common native clients. In v0.4.8 an omitted `application_type` means `web`, an omitted `token_endpoint_auth_method` means `client_secret_basic`, and `http://localhost` is rejected for both `web` and `native` (only `127.0.0.1` and `[::1]` pass). The same validator runs on CIMD documents.

- A registration with only loopback redirect URIs and no `application_type` is treated as `native`.
- An omitted `token_endpoint_auth_method` becomes `none`.
- `http://localhost` is accepted as a loopback redirect, with any port, like the IP literals. This needs our own wrapper around the library's validator and a client redirect comparison strategy.

RFC 8252 section 8.3 discourages `localhost` because another process or a changed hosts file can intercept it. PKCE and the consent screen limit that. The spike confirms whether the wrapper is possible; if not, stop and revisit decision 2.

### 9. Revocation

A user revokes their own connected clients in Settings. An admin can revoke any user's under Users & SSO, without deleting the account. Grants are also revoked when a password changes (`Service.UpdateAccount` with a new password, `Service.ResetPassword`), in the same transaction, and cascade when a user is deleted. Logout does not revoke: the client is a separate connection.

### 10. Storage

A new migration adds tables for clients, CIMD cache, codes, PKCE requests, tokens, grants and the secret. Rows belonging to a user cascade on delete. With one SQLite connection, the store must implement the library's `Transactional` interface and run every query inside an open transaction on that transaction, or it deadlocks.

## Risks

- A flaw here exposes a household's inventory to the internet. The feature is opt-in, and `/security-review` is part of verification.
- Provider-side account removal does not reach existing grants until the 30 day limit. An admin can revoke the grant, reset the password or delete the user.

## Open Questions

- Do claude.ai and the other target clients complete CIMD registration against this library's metadata? The first task answers this before anything else is built.
