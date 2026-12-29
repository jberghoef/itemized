# FORK.md — intentional differences from upstream

This fork tracks `upstream/main` (github.com/itemizedapp/itemized). This file
lists the intentional differences so upstream syncs can be reviewed quickly.
Compare with:

    git diff --name-only upstream/main

## Upstream-owned files with intentional modifications

| File | Modification | Reason |
|---|---|---|
| `app/app.go`, `cmd/itemized/main.go` | Wire `srv.MCPHandler = mcp.NewHandler(srv)` | MCP server endpoint (fork feature) |
| `app/app.go`, `cmd/itemized/main.go`, `internal/api/server.go`, `internal/auth/auth.go`, `go.mod`, `go.sum`, `Dockerfile`, `web/src/App.tsx`, `web/src/api.ts`, `web/src/screens.ts`, `web/src/pages/SettingsPage.tsx`, `web/src/components/settings/UsersSsoPanel.tsx`, `web/src/locales/*.json`, and related web tests | Add opt-in `MCP_OAUTH_ENABLED` wiring, OAuth routes and MCP authentication, password-grant revocation, Go 1.27, OAuth client Settings/admin UI, consent route, translations, and screen registrations | OAuth 2.1 for MCP clients (fork feature); the OIDC-specific `internal/auth/oidc.go`, `docs/configure/accounts-and-sso.md`, and `docs/self-hosting/configuration.md` exceptions are listed separately below |
| `Dockerfile`, `docs/self-hosting/binary.md`, `docs/contributing/first-contribution.md`, `docs/contributing/packages.md`, `docs/architecture.md` | Require Go 1.27 and document the OAuth package, configuration, and architecture | OAuth provider dependency and contributor documentation |
| `internal/api/server.go` | `MCPHandler`, `authedAPI` and OAuth fields; one `registerMCPRoutes` call in `Handler()`; `requireLocalAuth`, `oidcForceActive`, the link branch and `EmailVerified` in the OIDC callback, `mcp_oauth_enabled`, consent CSP | Hooks into the fork-only files below |
| `internal/api/variants.go` | Creating a barcode for an unknown variant answers 404, not the foreign-key error | Fix; offer upstream |
| `internal/api/items.go` | Open/transfer of a consumed item refused with 409; item create/update and bulk actions check variant ownership and date fields; `PATCH` drops a client-sent `id`. Tests: `item_guards_test.go`, `handler_coverage_test.go` | Fixes; offer upstream |
| `internal/auth/auth.go`, `internal/auth/oidc.go`, `internal/api/server.go` and their tests; `web/src/pages/SettingsPage.tsx`, locales, `docs/configure/accounts-and-sso.md`, `docs/self-hosting/configuration.md` | OIDC email linking needs `email_verified`, an unlinked account and an address a member did not set; signed-in users can link by hand (`POST /api/auth/oidc/link`); `OIDC_RECOVERY` turns off forced OIDC. The same files also document and expose `MCP_OAUTH_ENABLED` and OAuth account revocation | Security fix and optional MCP OAuth; offer upstream |
| `web/src/components/ScannerDrawer.tsx`, `web/src/components/Scanner.test.tsx` | Report the server's real transfer count instead of the requested count | Pre-existing fork fix, not MCP-related; offer upstream |

Drop each exception once upstream has it.

## Fork-only files (new; no upstream counterpart, so no merge conflicts)

- `internal/mcp/` — the MCP server, tool handlers, in-process invocation
  (`invoke.go`) and tests
- `internal/oauth/` — OAuth 2.1 provider setup, manual clients, SQLite grant
  storage, introspection, revocation, and tests
- `internal/api/mcp_routes.go` — every MCP, OAuth and SSO-linking route
- `internal/api/oidc_link.go` — SSO account linking and `OIDC_RECOVERY`
- `internal/api/mcp_oauth.go`, `internal/api/mcp_oauth_clients.go`, and their
  `mcp_oauth*_test.go` tests — OAuth discovery, authorization, consent, token,
  MCP authentication, and client-management HTTP handlers
- `internal/auth/oauth_revocation_test.go` — password change/reset revocation
  and logout-preservation tests
- `internal/db/migrations/027_mcp_oauth.sql` — OAuth clients, codes, PKCE,
  tokens, assertions, and provider-secret tables
- `web/src/pages/OAuthConsentPage.tsx`,
  `web/src/components/settings/OAuthClientsPanel.tsx`, and their tests — the
  consent screen and reusable user/admin OAuth client cards
- `docs/configure/mcp-oauth.md` — client setup, subpath discovery, and
  revocation documentation
- `internal/api/mcp_bridge.go` — serves the authed route table in-process and
  holds what REST cannot do (GetVariant, full-projection ListItems, no-print
  OpenItem/TransferItem) plus the MCP-facing input/result types
- `internal/api/fork_exceptions_test.go`, `internal/api/fork_handlers_test.go`
  — tests for the exceptions above and handler coverage moved from the
  removed shared layer
- `docs/configure/mcp-server.md`, `docs/mcp-tools.md` — MCP documentation
- `openspec/` — change specs and specs
- `internal/db/migrations/026_email_self_set.sql`,
  `internal/db/migrations/028_legacy_email_self_set.sql`,
  `web/src/components/settings/SsoLinkCard.tsx`,
  `docs/configure/sso-account-linking.md` — OIDC account linking and the legacy provenance backfill
- `changelog.d/` — changelog fragments
- `AGENTS.md` — agent instructions for this fork

## Syncing with upstream

`main` is upstream plus a product commit (the upstream pull request) and a
fork-only commit, followed by any release commits.

1. Ask before fetching `upstream`.
2. Rebase onto `upstream/main` on a branch. Never resolve a conflict by taking
   one side of a whole file.
3. Open a pull request against this fork's `main` and wait for CI.
4. Move `main` with `git push --force-with-lease`.

## Sync notes (2026-12-28, upstream 1.25.0)

- Migration numbers overlap upstream's (`026`–`028`). Migrations are tracked by
  filename, so **never rename a released one**: it would run again and stop the
  server from starting. The chains touch different tables, so order between them
  does not matter.
- `web/scripts/docs/screenshots.ts` — pins `locale: "en-US"` on the
  Playwright contexts. Upstream 1.23.0 added browser-locale UI language
  auto-detection, so on non-English machines the docs screenshots rendered in
  the machine's language and the script's English locators failed. Offer
  upstream.
- The 13 locales upstream added in 1.23.0 (`it`, `pt-BR`, `pl`, `sv`, `nb`,
  `da`, `fi`, `cs`, `ja`, `zh-CN`, `zh-TW`, `ko`, `tr`) carry the fork's OAuth
  and SSO-linking keys with **English placeholder values**.
  shortcut: untranslated strings in those locales, replace with real
  translations when a translator is available. `make i18n-check` only verifies
  key presence and placeholder parity, not translation quality.

## Other intentional diffs vs upstream

- `go.mod` / `go.sum` — add `github.com/modelcontextprotocol/go-sdk` (MCP server) and `authelia.com/provider/oauth2` (OAuth 2.1), and require Go 1.27
- `web/src/generated/help/index.ts` — generated by the docs build; includes the
  MCP docs pages. Regenerate with `make docs-build`, never edit by hand.
- `README.md`, `docs/api.md`, `docs/architecture.md`,
  `.github/workflows/docker-publish.yml`, `.gitignore`, `web/package.json`,
  `web/package-lock.json` — small pre-existing fork additions (MCP docs links,
  packaging), unrelated to the handler architecture.
- `graphify-out/` — local knowledge-graph tooling output.
