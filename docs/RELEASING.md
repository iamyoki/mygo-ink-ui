# Releasing

This document is the single source of truth for the release loop and for writing `CHANGELOG.md` entries. It applies to maintainers and to agents preparing pull requests.

## Release loop

1. **While working on a PR**, add an entry under `## [Unreleased]` in `CHANGELOG.md` for every user-visible change. PRs that change nothing user-facing leave the section untouched.
2. **Prepare the release commit**:
   - Move the entries for this release from under `## [Unreleased]` into a new version section: `## [X.Y.Z] - YYYY-MM-DD` (today's date, UTC). Keep the standard category headings (`Added`, `Changed`, etc.) and put newer versions above older ones.
   - Leave a fresh, empty `## [Unreleased]` section at the top.
   - Update the link reference definitions at the bottom of `CHANGELOG.md`: point `[Unreleased]` at `compare/vX.Y.Z...HEAD` and add the new version's compare or release link.
   - Commit the release preparation.
3. **Tag and push**: create the annotated tag `vX.Y.Z` on the release commit and push it:
   ```bash
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```
4. **The Release workflow takes over** on the pushed `v*` tag:
   - Validates the tag is SemVer (`vX.Y.Z` or `vX.Y.Z-prerelease`) and, for major version 2 and above, that the Go module path ends with `/vN`.
   - Runs `go vet ./...` and `go test ./...`.
   - Validates that `CHANGELOG.md` contains a matching `## [<version>] - YYYY-MM-DD` heading for the tag (see [Release body rules](#release-body-rules)) and fails before publishing if not.
   - Publishes a GitHub Release whose body is the matching changelog section. Tags containing a hyphen (for example `v0.2.0-beta.1`) are marked as prereleases.

## Changelog writing conventions

- **Hand-written only.** There is no changelog generation tooling: entries are written by the author (or an agent helping the author), not generated from commits, PR labels, or commit-message parsing.
- **Only user-visible changes.** Include new components or public APIs, behavior changes, and fixes that users can observe. Exclude internal refactors, CI or tooling tweaks, test-only changes, and documentation proofreading unless they change what users consume.
- **One bullet per change.** Write a single sentence in the past tense and sentence case, starting with a verb such as `Added`, `Changed`, `Fixed`, `Deprecated`, `Removed`, or `Security`. Reference the PR or issue number in the same bullet when useful.
- **Keep entries concrete.** Name the component, API, or behavior that changed and what users can do with it. Avoid vague phrasing like "various improvements".

### Categorization rules

Use the standard Keep a Changelog categories under each version section, in this order, and omit categories with no entries:

- `### Added`: new components, packages, public APIs, props, visual capabilities, or other features users can now use.
- `### Changed`: changes to existing behavior, APIs, defaults, or visuals. Breaking changes also belong here while the project is pre-1.0, and in `Changed` after 1.0.
- `### Deprecated`: functionality that still works but is scheduled for removal.
- `### Removed`: features, components, or APIs that were taken out.
- `### Fixed`: corrections to broken behavior.
- `### Security`: vulnerability fixes or security-related hardening that users should know about.

### Entry examples

```markdown
### Added

- Added `Table` multi-row keyed selection and row activation (#13)
- Added `Combobox` filtering and compact `EmptyState` feedback (#11)

### Fixed

- Fixed dark halftone ink contrast on `Surface` backgrounds (#8)

### Changed

- Changed `Spinner` to hold a static frame under reduced motion
```

## Versioning policy

- This project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
- Before `1.0.0`, breaking changes bump the minor version (`0.x.0`), and fixes or additions bump the patch version (`0.x.y`).
- From `1.0.0` onward, breaking changes bump the major version, additions bump the minor version, and fixes bump the patch version.
- Prerelease tags carry a hyphenated suffix (`v0.2.0-beta.1`, `v1.0.0-rc.2`) and are published as GitHub prereleases.

## Release body rules

- The version heading in `CHANGELOG.md` must be exactly `## [<version>] - YYYY-MM-DD`, where `<version>` is the tag with its leading `v` stripped (`v0.1.0` → `0.1.0`, `v0.2.0-beta.1` → `0.2.0-beta.1`) and the date is a valid calendar date in `YYYY-MM-DD` format.
- The GitHub Release body is the Markdown content between that version heading and the next `## ` heading, excluding the heading itself, with the trailing link reference definitions and surrounding blank lines trimmed. Nothing is appended to it.
- The Release workflow validates and extracts the body with `cmd/release-notes`:
  ```bash
  # validate only (used by the verify job)
  go run ./cmd/release-notes -check -tag v0.1.0 -file CHANGELOG.md

  # print the release body (used by the publish job)
  go run ./cmd/release-notes -tag v0.1.0 -file CHANGELOG.md
  ```
- If the heading for the tag is missing, has no date, or has an invalid date, validation fails and no GitHub Release is created.

## Common mistakes

- **Missing version heading**: the tag was pushed without a matching `## [<version>] - YYYY-MM-DD` section. Add the section, re-run the release commit, and move the tag.
- **Mismatched tag and heading version**: `v0.2.0` needs `## [0.2.0]`, not `## [0.2.0-rc.1]` or `## [0.2]`. The leading `v` is not part of the heading version.
- **Malformed date**: dates must be real calendar dates in `YYYY-MM-DD` form. `## [0.2.0] - 2026-13-40`, `## [0.2.0] - unreleased`, or a heading without a date all fail validation.
- **Entries left under `[Unreleased]`**: when cutting a release, move every entry destined for that release out of `[Unreleased]`; anything left there will not appear in the GitHub Release notes.
- **Editing an already-published release body**: the workflow only runs on a newly pushed tag. To fix a published release, edit the GitHub Release body manually or publish a new patch release.
