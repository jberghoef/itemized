# fork-upstream-sync Specification

## Purpose

Gives the fork a single, repeatable, consent-gated workflow for rebasing its `main` onto `upstream/main`, with conflict triage driven by `FORK.md`, automatic replay of previously resolved conflicts via `rerere`, and a never-hand-merge rule for generated and binary artifacts.

## Requirements

### Requirement: Single scripted upstream sync entry point
The repository SHALL provide `scripts/sync-upstream.sh` as the single entry point for syncing with upstream. The script SHALL NOT run `git fetch upstream` unless the user explicitly confirms (interactive prompt or an explicit flag); without confirmation it SHALL abort before any network access. With confirmation it SHALL fetch `upstream`, create a `sync/upstream-<YYYY-MM-DD>` branch from the fork's `main`, and rebase the fork's commits onto `upstream/main`.

#### Scenario: Run without confirmation aborts before fetching
- **WHEN** a maintainer runs `scripts/sync-upstream.sh` and declines the confirmation prompt (or runs it non-interactively without the explicit flag)
- **THEN** the script exits without running `git fetch upstream` and prints that no upstream fetch happened

#### Scenario: Confirmed run fetches, branches, and rebases
- **WHEN** a maintainer runs `scripts/sync-upstream.sh` and confirms the upstream fetch
- **THEN** `git fetch upstream` runs, a branch `sync/upstream-<YYYY-MM-DD>` is created from `main`, and `git rebase upstream/main` starts on that branch

### Requirement: Conflict triage report driven by FORK.md
When the rebase stops on conflicts, the script SHALL print a triage report that lists every conflicted path together with its `FORK.md` entry (the fork feature that owns the file and the intended resolution), and SHALL mark paths that have no `FORK.md` entry as unexpected. `FORK.md` SHALL remain the single authoritative map of intentional fork modifications to upstream-owned files.

#### Scenario: Conflicted upstream-owned file is mapped to its FORK.md row
- **WHEN** the rebase stops with `internal/api/server.go` conflicted
- **THEN** the triage report shows `internal/api/server.go` with its `FORK.md` row (MCP/OAuth wiring hooks) so the resolver knows the intended change instead of re-deriving it

#### Scenario: Conflicted file without a FORK.md entry is flagged
- **WHEN** the rebase stops with a path that appears in no `FORK.md` table
- **THEN** the triage report lists it as unexpected, prompting the resolver to add a `FORK.md` row before resolving

### Requirement: Generated and binary artifacts are never hand-merged
During a rebase the script SHALL treat `docs/assets/`, `web/public/help-assets/`, `web/src/generated/help/`, `graphify-out/`, and `CHANGELOG.md` as generated: conflicts in these paths SHALL be resolved to the fork side automatically, listed in the triage report as "regenerate after rebase", and the script SHALL print the regeneration commands (`make docs-build`; screenshots and `CHANGELOG.md` are regenerated at the next release, per the repo's release rules).

#### Scenario: Binary screenshot conflict resolves to the fork side
- **WHEN** the rebase stops with `docs/assets/settings.png` conflicted
- **THEN** the script checks out the fork version of the file, marks it resolved, and lists it in the report as regenerated at the next release instead of stopping for a manual binary merge

#### Scenario: Generated help bundle conflict is listed for regeneration
- **WHEN** the rebase stops with `web/src/generated/help/index.ts` conflicted
- **THEN** the fork version is kept and the report instructs running `make docs-build` after the rebase completes

### Requirement: Repeated identical conflicts auto-resolve via rerere
The script SHALL enable `rerere.enabled` in the repository-local git config (without changing global config), so that a conflict already resolved once in a previous sync is automatically re-resolved when the identical hunk conflict reappears.

#### Scenario: Second sync with an identical conflict resolves automatically
- **WHEN** a conflict in `internal/api/server.go` was resolved and recorded by `rerere` in a previous sync, and the same hunk conflicts again on the next sync
- **THEN** git replays the recorded resolution without stopping, and the triage report notes the auto-resolved file

#### Scenario: First-time conflict is recorded for future syncs
- **WHEN** a conflict is resolved manually during a sync run with `rerere.enabled` active
- **THEN** git records the resolution so a future identical conflict auto-resolves
