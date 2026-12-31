# Spec Delta

## Purpose

Defines how this fork versions its releases relative to upstream: a tracked upstream base in FORK.md, a `-fork.N` prerelease suffix on diverging releases, and the release-tooling and downstream semantics that keep those versions valid, ordered, and collision-free.

## ADDED Requirements

### Requirement: Tracked upstream base in FORK.md
`FORK.md` SHALL contain an "Upstream base" line recording the upstream version (e.g. `v1.28.2`) and commit that fork `main` is synced to. `make release-prepare` SHALL fail when the target version's base (major.minor.patch) differs from the tracked upstream base. `make release-check` SHALL NOT compare versions against `FORK.md`; it validates internal consistency only (CHANGELOG.md compare link, `web/package.json` and both `web/package-lock.json` version fields agree).

#### Scenario: Preparing on the tracked base succeeds
- **WHEN** `FORK.md` records `Upstream base: v1.28.2` and a maintainer runs `make release-prepare VERSION=1.28.2-fork.1`
- **THEN** the base check passes

#### Scenario: Preparing on a stale base is rejected
- **WHEN** `FORK.md` records `Upstream base: v1.28.2` and a maintainer runs `make release-prepare VERSION=1.28.1-fork.4`
- **THEN** the command fails with an error naming both the target base `1.28.1` and the tracked base `1.28.2`

#### Scenario: release-check stays green between sync and release
- **WHEN** a sync bumps `FORK.md` to `Upstream base: v1.29.0` while `web/package.json` still has `1.28.2-fork.1` (no release yet)
- **THEN** `make release-check` still passes, because it does not compare against `FORK.md`

### Requirement: Fork suffix version format
A fork release that carries changes beyond the tracked upstream base SHALL be versioned `<base>-fork.N`, where `<base>` is the tracked upstream version without the `v` prefix and `N` starts at 1 and increments by 1 for each subsequent fork release on the same base. A release with no fork changes beyond the tracked base SHALL use the plain `<base>` version. All version strings SHALL remain valid SemVer and valid Docker tags.

#### Scenario: First diverging release on a base gets -fork.1
- **WHEN** the tracked upstream base is `1.28.2` and the fork prepares its first release containing fork-only changes on that base
- **THEN** the release version is `1.28.2-fork.1` and the git tag is `v1.28.2-fork.1`

#### Scenario: Second diverging release on the same base increments N
- **WHEN** `1.28.2-fork.1` is already released and the fork prepares another fork-only release on base `1.28.2`
- **THEN** the release version is `1.28.2-fork.2`

#### Scenario: Release without fork changes uses the plain base
- **WHEN** the fork re-releases the tracked upstream base with no fork changes beyond it
- **THEN** the release version is the plain base (e.g. `1.29.0`) with no suffix

#### Scenario: SemVer and Docker order a suffixed version below the same-base plain release
- **WHEN** versions `1.28.2-fork.1` and `1.28.2` are compared by SemVer precedence or Docker tag sorting
- **THEN** `1.28.2-fork.1` is ordered before `1.28.2`, and `1.28.2-fork.2` is ordered after `1.28.2-fork.1`
- **NOTE** this is the SemVer/Docker view only; the release tool uses the opposite same-base ordering (Requirement 3)

### Requirement: Release tooling accepts the fork-suffixed version grammar
`scripts/release` SHALL accept `X.Y.Z`, `X.Y.Z-fork.N`, `X.Y.Z-rc.N`, and `X.Y.Z-fork.N-rc.M` in the version parser, the CHANGELOG heading/link regexes, and the bug-report template regex. `make release-prepare VERSION=<v>` SHALL write the full version including suffix into the `CHANGELOG.md` heading, `web/package.json`, both `web/package-lock.json` version fields, and the bug-report template placeholder.

#### Scenario: Preparing a suffixed release writes the full version everywhere
- **WHEN** a maintainer runs `make release-prepare VERSION=1.28.2-fork.1` on tracked base `1.28.2`
- **THEN** `CHANGELOG.md` gains a `## [1.28.2-fork.1]` section and all version fields carry `1.28.2-fork.1`

### Requirement: Release ordering is fork-aware, not SemVer precedence
The release tool's own ordering SHALL compare the base numerically; on equal base, the plain version ranks lowest, then `-fork.1` < `-fork.2` < ...; a `-rc.M` suffix ranks below the final of its own line.

#### Scenario: Suffixed version ranks above a plain same-base release
- **WHEN** the release tool compares `1.28.2-fork.1` against `1.28.2`
- **THEN** `1.28.2-fork.1` ranks greater under the fork-aware ordering (while SemVer/Docker rank it lower, per the format requirement)

#### Scenario: RC of a suffixed line ranks below its final
- **WHEN** the release tool compares `1.28.2-fork.1-rc.1` against `1.28.2-fork.1`
- **THEN** the RC ranks lower

### Requirement: release-prepare validates base and monotonicity
`make release-prepare` SHALL require the target's base to equal the tracked upstream base in `FORK.md` and the target to be greater than the latest release in `CHANGELOG.md` under the fork-aware ordering. The changelog parser SHALL treat the newest heading (suffixed or not) as the latest release for the monotonicity check and the `[Unreleased]` compare-link check.

#### Scenario: Suffixed target is accepted above a plain same-base release
- **WHEN** `FORK.md` records `Upstream base: v1.28.2`, the latest CHANGELOG release is `1.28.2`, and a maintainer runs `make release-prepare VERSION=1.28.2-fork.1`
- **THEN** the command succeeds, because under the fork ordering `1.28.2-fork.1` ranks above the plain `1.28.2`

#### Scenario: Non-increasing target is rejected
- **WHEN** the latest CHANGELOG release is `1.28.2-fork.2` and a maintainer runs `make release-prepare VERSION=1.28.2-fork.1`
- **THEN** the command fails, stating the target must be greater than the latest release

#### Scenario: Plain target is rejected after a suffixed same-base release
- **WHEN** the latest CHANGELOG release is `1.28.2-fork.1` and a maintainer runs `make release-prepare VERSION=1.28.2`
- **THEN** the command fails, because under the fork ordering the plain `1.28.2` ranks below `1.28.2-fork.1`

#### Scenario: release-check passes after a suffixed release
- **WHEN** the latest CHANGELOG heading is `## [1.28.2-fork.1]`, `web/package.json` is `1.28.2-fork.1`, and the lockfile agrees
- **THEN** `make release-check` passes and its compare-link check uses `1.28.2-fork.1` as the latest release

### Requirement: Suffixed releases are prereleases downstream
A fork release with a `-fork.N` suffix SHALL NOT receive the Docker `latest` tag, SHALL NOT trigger the Home Assistant App dispatch, SHALL NOT be published to the update worker (so `latest.json` keeps carrying upstream stable releases only), and SHALL be published under the git tag `v<full version>`.

#### Scenario: Docker publish of a suffixed tag skips latest
- **WHEN** the `docker-publish` workflow runs for tag `v1.28.2-fork.1`
- **THEN** the image is tagged `1.28.2-fork.1` but not `latest`

### Requirement: Suffixed releases claim major.minor and surface the full version in-app
A suffixed tag SHALL still claim the `{{major}}.{{minor}}` Docker tag (e.g. `1.28`), intentionally re-pointing it from the upstream image to the fork image. The in-app help version and the `app_version` API field SHALL carry the full suffixed version.

#### Scenario: Docker publish of a suffixed tag claims major.minor
- **WHEN** the `docker-publish` workflow runs for tag `v1.28.2-fork.1`
- **THEN** the image is also tagged `1.28`

#### Scenario: App surfaces the full suffixed version
- **WHEN** the binary is built from a tree whose `web/package.json` version is `1.28.2-fork.1`
- **THEN** `GET /api/integrations` returns `app_version: "1.28.2-fork.1"` and the in-app help bundle shows `v1.28.2-fork.1`
