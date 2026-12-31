package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleChangelog = `# Changelog

All notable changes to itemized are documented here.

## [Unreleased]

Unreleased changes live as fragments in [` + "`changelog.d/`" + `](changelog.d/). Do not add entries here by hand; ` + "`make release-prepare`" + ` assembles this section on release.

## [1.2.4](https://github.com/itemizedapp/itemized/compare/v1.2.3...v1.2.4) (2026-11-29)

### Code Refactoring

- clean up settings panels

[Unreleased]: https://github.com/itemizedapp/itemized/compare/v1.2.4...HEAD
`

const samplePackageJSON = `{
  "name": "itemized-web",
  "private": true,
  "version": "1.2.4",
  "dependencies": {
    "same-ver-dep": "1.2.4"
  }
}
`

const sampleLockfileJSON = `{
  "name": "itemized-web",
  "version": "1.2.4",
  "lockfileVersion": 3,
  "packages": {
    "": {
      "name": "itemized-web",
      "version": "1.2.4",
      "dependencies": {
        "same-ver-dep": "1.2.4"
      }
    },
    "node_modules/same-ver-dep": {
      "version": "1.2.4"
    }
  }
}
`

func setupRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	for _, sec := range sectionOrder {
		if err := os.MkdirAll(filepath.Join(dir, "changelog.d", sec), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "web"), 0o755); err != nil {
		t.Fatal(err)
	}

	mustWrite(t, filepath.Join(dir, "CHANGELOG.md"), sampleChangelog)
	mustWrite(t, filepath.Join(dir, "web", "package.json"), samplePackageJSON)
	mustWrite(t, filepath.Join(dir, "web", "package-lock.json"), sampleLockfileJSON)
	return dir
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeForkMD(t *testing.T, dir, base string) {
	t.Helper()
	mustWrite(t, filepath.Join(dir, "FORK.md"), "# FORK.md\n\nUpstream base: v"+base+" (abc123)\n")
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPrepareFinalReleaseAndLockfileSafety(t *testing.T) {
	dir := setupRepo(t)
	writeForkMD(t, dir, "1.2.5")

	mustWrite(t, filepath.Join(dir, "changelog.d", "Added", "oidc-groups.md"),
		"- **OIDC group mapping.** Map OIDC claims to household roles.\n  Upgrade note: Adds optional `OIDC_ADMIN_GROUP` environment variable.\n")
	mustWrite(t, filepath.Join(dir, "changelog.d", "Fixed", "scanner-focus.md"),
		"- **Barcode focus.** Restore input focus after closing the scan drawer.\n")

	err := runPrepare(options{root: dir, version: "1.2.5", date: "2026-12-01"})
	if err != nil {
		t.Fatalf("runPrepare failed: %v", err)
	}

	cl := mustRead(t, filepath.Join(dir, "CHANGELOG.md"))
	for _, want := range []string{
		"## [1.2.5] - 2026-12-01",
		"### Upgrade notes\n\n- Adds optional `OIDC_ADMIN_GROUP` environment variable.",
		"### Added\n\n- **OIDC group mapping.**",
		"### Fixed\n\n- **Barcode focus.**",
		"[Unreleased]: https://github.com/itemizedapp/itemized/compare/v1.2.5...HEAD",
		"[1.2.5]: https://github.com/itemizedapp/itemized/compare/v1.2.4...v1.2.5",
	} {
		if !strings.Contains(cl, want) {
			t.Errorf("CHANGELOG.md missing %q\ngot:\n%s", want, cl)
		}
	}
	if strings.Contains(cl, "Upgrade note:") {
		t.Errorf("Upgrade note prefix was not stripped from bullet:\n%s", cl)
	}

	// Consumed fragments must be deleted.
	if _, err := os.Stat(filepath.Join(dir, "changelog.d", "Added", "oidc-groups.md")); !os.IsNotExist(err) {
		t.Error("expected consumed fragment to be deleted")
	}

	// Lockfile root and packages[""] bumped; dependency version "1.2.4" untouched.
	lock := mustRead(t, filepath.Join(dir, "web", "package-lock.json"))
	if strings.Count(lock, `"version": "1.2.5"`) != 2 {
		t.Errorf("expected exactly 2 root version bumps in lockfile, got:\n%s", lock)
	}
	if !strings.Contains(lock, "\"node_modules/same-ver-dep\": {\n      \"version\": \"1.2.4\"") {
		t.Errorf("dependency version was unexpectedly modified:\n%s", lock)
	}

	// --check must fail while TODO placeholder remains, then pass once replaced.
	if err := runCheck(dir); err == nil {
		t.Error("expected runCheck to fail while TODO placeholder exists")
	}
	mustWrite(t, filepath.Join(dir, "CHANGELOG.md"), strings.Replace(cl, todoPlaceholder, "Summary text.", 1))
	if err := runCheck(dir); err != nil {
		t.Fatalf("expected runCheck to pass after replacing TODO, got: %v", err)
	}
}

func TestReleaseCandidateLifecycle(t *testing.T) {
	dir := setupRepo(t)
	writeForkMD(t, dir, "1.3.0")
	fragPath := filepath.Join(dir, "changelog.d", "Added", "bulk-edit.md")
	mustWrite(t, fragPath, "- **Bulk expiration updates.** Edit multiple items at once.\n")

	// 1. Cut 1.3.0-rc.1
	if err := runPrepare(options{root: dir, version: "1.3.0-rc.1", date: "2026-12-01"}); err != nil {
		t.Fatalf("rc.1 failed: %v", err)
	}
	// Fragment must remain; web/package.json must stay at 1.2.4.
	if _, err := os.Stat(fragPath); err != nil {
		t.Fatalf("expected fragment to stay on RC: %v", err)
	}
	if v, _ := readJSONVersion(filepath.Join(dir, "web", "package.json"), []string{"version"}); v != "1.2.4" {
		t.Fatalf("RC should not bump package.json, got %s", v)
	}

	// 2. Re-preparing the already-open 1.3.0-rc.1 must fail (not greater than
	// the existing candidate). A different base is already blocked by the
	// FORK.md base check.
	if err := runPrepare(options{root: dir, version: "1.3.0-rc.1", date: "2026-12-01"}); err == nil {
		t.Fatal("expected re-preparing the open 1.3.0-rc.1 to fail")
	}

	// 3. Final 1.3.0 replaces 1.3.0-rc.1 and deletes fragments.
	if err := runPrepare(options{root: dir, version: "1.3.0", date: "2026-12-03"}); err != nil {
		t.Fatalf("final 1.3.0 failed: %v", err)
	}
	cl := mustRead(t, filepath.Join(dir, "CHANGELOG.md"))
	if strings.Contains(cl, "1.3.0-rc.1") {
		t.Errorf("final release should strip rc.1 section and link:\n%s", cl)
	}
	if !strings.Contains(cl, "[1.3.0]: https://github.com/itemizedapp/itemized/compare/v1.2.4...v1.3.0") {
		t.Errorf("missing 1.3.0 compare link:\n%s", cl)
	}
}

func TestRejectsHandEditedUnreleased(t *testing.T) {
	dir := setupRepo(t)
	bad := strings.Replace(sampleChangelog, "## [Unreleased]\n", "## [Unreleased]\n\n- Sneaky manual bullet\n", 1)
	mustWrite(t, filepath.Join(dir, "CHANGELOG.md"), bad)

	if err := runCheck(dir); err == nil {
		t.Fatal("expected runCheck to reject manual bullet under ## [Unreleased]")
	}
}

func TestForkVersionGrammarAndOrdering(t *testing.T) {
	for _, c := range []struct{ raw, want string }{
		{"1.2.5", "1.2.5"},
		{"v1.2.5-fork.1", "1.2.5-fork.1"},
		{"1.2.5-rc.2", "1.2.5-rc.2"},
		{"1.2.5-fork.1-rc.2", "1.2.5-fork.1-rc.2"},
	} {
		v, err := parseSemver(c.raw)
		if err != nil {
			t.Errorf("parseSemver(%q) failed: %v", c.raw, err)
			continue
		}
		if v.String() != c.want {
			t.Errorf("parseSemver(%q).String() = %q, want %q", c.raw, v.String(), c.want)
		}
	}
	for _, bad := range []string{"1.2.5-fork.0", "1.2.5-fork", "1.2.5-fork.1-rc.0", "1.2.5-rc.1-fork.1"} {
		if _, err := parseSemver(bad); err == nil {
			t.Errorf("parseSemver(%q) should fail", bad)
		}
	}

	// Fork-aware ordering: base numerically, then plain < -fork.N, rc below final.
	pairs := [][2]string{
		{"1.2.4", "1.2.5"},
		{"1.2.5", "1.2.5-fork.1"},   // plain below fork on equal base (opposite of SemVer)
		{"1.2.5-fork.1", "1.2.5-fork.2"},
		{"1.2.5-fork.2", "1.2.6"},
		{"1.2.5-fork.1-rc.1", "1.2.5-fork.1"}, // rc below its line's final
		{"1.2.5-rc.1", "1.2.5"},
	}
	for _, p := range pairs {
		a, errA := parseSemver(p[0])
		b, errB := parseSemver(p[1])
		if errA != nil || errB != nil {
			t.Fatalf("parse failed for %q / %q: %v / %v", p[0], p[1], errA, errB)
		}
		if a.Compare(b) >= 0 {
			t.Errorf("expected %s < %s under fork ordering", p[0], p[1])
		}
		if b.Compare(a) <= 0 {
			t.Errorf("expected %s > %s under fork ordering", p[1], p[0])
		}
	}
}

func TestForkSuffixedRelease(t *testing.T) {
	dir := setupRepo(t)
	writeForkMD(t, dir, "1.2.5")
	mustWrite(t, filepath.Join(dir, "changelog.d", "Changed", "fork-tooling.md"),
		"- **Fork versioning.** Suffix fork releases on the upstream base.\n")

	// 1.2.5-fork.1 over latest plain 1.2.4 succeeds.
	if err := runPrepare(options{root: dir, version: "1.2.5-fork.1", date: "2026-12-01"}); err != nil {
		t.Fatalf("runPrepare 1.2.5-fork.1 failed: %v", err)
	}
	cl := mustRead(t, filepath.Join(dir, "CHANGELOG.md"))
	for _, want := range []string{
		"## [1.2.5-fork.1] - 2026-12-01",
		"[Unreleased]: https://github.com/itemizedapp/itemized/compare/v1.2.5-fork.1...HEAD",
		"[1.2.5-fork.1]: https://github.com/itemizedapp/itemized/compare/v1.2.4...v1.2.5-fork.1",
	} {
		if !strings.Contains(cl, want) {
			t.Errorf("CHANGELOG.md missing %q\ngot:\n%s", want, cl)
		}
	}
	if v, _ := readJSONVersion(filepath.Join(dir, "web", "package.json"), []string{"version"}); v != "1.2.5-fork.1" {
		t.Errorf("package.json version = %q, want 1.2.5-fork.1", v)
	}

	// runCheck passes once the TODO is replaced: the compare-link check uses
	// the suffixed heading as latest.
	mustWrite(t, filepath.Join(dir, "CHANGELOG.md"), strings.Replace(cl, todoPlaceholder, "Summary text.", 1))
	if err := runCheck(dir); err != nil {
		t.Fatalf("runCheck after suffixed release failed: %v", err)
	}

	// Rejected targets (monotonicity runs before fragment loading, so no
	// fragments are needed for these):
	for _, rejected := range []string{"1.2.5", "1.2.5-fork.1", "1.2.5-fork.1-rc.1"} {
		if err := runPrepare(options{root: dir, version: rejected, date: "2026-12-02"}); err == nil {
			t.Errorf("expected preparing %s after 1.2.5-fork.1 to fail", rejected)
		}
	}
}

func TestPrepareRejectsStaleBase(t *testing.T) {
	dir := setupRepo(t)
	writeForkMD(t, dir, "1.2.4") // stale: the target base is 1.2.5

	err := runPrepare(options{root: dir, version: "1.2.5-fork.1", date: "2026-12-01"})
	if err == nil {
		t.Fatal("expected base mismatch to fail")
	}
	if !strings.Contains(err.Error(), "1.2.5") || !strings.Contains(err.Error(), "1.2.4") {
		t.Errorf("error should name both bases, got: %v", err)
	}
}

func TestCheckIgnoresForkMD(t *testing.T) {
	dir := setupRepo(t)
	writeForkMD(t, dir, "9.9.9") // stale base must not affect --check

	if err := runCheck(dir); err != nil {
		t.Fatalf("runCheck must not compare against FORK.md, got: %v", err)
	}
}

func TestPrepareSkipsLegacyHeadingsAboveTrackedBase(t *testing.T) {
	dir := setupRepo(t)
	// Pre-scheme fork releases used plain numbers above the upstream base.
	legacy := strings.Replace(sampleChangelog, "## [1.2.4]",
		"## [1.3.1](https://github.com/itemizedapp/itemized/compare/v1.2.4...v1.3.1) (2026-12-30)\n\n- pre-scheme fork release on a plain number\n\n## [1.2.4]", 1)
	legacy = strings.Replace(legacy, "compare/v1.2.4...HEAD", "compare/v1.3.1...HEAD", 1)
	mustWrite(t, filepath.Join(dir, "CHANGELOG.md"), legacy)
	writeForkMD(t, dir, "1.2.4")
	mustWrite(t, filepath.Join(dir, "changelog.d", "Changed", "x.md"), "- change\n")

	// Legacy 1.3.1 sits above the tracked base 1.2.4 and must not block -fork.1.
	if err := runPrepare(options{root: dir, version: "1.2.4-fork.1", date: "2026-12-31"}); err != nil {
		t.Fatalf("runPrepare 1.2.4-fork.1 with legacy headings above the base failed: %v", err)
	}
	cl := mustRead(t, filepath.Join(dir, "CHANGELOG.md"))
	if !strings.Contains(cl, "[1.2.4-fork.1]: https://github.com/itemizedapp/itemized/compare/v1.2.4...v1.2.4-fork.1") {
		t.Errorf("compare link should use the previous release on the tracked base, got:\n%s", cl)
	}

	// Monotonicity still applies within the base line (checked before fragments load).
	for _, rejected := range []string{"1.2.4", "1.2.4-fork.1"} {
		if err := runPrepare(options{root: dir, version: rejected, date: "2027-01-01"}); err == nil {
			t.Errorf("expected preparing %s after 1.2.4-fork.1 to fail", rejected)
		}
	}
}
