# Proposal: OAuth for the MCP Server

## Why

MCP clients can only reach `/mcp` with a Personal API Token pasted into a config file. Clients such as claude.ai connectors expect the MCP authorization flow: add a URL, sign in, approve. Delegating this to the household's identity provider would depend on features that differ per provider (token format, issuer, audience, client registration). authentik, for one, cannot register MCP clients anonymously.

## What Changes

- itemized SHALL act as an OAuth 2.1 authorization server for its own `/mcp` endpoint
- Sign-in SHALL reuse the existing web login (local password or OIDC), followed by a consent screen
- Clients SHALL register through Client ID Metadata Documents, or Dynamic Client Registration for older clients
- Protocol handling SHALL use `authelia.com/provider/oauth2`, pinned to an exact version
- Users SHALL be able to list and revoke their connected clients in Settings, and admins anyone's
- Password changes and resets SHALL revoke a user's grants
- OIDC sign-in SHALL link accounts by email only when the email is verified (already implemented, task 0.1)
- The feature is off by default (`MCP_OAUTH_ENABLED`) and requires a configured `https` Base URL
- Personal API Tokens and session cookies keep working

## Capabilities

### New Capabilities

- `mcp-oauth`: discovery, client registration, authorization, consent, token issuance and revocation for MCP clients

### Modified Capabilities

- `user-auth`: email linking requires `email_verified`; password changes revoke OAuth grants
- `mcp-server`: `/mcp` also accepts OAuth access tokens and advertises where to get one. The rule that no new token types or auth paths are introduced is replaced.

## Impact

- **Code added:** fork-owned `internal/oauth/` (provider setup and SQLite storage), `internal/api/mcp_oauth.go`, a consent page and a Settings card
- **Upstream-owned files**, each to be listed in `FORK.md`:
  - `internal/api/server.go` (routes, middleware), `internal/auth/auth.go` (revocation, email linking), `internal/auth/oidc.go`
  - `app/app.go`, `cmd/itemized/main.go` (configuration), `internal/basepath/basepath.go` if the root well-known forms need it
  - `go.mod`, `go.sum`, `Dockerfile` (Go 1.27)
  - `web/src/App.tsx`, `web/src/screens.ts`, `web/src/components/settings/UsersSsoPanel.tsx`, `SettingsPage.tsx`, locales
  - `docs/self-hosting/configuration.md`, `docs/configure/accounts-and-sso.md`
- **Database:** one migration with new tables
- **Dependencies:** `authelia.com/provider/oauth2`, which requires Go 1.27 (`go.mod` and `Dockerfile`)
- **Breaking:** an unlinked account no longer links by email without `email_verified` (authentik sends `false` by default). Building from source needs Go 1.27.
