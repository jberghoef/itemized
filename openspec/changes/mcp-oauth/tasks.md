# Tasks: OAuth for the MCP Server

## 0. Prerequisite

- [x] 0.1 Require `email_verified` before linking an OIDC identity to an account by email, with tests, docs, `FORK.md` and `changelog.d/Security/oidc-verified-email.md`.

## 1. Prove the Approach

- [ ] 1.1 Bump Go to 1.27 (`go.mod`, `Dockerfile`) and add `authelia.com/provider/oauth2` v0.4.8. Check CI passes.
- [x] 1.2a In-memory spike of the library with loopback redirects, registration, code, refresh and reuse (design decision 8, `spike/`).
- [ ] 1.2 Throwaway server with in-memory storage and the spike's extensions: connect claude.ai and Claude Code through CIMD and through DCR. Record which registration path each uses and whether either refreshes concurrently. Stop and revisit design decision 2 if this fails.
- [ ] 1.3 Re-check the module's security advisories and release notes before pinning.

## 2. Storage and Provider

- [ ] 2.1 Add the migration and `internal/oauth/` SQLite storage, including transactions on the single connection. Test code replay, refresh reuse, issuer mismatch and cascade on user delete.
- [ ] 2.2 Configure the provider (OAuth 2.1 profile, lifetimes, `ito_` token prefix, resource binding, guarded CIMD client, the extensions in design decision 8, including `sector_identifier_uri` rejection). Test `ValidateOAuth21Profile`.

## 3. Endpoints

- [ ] 3.1 Add the opt-in check, metadata documents (root and subpath forms through the base path middleware) and the `/oauth/*` routes. Test saving and changing the Base URL at runtime.
- [ ] 3.2 Add registration rate limiting and cleanup of unused clients.
- [ ] 3.3 Accept OAuth tokens on `/mcp` only, with `WithAPITokenAuth(true)` and the discovery challenge. Test that bearer session tokens still work, sensitive fields, `/api/` rejection, expiry and audience.

## 4. Consent and Management

- [ ] 4.1 Add pending authorizations, the approve and deny routes and the consent page. Test login round trip (local and OIDC), origin and token rejection, and the pending limits.
- [ ] 4.2 Add the connected clients card in Settings with revoke. Add translations for all locales and the screen IDs in `screens.ts`.
- [ ] 4.3 Add admin list and revoke under Users & SSO. Test that members are refused.
- [ ] 4.4 Revoke grants in `Service.UpdateAccount` (new password) and `Service.ResetPassword`, inside their transactions. Test both, and that logout revokes nothing.

## 5. Docs and Verification

- [ ] 5.1 Document setup in `docs/configure/mcp-server.md` (or a focused guide if it passes 800 words), add `MCP_OAUTH_ENABLED` to the configuration reference, including reverse proxy forwarding for subpaths. Update `FORK.md` with every upstream-owned file in the proposal's Impact list.
- [ ] 5.2 Run `go test ./...`, `go vet ./...`, `gopls check` on Go files, `cd web && npm test`, `make docs-build`, `make docs-check` and `make build`.
- [ ] 5.3 Run `/security-review` on the branch and fix its findings.
- [ ] 5.4 Add `changelog.d/Added/mcp-oauth.md` with an `Upgrade note:` covering the migration, `MCP_OAUTH_ENABLED` and Go 1.27.
