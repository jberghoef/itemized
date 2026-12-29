# Commit split

Base: `upstream/main` at `8d6c84b` (fetched 2026-12-29, unchanged since merge `3084451`).

Every path that differs from the base is fork-only, rebuilt, or (everything else) product.

## Fork-only
.github/workflows/docker-publish.yml
.gitignore
.graphifyignore
AGENTS.md
FORK.md
CHANGELOG.md
graphify-out/
openspec/changes/
changelog.d/Fixed/isolate-fork-changes.md
web/package.json (version only)
web/package-lock.json (version only)
docs/assets/ (screenshots, regenerated at release)
web/public/help-assets/ (screenshots, regenerated at release)

## Rebuilt with `make docs-build`
README.md
web/src/generated/help/index.ts
