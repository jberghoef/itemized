# Tasks

## 1. Sync tooling (`fork-upstream-sync`)

- [x] 1.1 Create `scripts/sync-upstream.sh`: verify both `origin` and `upstream` remotes exist (abort with a clear message otherwise), require interactive confirmation or `--yes` before `git fetch upstream` (abort without fetching otherwise), create `sync/upstream-<YYYY-MM-DD>` from `main`, and start `git rebase upstream/main`. The script SHALL also have a `--self-test` mode that runs its report/classification logic against built-in fixtures without touching git. Verify with `bash -n scripts/sync-upstream.sh`, `scripts/sync-upstream.sh --self-test` passing, and a non-interactive run without `--yes` that prints "no fetch performed" and exits non-zero without network access.
- [x] 1.2 Add the conflict triage report to the script: on rebase conflict, list every conflicted path with its `FORK.md` row (feature + intended resolution) and flag paths with no FORK.md entry as unexpected. Verify via `--self-test`: its fixture conflict list (e.g. `internal/api/server.go`, `docs/assets/settings.png`, `some/new/file.go`) must map the first two to their FORK.md rows and flag the third as unexpected.
- [x] 1.3 Add generated-artifact handling: classify `docs/assets/`, `web/public/help-assets/`, `web/src/generated/help/`, `graphify-out/`, `CHANGELOG.md`; on conflict resolve to the fork side (`git checkout --theirs -- <paths>` during rebase), list them as "regenerate after rebase", and print the regeneration commands. Verify in a scratch rebase with a synthetic conflict that the files are auto-resolved and appear in the report.
- [x] 1.4 Enable `rerere.enabled` repo-locally from the script (`git config rerere.enabled true`, never `--global`) and note auto-resolved files in the triage report. Verify with `git config --local --get rerere.enabled` returning `true` after a script run and `git config --global --get rerere.enabled` remaining unset.
- [x] 1.5 Update the "Syncing with upstream" section of `FORK.md` to reference `scripts/sync-upstream.sh` as the entry point (consent gate, branch naming, triage report, generated-file policy) and note that rerere is enabled by it. Verify by reading the section and confirming `make release-check` still passes.
## 2. Locale overlay (`ui-internationalization` delta)

- [x] 2.1 Extract the fork-added keys from `web/src/locales/en.json` into a new `web/src/locales/fork/en.json` and remove them from `en.json`, so `git diff upstream/main -- web/src/locales/en.json` is empty. Verify with that git diff plus `make i18n-check` passing.
- [x] 2.2 Move the fork-added keys from each of the 17 non-English `web/src/locales/*.json` files into `web/src/locales/fork/<locale>.json` and remove them from the upstream files, so all 18 `web/src/locales/*.json` are byte-identical to upstream. Verify with `git diff --stat upstream/main -- web/src/locales/` showing no changes outside `fork/`.
- [x] 2.3 Wire the overlay into `web/src/i18n/index.ts`: deep-merge `fork/en.json` over `en` at init, and lazy-load `web/src/locales/fork/<lang>.json` via `import.meta.glob` inside `loadLanguageBundle`, deep-merging over each loaded locale. Also update `web/src/i18n/i18next.d.ts` so `t()` keys include the overlay: `translation: typeof en & typeof forkEn` with `import type forkEn from "../locales/fork/en.json"`. Verify with `cd web && npx tsc --noEmit` passing — fork components such as `OAuthClientsPanel.tsx` call `t("settings.oauthClients...")`, which breaks if the overlay type is missing.
- [x] 2.4 Extend `web/scripts/i18n/check.ts` with the overlay pass: overlay files must be valid JSON, contain no keys absent from `fork/en.json`, match `{{placeholder}}` variables, satisfy required CLDR plural categories, and may omit keys; upstream locale files must not be required to contain overlay keys. Verify `make i18n-check` passes, fails on an intentionally stray overlay key (then revert the fixture), and fails on a placeholder mismatch in an overlay file.
- [x] 2.5 Add web tests for overlay behavior (override for a locale that has the key; English-overlay fallback for a locale that omits it). Verify with `cd web && npm run test -- i18n` passing.
- [x] 2.6 Add the changelog fragment `changelog.d/Changed/easy-upstream-rebases.md` per `.agents/rules/changelog.md`. Verify with `make release-check` passing.

## 3. Verification

- [x] 3.1 Run the full verification suite and fix all findings: `go test ./...`, `go vet ./...`, `gopls check` on modified/all Go files, `make docs-build`, `make docs-check`, `make i18n-check`, `make release-check`, `cd web && npm run test`, and `make build`. Do NOT run `make docs-screenshots` (release-only per openspec/config.yaml). Verify every command exits 0 and `git status` shows no stale generated files after `make docs-build`.

  Caveat (accepted 2026-12-30, fixed same day in a follow-up commit):
  `go test ./...` was intermittently red because `TestAPIDocsExamplesExecute`
  (`internal/docsverify/api_docs_test.go`) never stubbed `srv.UPC`, so the
  `POST /api/upc/search` docs example called the live Open Food Facts API and
  failed when it returned 503. Pre-existing defect from the mcp-open-food-facts
  change, in an upstream-owned file, unrelated to this change. Fixed by
  stubbing `srv.UPC` as `upc_search_test.go` does; the test is now
  deterministic and offline.

## Workflow follow-up

- Review the change, then apply it (`openspec apply`), then archive it (`openspec archive`) once CI is green.
- After apply, run `scripts/sync-upstream.sh` once against a real upstream release to validate the full flow end to end (consent gate, branch naming, triage report, rerere recording). This fetches `upstream` and requires explicit consent per AGENTS.md — never run it during apply.
- Offering the small fork fixes upstream (variants 404, item guards, ScannerDrawer count, screenshots locale pin) remains a separate manual step requiring explicit consent per AGENTS.md; use the draft in `openspec/changes/archive/2026-12-29-isolate-fork-changes/upstream-pr.md` as the pattern.
