# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-24

### Added

- Theme layer (`ink/theme`) with dual-polarity `LightPaper` / `DarkCarbon` token presets, three-tier overlay-only elevation (`SM`, `MD`, `LG`), `WithAlpha`, and WCAG AA `ContrastRatio` helpers.
- Visual effects primitives (`ink/vfx`) built on a shared shader core around two families: Halftone (lattice, fused, and stochastic stipple) and Bayer Dither, covering `Image`, `Texture`, `Gradient`, `Shadow`, and `Filter`.
- Action components (`ink/actions`): `Button`, `IconButton`, `ToggleButton`, and shared-outline `ButtonGroup`.
- Form components (`ink/forms`): `Input`, `Checkbox`, `Switch`, `Slider`, `Select`, `RadioGroup`, `Textarea`, `NumberField`, `CheckboxGroup`, and `Combobox`, with unified Form Frame metadata (`Label`, `Description`, `Error`, `Disabled`, `Warning`).
- Data components (`ink/data`): `Surface`, `Card`, `Badge`, `Progress`, `DisplayBanner`, `Divider`, `Accordion`, `Avatar` (DiceBear and initials), `EmptyState`, `ListBox`, `Table` (sortable, keyed selection), and removable `TagGroup`.
- Navigation components (`ink/navigation`): `Tabs` and `Segmented`.
- Overlay components (`ink/overlay`): `Modal`, `Drawer`, `TooltipCard`, `Popover`, and `Menu` with single-pass Floating Surface shadows.
- Feedback components (`ink/feedback`): `Alert`, `Toast`, `Spinner` (Ring, Dots, Ticks), and halftone `Skeleton` with pattern DSL and animation modes.
- Generated Lucide icon package (`ink/lucide`) built from `lucide-static` with `go generate ./ink/lucide` and lazy `sync.Once` parsing.
- Interactive Storybook (`cmd/storybook`) with the Overview landing view, synchronized Design System specification, 40 Story Modules, EN/ZH UI switching, theme toggle, sidebar search, and live Usage/Examples panels.
- GitHub Pages deployment with a post-build packager (`cmd/pages-pack`) publishing the web Storybook alongside same-origin Markdown docs and `llms.txt`.
- Tag-driven release workflow with SemVer and Go module path validation, `go vet` / `go test` gates, and GitHub Release publishing, plus build-time Storybook version injection via `MYGO_LDFLAGS`.
- Project documentation: English and Chinese READMEs, `DESIGN.md`, `CONTRIBUTING.md`, `CODING_STANDARDS.md`, `GLOSSARY.md`, ADR-0001 through ADR-0004, and the MIT license.
- Automated guardrail tests covering palette token discipline, WCAG AA contrast, overlay shadow draw order, rect-local shader coordinates, CJK string hygiene, and shader compilation.

[Unreleased]: https://github.com/iamyoki/mygo-ink-ui/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/iamyoki/mygo-ink-ui/releases/tag/v0.1.0
