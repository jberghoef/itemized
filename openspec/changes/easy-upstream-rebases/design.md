# Design

## Context

The fork's `main` is `upstream/main` plus a handful of fork commits (currently one large feature commit, tooling/docs commits, and release commits). `FORK.md` already documents which upstream-owned files carry intentional fork edits and which files are fork-only (never conflict). Today a sync is manual: fetch upstream, rebase, and re-derive every conflict resolution by hand — including 18 locale JSONs, generated help, screenshots, `CHANGELOG.md`, and binary assets. See proposal.md for motivation. Constraints: AGENTS.md forbids contacting `upstream` without explicit user consent; generated screenshots and `CHANGELOG.md` are only regenerated during release; `make docs-build` regenerates the in-app help bundle.

## Goals / Non-Goals

**Goals:**
- One command (`scripts/sync-upstream.sh`) takes a maintainer from "upstream released" to "rebased branch + triage report" with a consent gate before any upstream fetch.
- Recurring identical conflicts stop requiring manual resolution (rerere).
- Fork translation keys stop touching the 18 upstream locale files, removing the largest conflict surface.
- Generated/binary artifacts are resolved mechanically and regenerated, never hand-merged.

**Non-Goals:**
- Opening PRs or issues against the upstream repository (separate, consent-gated manual step; `openspec/changes/archive/2026-12-29-isolate-fork-changes/upstream-pr.md` is the draft pattern).
- Changing any upstream-owned file beyond the FORK.md list; no changes to runtime app behavior (the overlay is translation-key plumbing only).
- Rebase strategy changes (still rebase, still never take one side of a whole file).

## Decisions

- **D1: One script as the entry point, with a consent gate.** `scripts/sync-upstream.sh` prompts (or requires `--yes`) before `git fetch upstream`, because AGENTS.md forbids upstream contact without consent. Alternative: document manual commands in FORK.md only — rejected, because a recurring process needs a single command that encodes the consent gate, branch naming, and rebase invocation.
- **D2: rerere enabled repo-locally by the script.** `git config rerere.enabled true` (repo-local, not `--global`) so recorded resolutions live with the clone and travel with the documented workflow. Alternative: global config — rejected, keeps the machine untouched.
- **D3: Generated artifacts resolved fork-side, then regenerated — not merge drivers.** The script classifies `docs/assets/`, `web/public/help-assets/`, `web/src/generated/help/`, `graphify-out/`, `CHANGELOG.md` and checks out the fork side (`--theirs` during rebase) for conflicts there, listing them in the report. Alternative: `.gitattributes` `merge=ours` drivers — rejected, because silently dropping upstream changes to generated files would mask upstream doc/UI changes; regeneration after the rebase is explicit instead (`make docs-build` immediately; screenshots and `CHANGELOG.md` at the next release per the repo rules).
- **D4: Conflict triage parsed from FORK.md, not hardcoded.** The script greps FORK.md tables for each conflicted path. Alternative: a hardcoded list in the script — rejected, two sources of truth; FORK.md is already maintained per sync.
- **D5: Locale overlay in `web/src/locales/fork/`, deep-merged via i18next.** English overlay (`fork/en.json`) is bundled synchronously and merged over `en` at init with `addResourceBundle(lang, "translation", bundle, /*deep*/ true, /*overwrite*/ true)`; non-English overlays lazy-load with their locale bundle via Vite's `import.meta.glob("../locales/fork/*.json")` (mirroring the existing dynamic-import pattern in `web/src/i18n/index.ts`) and merge the same way. Existing fork keys are moved out of the 18 upstream `locales/*.json` into the overlay, so those files become byte-identical to upstream. `web/src/i18n/i18next.d.ts` types `t()` keys from `en.json` alone, so it is updated to intersect with the overlay type (`typeof en & typeof forkEn`); without that, `tsc --noEmit` fails on every fork `t()` call (e.g. `t("settings.oauthClients...")` in `OAuthClientsPanel.tsx`). Alternatives: keep editing all 18 files (rejected — every upstream locale edit conflicts); single English-only overlay (rejected — drops the existing placeholder translations in the 17 other locales and future translated fork strings); build-time codegen into the locale files (rejected — reintroduces edits to upstream files at build time and complicates `make i18n-check`).
- **D6: Parity check extended, not replaced.** `web/scripts/i18n/check.ts` gains an overlay pass: overlay files must be valid JSON, have no stray keys vs. `fork/en.json`, match `{{placeholder}}`s, and satisfy CLDR plural categories; missing keys in a non-English overlay are allowed (runtime falls back to the English overlay). Upstream locale files are no longer required to contain fork keys. This is the spec-level change recorded in the `ui-internationalization` delta.

## Risks / Trade-offs

- [Overlay key silently falling back to English could mask a missing translation] → Mitigation: the parity check fails on stray/malformed overlay keys and the overlay has its own en source of truth, so a missing non-English overlay key is a deliberate fallback, not corruption.
- [rerere only replays byte-identical conflict hunks] → Mitigation: after a large upstream refactor of `server.go`/`items.go`/`auth.go`, expect one manual pass; the triage report still maps the file to its FORK.md row.
- [Fork-side resolution of generated files could mask an upstream docs change until regeneration] → Mitigation: the post-rebase step runs `make docs-build` and `make docs-check`; `docs-check` fails on stale generated help.
- [import.meta.glob path coupling] → Mitigation: the glob is relative to `web/src/i18n/index.ts`; if the locales directory moves, `tsc` and the i18n tests catch it.
- [Script assumes fork remote names `upstream` and `origin`] → Mitigation: the script verifies both remotes exist up front and aborts with a clear message otherwise.

## Migration Plan

1. Land the sync script and FORK.md update. Validate the full flow with one real sync after apply — explicit consent required, since it runs `git fetch upstream` (never during apply; see tasks.md Workflow follow-up).
2. Land the locale overlay: extract current fork keys from `en.json` into `fork/en.json` and from each of the 17 other locale files into `fork/<locale>.json`, delete them from the upstream files, wire the merge in `web/src/i18n/index.ts`, extend `check.ts`.
3. Verify: `make i18n-check`, `npm run test` (web), `tsc --noEmit`, `make docs-build`, `make docs-check`, `go test ./...`, `go vet ./...`, `gopls check`, `make build`, `make release-check`. Do NOT run `make docs-screenshots` during apply (release-only per repo rules).
4. Rollback: the overlay is additive; removing the merge lines in `index.ts` and restoring the locale files from git restores current behavior. The script is inert unless run.

## Open Questions

None blocking. (Whether non-English overlay files may omit keys was decided in D6: yes, with English-overlay fallback, matching the existing "missing key falls back to English" behavior.)
