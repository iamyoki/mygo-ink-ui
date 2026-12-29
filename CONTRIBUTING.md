# Contributing to `mygo-ink-ui`

This document covers this repository's (v2.0) directory responsibilities, toolchain commands, snapshot acceptance, and standards entry points.

- Visual tokens, geometry, borders, shadows, typography, and anti-pattern red lines are defined solely in [DESIGN.md](DESIGN.md).
- Go / MyGo engineering standards for code review live in [CODING_STANDARDS.md](CODING_STANDARDS.md).
- Hard mechanical red lines (zero hardcoded color values, overlay shadow draw order, rect-local shader coordinates, deprecated terms and package names) are enforced automatically by `ink/guardrail_test.go` during `go test ./...`.

## Directory responsibilities

| Path | Responsibility |
| --- | --- |
| `ink/theme` | The only package allowed to define hex color values; provides `Tokens`, `WithAlpha`, and WCAG AA contrast assertions |
| `ink/vfx` | Dual-family visual effect primitives organized by mechanism (`Texture` / `Shadow` / `Gradient` / `Image` / `Filter`) |
| `ink/lucide` | `//go:generate`-generated `*ui.SVG` icon package (lazy parsing with `sync.Once`) |
| `ink/actions` / `forms` / `data` / `navigation` / `overlay` / `feedback` | Semantic component subpackages (Props API, returning native `ui.Element`) |
| `cmd/storybook` | Per-component interactive catalog and Design System specification view (default entry in `mygo.json`) |
| `cmd/gen-lucide` | Code generator for `ink/lucide` |
| `cmd/release-notes` | Validates the `CHANGELOG.md` section for a release tag and prints it as the GitHub Release body (see [docs/RELEASING.md](docs/RELEASING.md)) |

## Environment and common commands

Depends on `github.com/egoist/mygo v0.10.0` and requires Go `>= 1.27.3`. If the system's default Go version is older, prepend a cached Go 1.27.4 toolchain to `PATH`:

```powershell
$env:PATH="C:\Users\Yoki\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.27.4.windows-amd64\bin;$env:PATH"
```

```powershell
# Static analysis + all unit tests (including WCAG AA contrast, shader compilation, guardrails, and interaction tests)
go vet ./...
go test ./...

# Launch the Storybook hot-reload window (the sidebar top includes the Design System specification view)
mygo dev

# Regenerate the ink/lucide icon package
go generate ./ink/lucide
```

## Visual acceptance workflow (`ui.NewTester`)

Because `impeccable detect` targets Web DOM only, native MyGo components use `ui.NewTester` headless snapshots and the Native Inspector for acceptance:

```powershell
# Export snapshots for the entire Storybook (including Design System)
$env:INK_SNAPSHOT_DIR = ".\snapshots"
go test -v ./cmd/storybook

# Export snapshots for specific stories only (comma-separated slugs, including design-system)
$env:INK_SNAPSHOT_DIR = ".\snapshots"
$env:INK_SNAPSHOT_STORY = "select,menu"
go test -v ./cmd/storybook
```

- Open the Native UI Inspector during development with `F12` / `Ctrl+Shift+I` (`Ctrl+Shift+C` to pick an element).
- For visual review and troubleshooting, pair `/impeccable audit` (source-level native audit) with `/impeccable critique` (snapshot-based design review).

## Submission workflow

After adding or modifying a component:
1. Update [DESIGN.md](DESIGN.md) if the visual contract changes, and update `cmd/storybook`.
2. Add interactive unit tests (`*_test.go`) in the corresponding subpackage (overlays must cover open state and hit testing).
3. Confirm `go vet ./...` and `go test ./...` are green.
4. For any user-visible change, update `CHANGELOG.md` under `[Unreleased]`.

Release process and changelog conventions: see [docs/RELEASING.md](docs/RELEASING.md).
