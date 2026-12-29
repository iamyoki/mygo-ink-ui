package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeChangelog(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write changelog: %v", err)
	}
	return path
}

func TestRunPrintsMatchingVersionSection(t *testing.T) {
	path := writeChangelog(t, `# Changelog

## [Unreleased]

## [0.2.0] - 2026-12-28

### Added
- Something new.

## [0.1.0] - 2026-12-24

### Added
- Initial release.
`)

	var out bytes.Buffer
	if err := run([]string{"-tag", "v0.1.0", "-file", path}, &out); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}
	want := "### Added\n- Initial release.\n"
	if got := out.String(); got != want {
		t.Fatalf("release body mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestRunExcludesTrailingLinkReferenceDefinitions(t *testing.T) {
	path := writeChangelog(t, `# Changelog

## [Unreleased]

## [0.1.0] - 2026-12-24

### Added
- Initial release.

[Unreleased]: https://github.com/iamyoki/mygo-ink-ui/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/iamyoki/mygo-ink-ui/releases/tag/v0.1.0
`)

	var out bytes.Buffer
	if err := run([]string{"-tag", "v0.1.0", "-file", path}, &out); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}
	want := "### Added\n- Initial release.\n"
	if got := out.String(); got != want {
		t.Fatalf("release body should stop at link reference definitions:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestRunFailsOnMissingOrMalformedVersionHeading(t *testing.T) {
	cases := []struct {
		name        string
		changelog   string
		wantErrPart string
	}{
		{
			name:        "missing section",
			changelog:   "# Changelog\n\n## [Unreleased]\n",
			wantErrPart: "no '## [0.1.0] - YYYY-MM-DD' section",
		},
		{
			name:        "impossible calendar date",
			changelog:   "# Changelog\n\n## [0.1.0] - 2026-13-40\n\n### Added\n- Initial release.\n",
			wantErrPart: "invalid date",
		},
		{
			name:        "heading without date",
			changelog:   "# Changelog\n\n## [0.1.0]\n\n### Added\n- Initial release.\n",
			wantErrPart: "missing date",
		},
		{
			name:        "heading with non-date text",
			changelog:   "# Changelog\n\n## [0.1.0] - unreleased\n\n### Added\n- Initial release.\n",
			wantErrPart: "invalid date",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeChangelog(t, tc.changelog)
			var out bytes.Buffer
			err := run([]string{"-tag", "v0.1.0", "-file", path}, &out)
			if err == nil {
				t.Fatalf("expected error, got nil (stdout=%q)", out.String())
			}
			if !strings.Contains(err.Error(), tc.wantErrPart) {
				t.Fatalf("error = %q, want it to contain %q", err.Error(), tc.wantErrPart)
			}
		})
	}
}

func TestRunCheckModePrintsNothingAndStillValidates(t *testing.T) {
	valid := writeChangelog(t, "# Changelog\n\n## [0.1.0] - 2026-12-24\n\n### Added\n- Initial release.\n")
	var out bytes.Buffer
	if err := run([]string{"-tag", "v0.1.0", "-file", valid, "-check"}, &out); err != nil {
		t.Fatalf("run(-check) unexpected error: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("run(-check) should print nothing, got %q", out.String())
	}

	invalid := writeChangelog(t, "# Changelog\n\n## [Unreleased]\n")
	var invalidOut bytes.Buffer
	if err := run([]string{"-tag", "v0.1.0", "-file", invalid, "-check"}, &invalidOut); err == nil {
		t.Fatal("run(-check) expected error for missing section, got nil")
	}
	if invalidOut.Len() != 0 {
		t.Fatalf("run(-check) on invalid input should print nothing, got %q", invalidOut.String())
	}
}

func TestRunSupportsPrereleaseTags(t *testing.T) {
	path := writeChangelog(t, `# Changelog

## [Unreleased]

## [0.2.0-beta.1] - 2026-12-28

### Added
- Preview feature.
`)

	var out bytes.Buffer
	if err := run([]string{"-tag", "v0.2.0-beta.1", "-file", path}, &out); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}
	want := "### Added\n- Preview feature.\n"
	if got := out.String(); got != want {
		t.Fatalf("prerelease body mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestRunAcceptsTagWithoutLeadingV(t *testing.T) {
	path := writeChangelog(t, "# Changelog\n\n## [0.1.0] - 2026-12-24\n\n### Added\n- Initial release.\n")

	var out bytes.Buffer
	if err := run([]string{"-tag", "0.1.0", "-file", path}, &out); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}
	want := "### Added\n- Initial release.\n"
	if got := out.String(); got != want {
		t.Fatalf("body mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestRunRejectsMismatchedPrereleaseHeading(t *testing.T) {
	path := writeChangelog(t, "# Changelog\n\n## [0.2.0-rc.1] - 2026-12-28\n\n### Added\n- Preview feature.\n")

	var out bytes.Buffer
	err := run([]string{"-tag", "v0.2.0", "-file", path}, &out)
	if err == nil {
		t.Fatal("expected error when only a prerelease heading exists, got nil")
	}
	if !strings.Contains(err.Error(), "no '## [0.2.0] - YYYY-MM-DD' section") {
		t.Fatalf("error = %q, want missing-section message", err.Error())
	}
}

func TestRunRejectsTrailingTextAfterDate(t *testing.T) {
	path := writeChangelog(t, "# Changelog\n\n## [0.1.0] - 2026-12-24 extra\n\n### Added\n- Initial release.\n")

	var out bytes.Buffer
	err := run([]string{"-tag", "v0.1.0", "-file", path}, &out)
	if err == nil {
		t.Fatal("expected error for trailing text after date, got nil")
	}
	if !strings.Contains(err.Error(), "invalid date") {
		t.Fatalf("error = %q, want invalid-date message", err.Error())
	}
}

func TestRunKeepsLinkReferenceLikeLineInsideSection(t *testing.T) {
	path := writeChangelog(t, `# Changelog

## [0.1.0] - 2026-12-24

### Added
- Added a feature ([spec]).
- Added another feature.

[spec]: https://example.com/spec

- Still part of the section.

[Unreleased]: https://github.com/iamyoki/mygo-ink-ui/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/iamyoki/mygo-ink-ui/releases/tag/v0.1.0
`)

	var out bytes.Buffer
	if err := run([]string{"-tag", "v0.1.0", "-file", path}, &out); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}
	want := "### Added\n- Added a feature ([spec]).\n- Added another feature.\n\n[spec]: https://example.com/spec\n\n- Still part of the section.\n"
	if got := out.String(); got != want {
		t.Fatalf("body mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}
