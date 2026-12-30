---
title: Syncing the fork with upstream
summary: Rebase this fork onto upstream releases with the consent-gated sync script.
audience: developer
entry_point: under-the-hood
order: 7
capabilities:
  - fork-upstream-sync
screens: []
---

This fork tracks `itemizedapp/itemized` as the `upstream` remote. After an upstream release, rebase the fork's `main` onto `upstream/main` with one command:

```bash
scripts/sync-upstream.sh
```

The script asks for confirmation before `git fetch upstream` (`--yes` skips the prompt; non-interactive runs without it abort before any network access), enables rerere in the repo-local git config, creates a `sync/upstream-<YYYY-MM-DD>` branch from `main`, and starts `git rebase upstream/main`.

When the rebase stops on conflicts, the script prints a triage report that maps every conflicted path to its row in `FORK.md`; paths with no row are flagged as unexpected. Generated artifacts (`docs/assets/`, `web/public/help-assets/`, `web/src/generated/help/`, `graphify-out/`, `CHANGELOG.md`) are resolved to the fork side automatically and listed for regeneration: run `make docs-build` after the rebase, while screenshots and `CHANGELOG.md` regenerate at the next release.

Run `scripts/sync-upstream.sh --self-test` to exercise the report and classification logic against built-in fixtures without touching git. See `FORK.md` at the repository root for the full map of intentional differences from upstream.
