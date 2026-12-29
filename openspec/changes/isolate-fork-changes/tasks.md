# Tasks

## 1. Repair the merge (on a work branch)

- [x] 1.1 For each file changed on both sides, check every hunk of `59c4590..3084451^1` against `HEAD` and list what is missing; verify the list accounts for each hunk as present, moved, superseded or lost
- [x] 1.2 Restore the lost server behavior (OAuth routes, SSO linking, `OIDC_RECOVERY`, verified email at sign-in, `mcp_oauth_enabled`, `Handler()` call in the MCP test setup); add a test for any restored behavior that has none and verify `go test ./internal/...` passes
- [x] 1.3 Restore anything else found in 1.1; verify each with a test or a stated reason it needs none

## 2. Isolate the additions

- [x] 2.1 Move routes and SSO linking into feature-named files and remove `authedRoutes()`; verify `go test ./internal/api/... ./internal/mcp/...` passes
- [x] 2.2 Rename `fork_*_test.go` and reword fork-specific comments; verify `rg -i "fork (fix|exception)" internal` finds nothing
- [x] 2.3 Update `FORK.md` with the new layout and the sync procedure from design.md; verify every upstream file it lists still differs from upstream

## 3. Verify and record

- [x] 3.1 Following `.agents/rules/changelog.md`, add fragments for MCP, OAuth and SSO linking (with `Upgrade note:` lines for migrations and env vars) and, separately, `changelog.d/Fixed/isolate-fork-changes.md` for the merge repair; verify `make release-check` passes
- [x] 3.2 Run `go test ./...`, `go vet ./...`, `gopls check` on changed Go files, `npm test` in `web`, `make docs-build`, `make docs-check`, `make docs-a11y`, `make i18n-check` and `make build`; verify all pass, then run `graphify update .`
- [x] 3.3 Push the work branch to `origin` and open a pull request into `main` with `--repo jberghoef/itemized`; verify CI is green

## 4. Build the two commits

- [x] 4.1 Ask consent to fetch upstream; if given, fetch and bring the work branch up to date, then repeat 3.2 and wait for CI on the 3.3 pull request; verify the base commit used is recorded
- [x] 4.2 Write the path list that splits the diff from upstream into product and fork-only (including `CHANGELOG.md`, the changelog fragments, `web/package*.json`, `.gitignore`, `Dockerfile`, hunk by hunk where mixed; generated files are listed as rebuilt, not copied); verify every differing path is assigned
- [x] 4.3 On a new branch from upstream, check out the product paths, run `make docs-build`, and commit as one commit; verify it passes 3.2 without `graphify update` and contains no fork-only path or content
- [x] 4.4 Add the fork-only commit on top; verify `git diff <repaired work branch>` is empty apart from recorded upstream updates

## 5. Publish

- [x] 5.1 Push a backup of the current `main` to `origin`; verify the backup ref resolves to the old `main`
- [ ] 5.2 Confirm with the user, then `git push --force-with-lease` the new `main` to `origin`; only if CI was green for the same tree; verify the run on `main` passes (`gh run list --repo jberghoef/itemized`)
- [x] 5.3 Push a PR branch at the product commit to `origin`; verify it is exactly one commit ahead of upstream and hand the user a draft PR description, without opening anything upstream
- [ ] 5.4 Confirm with the user, then release `1.27.1` (`make release-prepare VERSION=1.27.1`, commit, tag, push to `origin`); verify the tag's CI run passes and the GitHub release exists
