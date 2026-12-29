# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.1] - 2026-12-30

### Added

- Added `CHANGELOG.md` following Keep a Changelog conventions and documented the release loop in `docs/RELEASING.md`

### Changed

- Changed GitHub Release notes to publish the matching `CHANGELOG.md` section, failing validation when the section is missing or malformed

## [0.1.0] - 2026-12-24

### Added

- Added the `ink/theme` token layer with dual-polarity `LightPaper` / `DarkCarbon` presets, three-tier overlay-only elevation (`SM`, `MD`, `LG`), `WithAlpha`, and WCAG AA `ContrastRatio` helpers.
- Added `ink/vfx` visual effect primitives on a shared shader core around two families — Halftone (lattice, fused, and stochastic stipple) and Bayer Dither — covering `Image`, `Texture`, `Gradient`, `Shadow`, and `Filter`.
- Added action components in `ink/actions`: `Button`, `IconButton`, `ToggleButton`, and shared-outline `ButtonGroup`.
- Added form components in `ink/forms`: `Input`, `Checkbox`, `Switch`, `Slider`, `Select`, `RadioGroup`, `Textarea`, `NumberField`, `CheckboxGroup`, and `Combobox`, with unified Form Frame metadata (`Label`, `Description`, `Error`, `Disabled`, `Warning`).
- Added data components in `ink/data`: `Surface`, `Card`, `Badge`, `Progress`, `DisplayBanner`, `Divider`, `Accordion`, `Avatar` (DiceBear and initials), `EmptyState`, `ListBox`, `Table` (sortable, keyed selection), and removable `TagGroup`.
- Added navigation components in `ink/navigation`: `Tabs` and `Segmented`.
- Added overlay components in `ink/overlay`: `Modal`, `Drawer`, `TooltipCard`, `Popover`, and `Menu` with single-pass Floating Surface shadows.
- Added feedback components in `ink/feedback`: `Alert`, `Toast`, `Spinner` (Ring, Dots, Ticks), and halftone `Skeleton` with pattern DSL and animation modes.
- Added the generated Lucide icon package `ink/lucide`, built from `lucide-static` via `go generate ./ink/lucide` with lazy `sync.Once` parsing.
- Added the interactive Storybook (`cmd/storybook`) with the Overview landing view, synchronized Design System specification, 40 Story Modules, EN/ZH UI switching, theme toggle, sidebar search, and live Usage/Examples panels.
- Added GitHub Pages deployment with the `cmd/pages-pack` post-build packager, publishing the web Storybook alongside same-origin Markdown docs and `llms.txt`.
- Added the tag-driven release workflow with SemVer and Go module path validation, `go vet` / `go test` gates, GitHub Release publishing, and build-time Storybook version injection via `MYGO_LDFLAGS`.
- Added English and Chinese READMEs, `DESIGN.md`, `CONTRIBUTING.md`, `CODING_STANDARDS.md`, `GLOSSARY.md`, ADR-0001 through ADR-0004, and the MIT license.
- Added automated guardrail tests covering palette token discipline, WCAG AA contrast, overlay shadow draw order, rect-local shader coordinates, CJK string hygiene, and shader compilation.

[Unreleased]: https://github.com/iamyoki/mygo-ink-ui/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/iamyoki/mygo-ink-ui/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/iamyoki/mygo-ink-ui/releases/tag/v0.1.0
