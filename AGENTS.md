# Agent instructions

## Upstream repository

This repository is a fork of `itemizedapp/itemized` (the `upstream` remote).
**Never interact with that original repository without the user's explicit
consent.** This covers pushing, opening or commenting on pull requests and
issues, and any other action there, including fetching or reading through `git`
or `gh`. Consent applies only to the action the user approved.

Work against the fork, `jberghoef/itemized` (`origin`). `gh` can default to the
parent repository in a fork, so pass `--repo jberghoef/itemized` to `gh`
commands.

## Keeping changes detached from upstream

Keep fork changes as detached from upstream as possible so rebases stay
manageable: prefer new files, new endpoints, new tools, and additive edits over
modifying files or behavior that upstream also touches. When an upstream file
must change, keep the diff minimal and self-contained (no drive-by refactors),
and flag the touchpoint in the PR description so a future rebase knows where
the conflict will land.
