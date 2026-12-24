# Tasks: OAuth for the MCP Server

## 1. Prove the Approach

- [ ] 1.1 Bump Go to 1.27 (`go.mod`, `Dockerfile`) and add `authelia.com/provider/oauth2` v0.4.8. Check CI passes.
- [ ] 1.2 Throwaway spike with in-memory storage: connect claude.ai and Claude Code through CIMD and through DCR. Confirm that refresh tokens are issued without `offline_access`. Stop and revisit design decision 2 if this fails.
- [ ] 1.3 Re-check the module's security advisories and release notes before pinning.

## 2. Storage and Provider

- [ ] 2.1 Add the migration and `internal/oauth/` SQLite storage, including transactions on the single connection. Test code replay, refresh reuse and cascade on user delete.
- [ ] 2.2 Configure the provider (OAuth 2.1 profile, lifetimes, resource binding, guarded CIMD client). Test `ValidateOAuth21Profile`.

## 3. Endpoints

- [ ] 3.1 Add the opt-in check, metadata documents (root and subpath forms through the base path middleware) and the `/oauth/*` routes.
- [ ] 3.2 Add registration rate limiting and cleanup of unused clients.
- [ ] 3.3 Accept OAuth tokens on `/mcp` only, with `WithAPITokenAuth(true)` and the discovery challenge. Test sensitive fields, `/api/` rejection, expiry and audience.

## 4. Consent and Management

- [ ] 4.1 Add pending authorizations, the approve and deny routes and the consent page. Test login round trip (local and OIDC), origin and token rejection.
- [ ] 4.2 Add the connected clients card in Settings with revoke. Add translations for all locales and the screen IDs in `screens.ts`.
- [ ] 4.3 Revoke grants where sessions are invalidated.

## 5. Docs and Verification

- [ ] 5.1 Document setup in `docs/configure/mcp-server.md` (or a focused guide if it passes 800 words), add `MCP_OAUTH_ENABLED` to the configuration reference, including reverse proxy forwarding for subpaths. Update `FORK.md`.
- [ ] 5.2 Run `go test ./...`, `go vet ./...`, `gopls check` on Go files, `cd web && npm test`, `make docs-build`, `make docs-check` and `make build`.
- [ ] 5.3 Run `/security-review` on the branch and fix its findings.
- [ ] 5.4 Add `changelog.d/Added/mcp-oauth.md` with an `Upgrade note:` covering the migration, `MCP_OAUTH_ENABLED` and Go 1.27.
