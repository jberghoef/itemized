#!/usr/bin/env bash
# sync-upstream.sh — single entry point for rebasing fork main onto upstream/main.
# Consent-gated per AGENTS.md: never fetches upstream without --yes or an
# interactive confirmation. Conflict triage is driven by FORK.md; generated
# artifacts are resolved to the fork side and regenerated, never hand-merged.
# See FORK.md "Syncing with upstream".
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
FORK_MD="$REPO_ROOT/FORK.md"
# Triage reads this snapshot of main's FORK.md: mid-rebase the working tree can
# predate FORK.md (early replayed commits), so the checked-out copy may be absent.
# --absolute-git-dir: in a linked worktree .git is a file, not a directory.
TRIAGE_FORK_MD="$(git -C "$REPO_ROOT" rev-parse --absolute-git-dir)/fork-md-triage-snapshot"

# Generated/binary artifacts: never hand-merge; resolve to the fork side
# (--theirs during rebase) and regenerate after the rebase.
GENERATED_PATTERNS=(
  "docs/assets/*"
  "web/public/help-assets/*"
  "web/src/generated/help/*"
  "graphify-out/*"
  "CHANGELOG.md"
)

die() { echo "sync-upstream: $*" >&2; exit 1; }

is_generated() {
  local path="$1" pattern
  for pattern in "${GENERATED_PATTERNS[@]}"; do
    [[ $path == $pattern ]] && return 0
  done
  return 1
}

# Print every FORK.md table row whose file cell mentions $1 (exact match, or
# pattern match if a row ever uses a glob). Returns 1 when no row matches.
fork_md_row() {
  local path="$1" line cell1 rest token matched=1 md="$TRIAGE_FORK_MD"
  [[ -f $md ]] || md="$FORK_MD"
  [[ -f $md ]] || return 1
  while IFS= read -r line; do
    [[ $line == \|* ]] || continue
    [[ $line =~ ^\|[-:\ |]+\|$ ]] && continue # separator row
    line="${line#|}"
    cell1="${line%%|*}"
    rest="${line#*|}"
    rest="${rest%|}"
    while IFS= read -r token; do
      token="${token#\`}"; token="${token%\`}"
      # Unquoted $token on the right of == : exact match for plain paths,
      # pattern match if a FORK.md row ever uses a glob.
      if [[ $path == $token ]]; then
        printf '%s\n' "$(echo "$rest" | sed 's/^[[:space:]]*//; s/[[:space:]]*$//')"
        matched=0
      fi
    done < <(grep -o '`[^`]*`' <<< "$cell1" || true)
  done < "$md"
  return $matched
}

# Print the triage report for a list of conflicted paths. Pure function of the
# path list plus FORK.md; used by the rebase loop and by --self-test.
print_triage_report() {
  local path row
  echo "Conflict triage (FORK.md-driven):"
  for path in "$@"; do
    echo "  $path"
    if row=$(fork_md_row "$path"); then
      while IFS= read -r line; do
        echo "    FORK.md: $line"
      done <<< "$row"
    fi
    if is_generated "$path"; then
      echo "    generated artifact: resolve to the fork side, regenerate after rebase"
    fi
    if ! row=$(fork_md_row "$path") && ! is_generated "$path"; then
      echo "    UNEXPECTED: no FORK.md entry; add a row to FORK.md before resolving"
    fi
  done
}

print_regeneration_commands() {
  echo "Regenerate after the rebase completes:"
  echo "  make docs-build    # in-app help bundle (web/src/generated/help/)"
  echo "  screenshots (docs/assets/, web/public/help-assets/) and CHANGELOG.md"
  echo "  regenerate at the next release (make release-prepare), per repo rules"
}

# Rewrite the "Upstream base" line in file $1 to version $2 / commit $3.
# Fails loudly when the line is missing.
update_base_line() {
  local file="$1" ver="$2" commit="$3"
  grep -q '^Upstream base: ' "$file" || die "FORK.md has no 'Upstream base: ' line; add it before syncing"
  sed -i "s|^Upstream base: .*|Upstream base: v$ver ($commit)|" "$file"
}

# Parse the root "version" field from a package.json on stdin (first match).
pkg_version() {
  grep -m1 '"version"' | sed -E 's/.*"version"[^"]*"([^"]+)".*/\1/'
}

# Upstream version + commit from the fetched upstream/main ref (local read, no
# network). Prints "<version> <commit>".
upstream_base_info() {
  local ver
  ver=$(git show upstream/main:web/package.json | pkg_version)
  [[ $ver =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "could not parse upstream version from web/package.json (got: '$ver')"
  printf '%s %s\n' "$ver" "$(git rev-parse upstream/main)"
}

self_test() {
  local fails=0 row report p tmp
  assert_contains() {
    local desc="$1" want="$2" got="$3"
    if [[ $got == *"$want"* ]]; then
      printf 'ok   %s\n' "$desc"
    else
      printf 'FAIL %s\n  want substring: %s\n  got: %s\n' "$desc" "$want" "$got"
      fails=$((fails + 1))
    fi
  }

  cp "$FORK_MD" "$TRIAGE_FORK_MD"
  # fork_md_row reads the triage snapshot, not the working tree (mid-rebase the
  # working tree can predate FORK.md).
  local snap; snap=$(mktemp)
  printf '# FORK.md\n\n| `snap/only.go` | snapshot row |\n' > "$snap"
  TRIAGE_FORK_MD="$snap" row=$(fork_md_row "snap/only.go" || true)
  assert_contains "triage reads the pre-rebase snapshot, not the working tree" "snapshot row" "$row"
  rm -f "$snap"
  cp "$FORK_MD" "$TRIAGE_FORK_MD"

  # Task 1.2 fixtures: FORK.md row mapping, generated classification, unexpected.
  row=$(fork_md_row "internal/api/server.go" || true)
  assert_contains "server.go maps to its FORK.md row" "MCPHandler" "$row"
  # Fork overlay files are fork-only; no upstream table row may claim them.
  if fork_md_row "web/src/locales/fork/de.json" > /dev/null; then
    printf 'FAIL fork overlay path matched an upstream FORK.md row\n'; fails=$((fails + 1))
  else
    printf 'ok   fork overlay path matches no upstream FORK.md row\n'
  fi
  if is_generated "docs/assets/settings.png"; then
    printf 'ok   docs/assets/settings.png classified generated\n'
  else
    printf 'FAIL docs/assets/settings.png not classified generated\n'; fails=$((fails + 1))
  fi
  if ! is_generated "some/new/file.go" && ! fork_md_row "some/new/file.go" > /dev/null; then
    printf 'ok   some/new/file.go is unexpected (no row, not generated)\n'
  else
    printf 'FAIL some/new/file.go should be unexpected\n'; fails=$((fails + 1))
  fi

  report=$(print_triage_report "internal/api/server.go" "docs/assets/settings.png" "some/new/file.go")
  assert_contains "report shows the FORK.md row" "MCPHandler" "$report"
  assert_contains "report marks generated paths for regeneration" "regenerate after rebase" "$report"
  assert_contains "report flags unexpected paths" "UNEXPECTED" "$report"

  # fork-version-suffix: upstream base line rewriting and version parsing.
  tmp=$(mktemp)
  printf '# FORK.md\n\nUpstream base: v1.0.0 (aaaa)\n' > "$tmp"
  update_base_line "$tmp" "1.2.3" "bbbb"
  assert_contains "base line rewritten" "Upstream base: v1.2.3 (bbbb)" "$(cat "$tmp")"
  printf '# FORK.md\n' > "$tmp"
  if ( update_base_line "$tmp" "1.2.3" "bbbb" ) 2>/dev/null; then
    printf 'FAIL missing base line not detected\n'; fails=$((fails + 1))
  else
    printf 'ok   missing base line detected\n'
  fi
  rm -f "$tmp"

  local got_ver
  got_ver=$(printf '{\n  "name": "x",\n  "version": "1.2.3",\n  "packages": {\n    "node_modules/dep": {\n      "version": "9.9.9"\n    }\n  }\n}\n' | pkg_version)
  if [[ $got_ver == "1.2.3" ]]; then
    printf 'ok   pkg_version parses the root version (first match wins)\n'
  else
    printf 'FAIL pkg_version parsed %q, want 1.2.3\n' "$got_ver"; fails=$((fails + 1))
  fi

  # Task 1.3 classification list.
  for p in "docs/assets/x.png" "web/public/help-assets/x.png" \
           "web/src/generated/help/index.ts" "graphify-out/x.json" "CHANGELOG.md"; do
    if is_generated "$p"; then
      printf 'ok   generated: %s\n' "$p"
    else
      printf 'FAIL not classified generated: %s\n' "$p"; fails=$((fails + 1))
    fi
  done
  for p in "internal/api/server.go" "web/src/locales/en.json" "docs/configure/mcp-oauth.md"; do
    if ! is_generated "$p"; then
      printf 'ok   not generated: %s\n' "$p"
    else
      printf 'FAIL wrongly classified generated: %s\n' "$p"; fails=$((fails + 1))
    fi
  done

  echo
  if (( fails > 0 )); then
    echo "self-test: $fails failure(s)"
    return 1
  fi
  echo "self-test: all checks passed"
}

# Rebase loop: starts the rebase, auto-resolves generated artifacts to the fork
# side, prints the triage report on every stop, and continues while nothing is
# left for a human. Returns 1 when manual resolution is required.
rebase_loop() {
  local attempt=0 max_attempts=50 empty_stops=0 status output path remaining
  local -a unmerged=() auto_resolved=() rerere_noted=()
  while (( attempt < max_attempts )); do
    attempt=$((attempt + 1))
    if (( attempt == 1 )); then
      set +e; output=$(git rebase upstream/main 2>&1); status=$?; set -e
    else
      set +e; output=$(GIT_EDITOR=true git rebase --continue 2>&1); status=$?; set -e
    fi
    while IFS= read -r path; do
      rerere_noted+=("$path")
    done < <(grep -oE "(Resolved|Staged) '[^']+' using previous resolution" <<< "$output" | sed -E "s/(Resolved|Staged) '([^']+)' using previous resolution/\2/" || true)

    if (( status == 0 )); then
      echo "sync-upstream: rebase onto upstream/main complete on branch $(git branch --show-current)"
      if (( ${#rerere_noted[@]} > 0 )); then
        echo "auto-resolved by rerere (recorded in a previous sync):"
        printf '  %s\n' "${rerere_noted[@]}"
      fi
      if (( ${#auto_resolved[@]} > 0 )); then
        echo "generated artifacts resolved to the fork side:"
        printf '  %s\n' "${auto_resolved[@]}"
        print_regeneration_commands
      fi
      return 0
    fi

    if ! git rev-parse -q --verify REBASE_HEAD > /dev/null; then
      echo "$output" >&2
      die "rebase failed (not a conflict stop); see output above"
    fi

    mapfile -t unmerged < <(git diff --name-only --diff-filter=U)
    if (( ${#unmerged[@]} == 0 )); then
      # No conflicted paths: rerere may have auto-resolved everything (the next
      # --continue proceeds), or the stop is an empty-commit/other stop.
      empty_stops=$((empty_stops + 1))
      if (( empty_stops >= 2 )); then
        echo "$output" >&2
        die "rebase stopped with no conflicted paths; finish manually: git rebase --continue / --skip / --abort"
      fi
      continue
    fi
    empty_stops=0

    for path in "${unmerged[@]}"; do
      if is_generated "$path"; then
        if git checkout --theirs -- "$path" 2> /dev/null; then
          git add -- "$path"
          auto_resolved+=("$path")
        fi
      fi
    done

    echo "sync-upstream: rebase stopped on conflicts (stop $attempt)"
    print_triage_report "${unmerged[@]}"
    if (( ${#rerere_noted[@]} > 0 )); then
      echo "auto-resolved by rerere (recorded in a previous sync):"
      printf '  %s\n' "${rerere_noted[@]}"
    fi

    remaining=$(git diff --name-only --diff-filter=U)
    if [[ -z $remaining ]]; then
      echo "sync-upstream: all conflicts were generated artifacts, auto-resolved to the fork side; continuing"
      continue
    fi

    echo
    echo "Resolve the remaining conflicts using the FORK.md rows above, then:"
    echo "  git add <paths>"
    echo "  git rebase --continue"
    echo "(or: git rebase --abort to back out)"
    print_regeneration_commands
    return 1
  done
  die "rebase stopped $max_attempts times; finish manually"
}

main() {
  local yes=0 ans remotes branch
  while (( $# > 0 )); do
    case "$1" in
      --yes) yes=1 ;;
      --self-test) self_test; exit $? ;;
      -h|--help)
        echo "usage: scripts/sync-upstream.sh [--yes] [--self-test]"
        echo "  --yes        skip the interactive confirmation before git fetch upstream"
        echo "  --self-test  run the report/classification logic against built-in fixtures (no git)"
        exit 0
        ;;
      *) die "unknown argument: $1 (try --help)" ;;
    esac
    shift
  done

  remotes=$(git remote)
  grep -qx origin <<< "$remotes" || die "remote 'origin' not found; run this from the fork clone"
  grep -qx upstream <<< "$remotes" || die "remote 'upstream' not found; add it: git remote add upstream git@github.com:itemizedapp/itemized.git"

  if (( yes == 0 )); then
    if [[ -t 0 ]]; then
      read -r -p "Fetch upstream (github.com/itemizedapp/itemized) and rebase main onto upstream/main? [y/N] " ans || true
      [[ $ans =~ ^[Yy]$ ]] || { echo "sync-upstream: no fetch performed"; exit 1; }
    else
      echo "sync-upstream: no fetch performed (non-interactive run without --yes)" >&2
      exit 1
    fi
  fi

  if git status --porcelain | grep -q .; then
    die "working tree is not clean; commit or stash first"
  fi

  # Snapshot main's FORK.md for triage before the rebase checkouts replace the
  # working tree with early replayed commits that predate FORK.md.
  cp "$FORK_MD" "$TRIAGE_FORK_MD"

  # Repo-local only, never --global (design D2). autoUpdate stages recorded
  # resolutions so an identical conflict replays without stopping (spec).
  git config rerere.enabled true
  git config rerere.autoUpdate true
  echo "sync-upstream: rerere.enabled=true, rerere.autoUpdate=true (repo-local)"

  git fetch upstream

  branch="sync/upstream-$(date +%F)"
  if git show-ref --verify --quiet "refs/heads/$branch"; then
    die "branch $branch already exists; delete it or rebase manually"
  fi
  git checkout -b "$branch" main
  echo "sync-upstream: created $branch from main; rebasing onto upstream/main"

  if rebase_loop; then
    # Rebase completed: record the new upstream base in FORK.md on this branch.
    # Capture before reading: a failing command substitution inside a herestring
    # would not abort under set -e and would corrupt the base line.
    local info ver commit
    info=$(upstream_base_info)
    read -r ver commit <<< "$info"
    update_base_line "$FORK_MD" "$ver" "$commit"
    if ! git diff --quiet -- FORK.md; then
      git add FORK.md
      git commit -q -m "docs: record upstream base v$ver in FORK.md"
      echo "sync-upstream: FORK.md upstream base updated to v$ver"
    fi
  else
    echo "sync-upstream: rebase needs manual resolution; the FORK.md upstream base is updated only after a completed rebase" >&2
    return 1
  fi
}

main "$@"
