# Proposal: OAuth for the MCP Server

## Why

MCP clients can only reach `/mcp` with a Personal API Token pasted into a config file. Clients such as claude.ai connectors expect the MCP authorization flow: add a URL, sign in, approve. Delegating this to the household's identity provider would depend on features that differ per provider (token format, issuer, audience, client registration). authentik, for one, cannot register MCP clients anonymously.

## What Changes

- itemized SHALL act as an OAuth 2.1 authorization server for its own `/mcp` endpoint
- Sign-in SHALL reuse the existing web login (local password or OIDC), followed by a consent screen
- Clients SHALL register through Client ID Metadata Documents, or Dynamic Client Registration for older clients
- Protocol handling SHALL use `authelia.com/provider/oauth2`, pinned to an exact version
- Users SHALL be able to list and revoke connected clients in Settings
- The feature is off by default (`MCP_OAUTH_ENABLED`) and requires a configured `https` Base URL
- Personal API Tokens and session cookies keep working

## Capabilities

### New Capabilities

- `mcp-oauth`: discovery, client registration, authorization, consent, token issuance and revocation for MCP clients

### Modified Capabilities

- `mcp-server`: `/mcp` also accepts OAuth access tokens and advertises where to get one. The rule that no new token types or auth paths are introduced is replaced.

## Impact

- **Code added:** fork-owned `internal/oauth/` (provider setup and SQLite storage), `internal/api/mcp_oauth.go`, a consent page and a Settings card
- **Upstream-owned files:** route and middleware hooks in `server.go`, frontend routes, locales; each listed in `FORK.md`
- **Database:** one migration with new tables
- **Dependencies:** `authelia.com/provider/oauth2`, which requires Go 1.27 (`go.mod` and `Dockerfile`)
- **Breaking:** none while the feature is off. Building from source needs Go 1.27.
