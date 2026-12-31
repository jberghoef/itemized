# Spec Delta

## ADDED Requirements

### Requirement: Sync maintains the tracked upstream base in FORK.md
After a confirmed fetch and a successfully completed rebase onto `upstream/main`, `scripts/sync-upstream.sh` SHALL update the "Upstream base" line in `FORK.md` to the version in `upstream/main`'s `web/package.json` together with the rebased `upstream/main` commit, and SHALL include that update in the sync branch. When the script aborts before fetching (no confirmation), it SHALL NOT modify the line. The line SHALL use the form `Upstream base: vX.Y.Z (<commit>)`.

#### Scenario: Confirmed sync updates the upstream base line
- **WHEN** a maintainer confirms the fetch, `git fetch upstream` runs, and `git rebase upstream/main` completes without unresolved conflicts
- **THEN** `FORK.md` on the `sync/upstream-<YYYY-MM-DD>` branch records the new `Upstream base: vX.Y.Z (<commit>)` matching `upstream/main`

#### Scenario: Aborted sync leaves the upstream base line untouched
- **WHEN** a maintainer runs `scripts/sync-upstream.sh` and declines the confirmation prompt
- **THEN** `FORK.md` is unchanged and no upstream fetch happened

#### Scenario: Failed rebase does not update the upstream base line
- **WHEN** the rebase stops on a conflict that the maintainer does not resolve in this run
- **THEN** the "Upstream base" line still shows the previous base, and the triage report reminds that the base is updated only after a completed rebase
