# Design

## Context

- Merge `3084451` has parents `^1` (fork) and `^2` (upstream). Their merge base is `59c4590`. Upstream split `server.go` and `catalog.go` into several files, and fork hunks were lost in the process.
- `authedRoutes()` moved upstream's whole route table into a new method, so upstream route edits conflict with it.
- CI (`docker-publish.yml`) runs on pull requests to `main` and on pushes to `main`; a push publishes the `latest` image.

## Goals / Non-Goals

**Goals:** green CI; a product commit that builds and tests on its own on top of upstream; the smallest footprint in upstream files.

**Non-Goals:** opening the upstream pull request (needs separate consent); translating placeholder locale strings; renumbering migrations; new features.

## Decisions

1. **Repair first, then isolate, then rewrite history.** A green tree before the rewrite gives a reference to compare against. Squashing the broken tree and fixing afterwards would have no such check.
2. **Audit by the fork's own diff.** For every file changed on both sides, check each hunk of `59c4590..3084451^1` against `HEAD`. Failing tests alone do not show everything that was lost. Restoring the old `server.go` was rejected: it would undo upstream work.
3. **Hooks, not extraction.** A `registerMCPRoutes(public, authed)` style function adds the routes; upstream's route table stays inline in `Handler()`, and `authedRoutes()` goes. `ServeAuthed` stays as it is: the app always calls `Handler()` first, so only the MCP test setup needs to call it too.
4. **Name files by feature** (`mcp_routes.go`, `oidc_link.go`), not `fork_*`, because they go upstream. Rename the `fork_*_test.go` files and drop "Fork fix (design decision 4)" comments from the product commit for the same reason.
5. **Two commits, not one.** The request was for a single commit, and the pull request is one commit. Fork-only files cannot be in it, so they need a second commit on `main`.
6. **Build the commits from the final tree**, not by interactive rebase: branch from upstream, check out the hand-written product paths, rebuild generated files (`README.md`, in-app help) with `make docs-build` and commit; then check out the rest and commit. `graphify update` is not run for the product commit. The end tree must be identical to the repaired tree apart from intended upstream updates.
7. **Keep migration filenames.** Migrations are tracked by filename, so renaming released ones would run them again on existing installs.

8. **Changelog fragments travel with the pull request.** Fragments for MCP, OAuth and SSO linking, with their upgrade notes, go in the product commit. The merge-repair note concerns only the fork and goes in the fork commit.
9. **CI passes before `main` moves.** A pull request inside the fork (`jberghoef/itemized`) runs CI without publishing an image. The new `main` has the same tree as that branch.
10. **Release the repair as `1.27.1`.** The `v1.27.0` build failed, and the rewrite does not move that tag; it stays as it is. The release adds its own commit on top of `main`; the PR branch is unaffected.

## Risks / Trade-offs

- [Force-push loses history] → push a backup branch first; release tags also keep old commits; use `--force-with-lease`; confirm with the user right before pushing.
- [Upstream moved since the last merge] → fetching upstream needs the user's consent; ask before fetching. Without it, base on `3084451^2` and say the PR may be stale.
- [A lost hunk with no test goes unnoticed] → the hunk-by-hunk audit, plus a test for each restored behavior that lacks one.
- [One large PR is hard to review upstream] → accepted; the user chose all product changes.
- [Later syncs] → `main` is updated by rebasing the two commits onto upstream on a branch, with CI passing before `main` moves. Record this in `FORK.md`.
