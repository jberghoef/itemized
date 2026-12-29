# Proposal

## Why

The last upstream merge silently dropped fork behavior from `server.go`, and `main` no longer passes CI. The fork's edits are spread through upstream files and a long history, which makes each sync risky and leaves nothing that can be offered upstream as a reviewable pull request.

## What Changes

- Restore the behavior lost in merge `3084451`: OAuth consent and client routes, MCP in-process invocation, SSO account linking, `OIDC_RECOVERY`, verified-email handling at sign-in, the `mcp_oauth_enabled` status field, and anything else the audit finds.
- Move the fork's additions out of upstream files into feature-named files, leaving short hooks behind.
- Rewrite fork `main` as current upstream plus two commits:
  1. **Product commit**: MCP, OAuth, SSO linking and item fixes with their tests, docs and `openspec/specs` updates. This is the whole upstream pull request.
  2. **Fork commit**: `AGENTS.md`, `FORK.md`, `graphify-out/`, `openspec/changes/`, fork CI, packaging and release history.
- Create a PR branch that points at the product commit.
- Release the repaired code as `1.27.1`.
- **BREAKING** (repository only): `main` is force-pushed. Existing clones and branches must be reset or rebased.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This restores behavior already covered by `mcp-server`, `mcp-oauth` and `user-auth`, so specs are skipped.

## Impact

`internal/api` (mainly `server.go`, `items.go`, `ratelimit.go`), `app/app.go`, `cmd/itemized/main.go`, docs, `FORK.md`, and the history of `origin/main`. No new dependencies, API changes or database migrations.
