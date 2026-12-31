# Tasks

## 1. Track the upstream base

- [x] 1.1 Add an `Upstream base: vX.Y.Z (<commit>)` line to FORK.md (last-known base; corrected by the first confirmed sync), and document the line in the "Syncing with upstream" section. Verify: `grep -n "Upstream base" FORK.md` shows the line and `make docs-check` passes if FORK.md is covered by docs validation.
- [x] 1.2 Extend `scripts/sync-upstream.sh` to update the `Upstream base` line from `upstream/main`'s `web/package.json` version and commit after a confirmed, successfully completed rebase, leaving it untouched on abort. Verify: `scripts/sync-upstream.sh --self-test` passes and a dry run without confirmation shows FORK.md unchanged.

## 2. Release tooling

- [x] 2.1 Extend `scripts/release/main.go` version grammar to accept `X.Y.Z`, `X.Y.Z-fork.N`, `X.Y.Z-rc.N`, `X.Y.Z-fork.N-rc.M` (parser, CHANGELOG heading/link regexes, bug-template regex) and implement the fork-aware `Compare` ordering: base numerically, then plain < `-fork.N` (numeric) on equal base, `-rc.M` below its line's final — NOT semver precedence. The changelog parser's "latest release" (monotonicity check and `[Unreleased]` compare link in `runCheck`) must be the newest heading, suffixed or not. Verify: `go test ./scripts/release/` passes with new cases: `1.28.2-fork.1` accepted over latest `1.28.2`; `1.28.2` rejected after latest `1.28.2-fork.1`; `1.28.2-fork.1` rejected after `1.28.2-fork.2`; `1.28.2-fork.1-rc.1` rejected after `1.28.2-fork.1`; `make release-check` passes on the current tree.
- [x] 2.2 Add prepare-only base validation to `scripts/release`: `release-prepare` fails when the target base differs from the `Upstream base` in FORK.md, and `--check` does NOT compare against FORK.md (so `main` stays green between sync and release). Verify: `go test ./scripts/release/` covers base-match, base-mismatch, and check-passes-with-stale-FORK.md-base cases; `make release-check` passes on the current tree.

## 3. Update checker

- [x] 3.1 Strip a trailing `-fork.N` / `-fork.N-rc.M` in `internal/updates` version normalization (`normalizeVersion`, used for cache equality and `update_checked_version`) AND at the `IsNewerStable(c.AppVersion, cached.LatestVersion)` call site in `internal/updates/checker.go:149`, so the update-available decision uses the base; `X-Itemized-Version` and `app_version` keep the full suffixed version. Verify: `go test ./internal/updates/` passes with new cases `1.18.0-fork.2` vs latest `1.18.0` (no update surfaced) and vs `1.19.0` (update surfaced).

## 4. Changelog and verification

- [x] 4.1 Add changelog fragment `changelog.d/Changed/fork-version-suffix.md` describing the suffixed fork versioning. Verify: `make release-check` validates the fragment.
- [x] 4.2 Run full verification: `go test ./...`, `go vet ./...`, `gopls check` on Go files, `make docs-build`, `make docs-check`, and `make build`. Verify: all commands exit 0 and `web/src/generated/help/index.ts` reflects the current package version.
