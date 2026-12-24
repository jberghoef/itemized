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

### 8. Extensions the library needs

A spike against v0.4.8 (2026-12-24, `spike/`) ran registration, authorization with PKCE, code exchange, refresh and refresh reuse in memory. It used a copy of Claude Code's metadata document, which declares `http://localhost/callback` and `http://127.0.0.1/callback` as a `native` client.

Without our code, registration rejects that document and every loopback DCR request: an omitted `application_type` means `web`, and `http://localhost` is refused for `web` and `native` alike. With the extensions below every flow passed on both paths.

- Redirect validator: wrap the library's validator (`NewLocalValidator` for DCR, `NewLocalMetadataDocumentValidator` for CIMD). It validates a copy of the metadata with host `localhost` rewritten to `127.0.0.1`, and stores what the client sent. Authorization-time matching needs nothing: the library already accepts `localhost` on any port for native clients. Replacing the DCR validator list drops the library's default rejection of `sector_identifier_uri`, so the wrapper must reject it itself.
- Registration defaults (metadata strategy, chaining the default one): only loopback redirect URIs and no `application_type` means `native`; no `token_endpoint_auth_method` means `none`.
- Scope grant: set `scope` to `mcp` for DCR clients (metadata strategy) and CIMD clients (`cimd.Config.Filter`). Otherwise `scope=mcp` is refused.
- Open registration: the library's endpoint strategy always demands an access token. Implement `ClientRegistrationEndpointAuthStrategy` to allow registration and refuse client management (RFC 7592).
- Config: `RefreshTokenScopes: []string{}` issues refresh tokens without `offline_access`. `RFC7591ClientRegistrationScopes` must not contain `mcp`, or it is stripped from every client.

A reused refresh token and the rest of its grant both return `invalid_grant`, which Claude expects.

RFC 8252 section 8.3 discourages `localhost` because another process or a changed hosts file can intercept it. PKCE and the consent screen limit that.

### 9. Revocation

A user revokes their own connected clients in Settings. An admin can revoke any user's under Users & SSO, without deleting the account. Grants are also revoked when a password changes (`Service.UpdateAccount` with a new password, `Service.ResetPassword`), in the same transaction, and cascade when a user is deleted. Logout does not revoke: the client is a separate connection.

### 10. Storage

A new migration adds tables for clients, CIMD cache, codes, PKCE requests, tokens, grants and the secret. Rows belonging to a user cascade on delete. With one SQLite connection, the store must implement the library's `Transactional` interface and run every query inside an open transaction on that transaction, or it deadlocks.

## Risks

- A flaw here exposes a household's inventory to the internet. The feature is opt-in, and `/security-review` is part of verification.
- Provider-side account removal does not reach existing grants until the 30 day limit. An admin can revoke the grant, reset the password or delete the user.

## Open Questions

Not covered by the spike, and checked by task 1.2 against real clients:

- Do claude.ai and Claude Code complete the flow over the network? Anthropic publishes no metadata document for claude.ai's hosted flow, so it may use DCR.
- Does either client refresh concurrently? Claude's documentation does not say.
- Discovery metadata, resource binding (RFC 8707), the SQLite store and the special-use address guard.

Claude only uses CIMD when the metadata has `client_id_metadata_document_supported: true` and lists `none` in `token_endpoint_auth_methods_supported` ([connector authentication](https://claude.com/docs/connectors/building/authentication)).
