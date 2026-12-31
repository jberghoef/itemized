# Spec Delta

## MODIFIED Requirements

### Requirement: Stable-only SemVer comparison and cached update status
The client SHALL parse stable `major.minor.patch` SemVer values, ignore prerelease payloads containing `-`, and treat `1.18.0-rc.1` as older than `1.18.0`. A running version carrying a fork suffix (e.g. `1.18.0-fork.2`) SHALL be normalized to its base (`1.18.0`) before comparison and before persisting `update_checked_version`, so a fork-suffixed release is never surfaced as older than the upstream stable release of the same base. The client SHALL persist `update_latest_version`, `update_release_url`, `update_checked_at`, and `update_checked_version` in `settings` (no migration), clearing update availability immediately when the running version catches up. Startup SHALL skip checking only when the cache is valid, `< 24h` old, and matches the normalized running version; failed checks leave `update_checked_version` unchanged.

#### Scenario: Upgrading clears cached update indicator immediately
- **WHEN** `settings.update_latest_version` is `"1.18.0"` and the container restarts running `"1.18.0"`
- **THEN** `update_available` is omitted immediately even before the next check runs

#### Scenario: Prerelease latest payload is ignored
- **WHEN** the update endpoint returns `{"version": "1.19.0-rc.1", ...}`
- **THEN** the client does not surface it as an available stable update

#### Scenario: Fork-suffixed version is not older than the same-base stable release
- **WHEN** the instance runs `"1.18.0-fork.2"` and the update endpoint returns `{"version": "1.18.0", ...}`
- **THEN** `update_available` is not surfaced and `update_checked_version` is persisted as `"1.18.0"`

#### Scenario: Fork-suffixed version still sees newer upstream bases
- **WHEN** the instance runs `"1.18.0-fork.2"` and the update endpoint returns `{"version": "1.19.0", ...}`
- **THEN** `update_available` surfaces `1.19.0` for authenticated administrators

#### Scenario: Upgrade checks in after initial delay despite recent previous check
- **WHEN** `settings.update_checked_version` is `"1.17.0"`, `settings.update_checked_at` is 1 hour ago, and the instance restarts running `"1.18.0"`
- **THEN** the client performs an update check after the initial delay and persists `update_checked_version` as `"1.18.0"` on success

#### Scenario: First upgrade from legacy cache without update_checked_version checks in
- **WHEN** `settings.update_checked_version` is absent or empty, `settings.update_checked_at` is 1 hour ago, and the instance starts running `"1.18.0"`
- **THEN** the client performs an update check after the initial delay and persists `update_checked_version` as `"1.18.0"` on success

#### Scenario: Rollback checks in after initial delay despite recent check
- **WHEN** `settings.update_checked_version` is `"1.18.0"`, `settings.update_checked_at` is 1 hour ago, and the instance restarts running `"1.17.0"`
- **THEN** the client performs an update check after the initial delay and persists `update_checked_version` as `"1.17.0"` on success

#### Scenario: Same-version restart with fresh cache skips outbound check
- **WHEN** `settings.update_checked_version` is `"1.18.0"`, `settings.update_checked_at` is 1 hour ago, and the instance restarts running `"1.18.0"`
- **THEN** the client skips the startup outbound request

#### Scenario: Fork-suffixed restart with fresh base-matching cache skips outbound check
- **WHEN** `settings.update_checked_version` is `"1.18.0"`, `settings.update_checked_at` is 1 hour ago, and the instance restarts running `"1.18.0-fork.2"`
- **THEN** the client skips the startup outbound request

#### Scenario: Failed post-upgrade check leaves update_checked_version unchanged
- **WHEN** `settings.update_checked_version` is `"1.17.0"`, the instance upgrades to `"1.18.0"`, and the outbound update check fails or times out
- **THEN** `settings.update_checked_version` remains `"1.17.0"` so the next tick or restart retries reporting `"1.18.0"`
