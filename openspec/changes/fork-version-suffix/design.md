# Design

## Context

Today a single `X.Y.Z` string in `web/package.json` fans out to the Go binary (`web/embed.go` `AppVersion()`), the generated help bundle, `CHANGELOG.md`, git tags, and Docker tags. `scripts/release/main.go` accepts only `X.Y.Z` / `X.Y.Z-rc.N` and requires the target to be strictly greater than the latest CHANGELOG release — which is what makes fork and upstream versions collide. The update checker (`internal/updates/semver.go` `IsNewerStable`) treats any prerelease as older than its stable base, which would nag fork users. See proposal.md.

## Goals / Non-Goals

- Goals: collision-free fork versions that always express their upstream base; release tooling and update checks that understand the `-fork.N` suffix; base tracking maintained by the existing consent-gated sync script.
- Non-Goals: changing upstream (forbidden without consent), changing the Docker publish pipeline (existing semver/prerelease tag rules already handle `-fork.N`), changing the update worker (it already accepts prerelease check-in versions), build-metadata (`+fork.N`) versions — rejected because `+` is invalid in Docker tags and semver precedence would treat the fork release as equal to upstream.

## Decisions

1. **Prerelease suffix, not build metadata.** `<base>-fork.N` is a valid semver prerelease, a valid Docker tag, and sorts below the same-base upstream release — exactly the "we are on top of upstream X, with our own bits" semantics. `-fork.N` is treated as prerelease downstream (no `latest` tag, no HA-app dispatch); accepted by the user.
2. **Tracked base lives in FORK.md, not a fetched ref.** Fetching upstream is consent-gated, so the base is a line `Upstream base: vX.Y.Z (<commit>)` in FORK.md, updated by `scripts/sync-upstream.sh` only after a confirmed, completed rebase. Only `release-prepare` validates the target's base against it — `release-check` must not, or `main` goes red after every sync before the next release (`make check` includes `release-check`).
3. **Suffix only on divergence.** A release with no fork changes beyond the tracked base uses the plain base; the first diverging release gets `-fork.1`, then `-fork.2`, etc. Whether the release diverges is the maintainer's call, recorded by choosing a suffixed or plain version; the tool enforces base equality + monotonicity.
4. **Update checker strips the suffix at both use sites.** `normalizeVersion` in `internal/updates/checker.go` drops a trailing `-fork.N` (and `-fork.N-rc.M`) so the cache-equality check and `update_checked_version` persistence use the base — and `IsNewerStable(c.AppVersion, cached.LatestVersion)` at `internal/updates/checker.go:149` must be called with the stripped version too, because it is not routed through `normalizeVersion` and would otherwise treat `1.28.2-fork.1` as older than `1.28.2`. The full suffixed version is still sent in `X-Itemized-Version` and shown as `app_version`, so fork installs remain distinguishable in update-worker stats.
5. **Version grammar and ordering in the release tool.** Extend `parseSemver`, the CHANGELOG heading regexes, and the bug-template regex to accept prerelease segments `fork.N`, `rc.N`, and `fork.N-rc.M`. The tool's `Compare` gets a fork-aware ordering, NOT semver precedence: base numerically; on equal base, plain < `-fork.1` < `-fork.2`; `-rc.M` below the final of its own line. (SemVer/Docker still sort `-fork.N` below the plain base — two orderings coexist by design: the release tool tracks "fork releases on top of a base", Docker treats the suffix as a prerelease.) The changelog parser's "latest release" (for the monotonicity check and the `[Unreleased]` compare link in `runCheck`) SHALL be the newest heading, suffixed or not — `latestFinal` alone stays at the last plain stable and would break `make check` after the first suffixed release.

## Risks / Trade-offs

- [Fork releases lose Docker `latest` and HA-app dispatch] → accepted consequence of choosing a prerelease suffix; the fork's `main`-branch images still carry `latest`.
- [Initial FORK.md base value is only known at the next consent-gated upstream fetch] → record the last-known base at implementation time and have the first confirmed sync correct it; a stale base is caught loudly by `release-prepare`'s base check, never silently.
- [Fork-suffixed tags re-point Docker `{{major}}.{{minor}}` (e.g. `1.28`) from the upstream image to the fork image] → accepted deliberately: the fork is the maintained line; the spec states it so it is a decision, not a surprise.
- [Existing `1.28.x` releases predate the scheme] → no migration needed; the scheme applies to the next release, whose base must match the tracked upstream base.

## Migration Plan

No data migration. Steps: add the `Upstream base` line to FORK.md, extend the release tool and update checker, run their tests plus `make release-check`, and cut the next release under the new scheme (plain base if no divergence, `-fork.N` otherwise). Rollback is trivial: the scheme only changes how version strings are chosen and validated.

## Open Questions

- The exact upstream base at implementation time — resolved at the first consent-gated `scripts/sync-upstream.sh` run; the tooling treats a mismatch as an error, never silently.
