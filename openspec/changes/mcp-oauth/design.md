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
- The web login's email linking, which does not check `email_verified`. This needs its own fix, and matters more once a web login can grant long-lived MCP access.

## Decisions

### 1. itemized issues its own tokens

itemized is both resource server and authorization server. The identity provider only signs people in.

*Rejected:* validating provider tokens (opaque tokens, per-application issuers and pairwise `sub` values differ per provider), and proxying to the provider's OAuth endpoints (still depends on its registration support).

### 2. Library: authelia.com/provider/oauth2 v0.4.8

It covers PKCE, refresh rotation, revocation, RFC 7591, CIMD, RFC 8707, RFC 8414, RFC 9207 and RFC 9728, and leaves storage, login and consent to us. Start from its OAuth 2.1 profile and run `ValidateOAuth21Profile` in a test.

Risks: it is v0.x with effectively one maintainer, CIMD was added on 2026-11-05, and it requires Go 1.27. The Go vulnerability database listed no entry for this module on 2026-12-24. Keep all imports in `internal/oauth/` so a replacement stays local.

*Rejected:* `ory/fosite` (no commits since July 2025), `zitadel/oidc` (no registration or CIMD server support found), `giantswarm/mcp-oauth` (built around an upstream provider, no SQLite store, heavy dependencies).

### 3. Opt-in, with a fixed issuer

Enabled by `MCP_OAUTH_ENABLED=true`. The issuer is the configured Base URL (`BASE_URL` or the stored setting), never one derived from request headers. Without an `https` Base URL the feature stays off and logs why. When off, none of the new routes exist and `/mcp` behaves as today.

### 4. Endpoints

Relative to the Base URL:

- `/.well-known/oauth-protected-resource/mcp`
- `/.well-known/oauth-authorization-server`
- `/oauth/authorize`, `/oauth/token`, `/oauth/register`, `/oauth/revoke`

With a subpath, RFC 8414 and RFC 9728 put the well-known segment before the subpath, at the host root (`/.well-known/oauth-authorization-server/itemized`). itemized serves those forms too, and the docs say the reverse proxy must forward them.

A 401 from `/mcp` carries `WWW-Authenticate: Bearer resource_metadata="...", scope="mcp"`.

### 5. Consent in the web app

`/oauth/authorize` validates the request, keeps it in memory for 10 minutes and redirects to `/oauth/consent/:id`. The existing login screen handles signed-out users. The page shows the client name, the redirect host and the signed-in user, with a warning for loopback redirects.

Approval is a `POST` that requires a session cookie (never an API or OAuth token) and a same-origin request. Consent is asked on every authorization.

### 6. Tokens and clients

- One scope, `mcp`. PKCE `S256` is required.
- Tokens are opaque HMAC tokens. Only signatures are stored. The HMAC secret is generated once and kept in its own table, not in `settings`.
- Access tokens last 1 hour. Refresh tokens rotate, with a 30 day limit from consent, matching web sessions. A 10 second reuse grace period covers concurrent refreshes. Later reuse revokes the grant.
- Refresh tokens are issued without requiring `offline_access`.
- Every token is bound to the resource `<Base URL>/mcp`.
- CIMD documents are fetched with the library's special-use address guard. Registration is anonymous and rate limited per IP, and unused registrations are removed after 24 hours.

### 7. Authentication on /mcp

`itm_` tokens and sessions take the current path. Other bearer tokens are looked up as OAuth access tokens. A valid one loads the user from the database (so role changes apply at once) and sets both `WithAuth` and `WithAPITokenAuth(true)`. The latter keeps sensitive custom fields hidden. `/api/` rejects OAuth tokens.

### 8. Storage

A new migration adds tables for clients, CIMD cache, codes, PKCE requests, tokens, grants and the secret. Rows belonging to a user cascade on delete. With one SQLite connection, the store must implement the library's `Transactional` interface and run every query inside an open transaction on that transaction, or it deadlocks.

## Risks

- A flaw here exposes a household's inventory to the internet. The feature is opt-in, and `/security-review` is part of verification.
- Provider-side account removal does not reach existing grants until the 30 day limit. An admin can delete the user or revoke the grant.

## Open Questions

- Do claude.ai and the other target clients complete CIMD registration against this library's metadata? The first task answers this before anything else is built.
