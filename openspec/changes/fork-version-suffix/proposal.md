# Proposal

## Why

The fork currently picks the next plain semver number after its own latest release, which collides with upstream: when upstream releases `1.28.3` and the fork also wants a `1.28.3`, the two projects fight over the same version and fork releases look "ahead" of the upstream code they actually contain. Versioning fork releases as a suffix on the upstream base (`1.28.2-fork.1`) makes the relationship explicit, collision-free, and honest about ordering.

## What Changes

- Fork release versions become `<upstream-base>` when the release carries no fork changes beyond the tracked upstream base, and `<upstream-base>-fork.N` (N starting at 1, incrementing per fork release on the same base) when it does. The suffix is a semver prerelease, so it sorts below the upstream release of the same base and is a valid Docker tag.
- `FORK.md` gains a tracked "Upstream base" line (version + commit) that `scripts/sync-upstream.sh` updates after each confirmed successful rebase; `make release-prepare` validates the target version's base against it (`release-check` deliberately does not, so `main` stays green between sync and release).
- `scripts/release` accepts `X.Y.Z`, `X.Y.Z-fork.N`, `X.Y.Z-rc.N`, and `X.Y.Z-fork.N-rc.M`. Its ordering compares the base numerically; on equal base a `-fork.N` suffix ranks above the plain base and above lower N (the opposite of SemVer precedence, which still governs Docker tags); `-rc.M` ranks below the final of its line. `release-prepare` requires the target base to equal the tracked upstream base and the target to be greater than the latest CHANGELOG entry under that ordering, and writes the full suffixed version into `CHANGELOG.md`, `web/package.json`, `web/package-lock.json`, and the bug-report template placeholder.
- The update checker normalizes a running `-fork.N` version to its base before comparing and persisting, so `1.28.2-fork.1` is treated as `1.28.2` and fork users are not told to "update" to the upstream release of the same base.
- Fork-suffixed releases follow the existing prerelease downstream rules: no Docker `latest` tag, no HA-app dispatch, git tag `v<full version>`.

## Capabilities

### New Capabilities

- `fork-versioning`: the fork's release version scheme — tracked upstream base, `-fork.N` suffix on divergence, release-tooling acceptance and validation, and downstream prerelease semantics of suffixed releases.

### Modified Capabilities

- `update-checks`: the stable SemVer comparison requirement changes to strip the `-fork.N` suffix from the running version before comparison and persistence.
- `fork-upstream-sync`: the sync workflow gains the requirement to maintain the tracked upstream base in `FORK.md` after a confirmed rebase.

## Impact

- `scripts/release/main.go` (+ `main_test.go`): version grammar, comparison, CHANGELOG parsing, and base validation.
- `scripts/sync-upstream.sh`: updates the `FORK.md` upstream-base line post-rebase.
- `FORK.md`: new "Upstream base" line.
- `internal/updates/semver.go` / `checker.go` (+ tests): fork-suffix normalization.
- No changes needed for version fan-out (`web/embed.go`, `make docs-build` help bundle) or Docker tagging (existing semver/prerelease rules already cover `-fork.N`).
