# Proposal

## Why

This fork rebases onto `upstream/main` after every upstream release, but each sync is currently a manual, error-prone exercise: conflicts land in a known set of upstream-owned files plus 18 locale JSONs and a pile of generated/binary artifacts, and nothing records how a conflict was resolved, so the same hunks are re-resolved by hand every time. The fork's intentional differences are already documented in `FORK.md`, but nothing consumes that map during a rebase. Making the sync a single scripted, rerere-assisted routine turns a recurring risky afternoon into a reviewable checklist.

## What Changes

- Add `scripts/sync-upstream.sh`, the single entry point for syncing with upstream: it asks for explicit confirmation before `git fetch upstream` (per AGENTS.md, upstream is never contacted without consent), creates a `sync/upstream-<date>` branch, rebases the fork commits onto `upstream/main`, and enables repo-local `rerere` so repeated identical conflicts auto-resolve.
- On rebase conflicts, the script prints a triage report mapping each conflicted path to its `FORK.md` row (which fork feature owns it, what the intended resolution is), instead of leaving the resolver to re-derive it.
- Generated and binary artifacts (`docs/assets/*.png`, `web/public/help-assets/*.png`, `web/src/generated/help/`, `graphify-out/`, `CHANGELOG.md`) are never hand-merged during a rebase: the script resolves them to the fork side, lists them in the report, and the post-rebase step regenerates them (`make docs-build`; screenshots and `CHANGELOG.md` are regenerated at the next release, as today).
- Move the fork's translation keys out of the 18 upstream-owned `web/src/locales/*.json` files into a fork-only overlay under `web/src/locales/fork/` that is deep-merged at runtime (English overlay bundled synchronously, other locales lazy-loaded), so upstream locale edits never conflict with fork strings again. Missing overlay keys in a locale fall back to the English overlay.
- Extend the i18n parity check (`make i18n-check`) to validate the overlay files (valid JSON, no stray keys vs. the English overlay, placeholder parity) while no longer requiring upstream locale files to contain fork keys.
- Update `FORK.md`'s "Syncing with upstream" section to reference the script.

Out of scope: opening pull requests against the upstream repository (requires separate explicit consent per AGENTS.md and stays a manual step), and any change to upstream's own files beyond what `FORK.md` already lists.

## Capabilities

### New Capabilities

- `fork-upstream-sync`: the repository provides a scripted, consent-gated, rerere-assisted workflow for rebasing fork `main` onto `upstream/main`, with conflict triage driven by `FORK.md` and a never-hand-merge policy for generated artifacts.

### Modified Capabilities

- `ui-internationalization`: locale catalogs gain a fork overlay layer (`web/src/locales/fork/`) that is deep-merged at runtime with English-overlay fallback, and the automated parity check validates overlay files separately instead of requiring upstream locale files to carry fork keys.

## Impact

- New: `scripts/sync-upstream.sh`; `web/src/locales/fork/*.json` overlay catalogs; tests for the sync script report and for overlay loading.
- Modified: `web/src/i18n/index.ts` (overlay merge), `web/src/i18n/i18next.d.ts` (`t()` key types include the overlay), `web/scripts/i18n/check.ts` (overlay parity rules), the 18 `web/src/locales/*.json` files (fork keys removed, so they match upstream exactly), `FORK.md` (sync section), `openspec/specs/ui-internationalization` delta.
- No API, database, dependency, or user-facing behavior changes; no new dependencies. Changelog fragment under `changelog.d/` per the repo rules.
- Fork hygiene (AGENTS.md "Keeping changes detached from upstream"): the sync script, overlay catalogs, and their tests are fork-only files; the only edits to upstream-owned files are `web/src/i18n/index.ts`, `web/scripts/i18n/check.ts`, and the locale JSONs (which become identical to upstream).
