# mygo-ink-ui

English | [简体中文](README.zh-CN.md)

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/ui)

A pure Go desktop UI component library for **[MyGo (`mygo.run`)](https://mygo.run) Native UI**, built with a **Sharp Print Brutalism × Restrained E-Ink** visual language: strictly `0px` die-cut corners, `1.5px` default ink borders and pixel grid, flat paper-stack hierarchy, subtle paper grain, and three-tier overlay-only vertical IGN bloom shadows across **LightPaper** and **DarkCarbon** polarities.

> [!TIP]
> Explore all **40 interactive Story Modules**, the live Bento **Overview**, and the synced **Design System** specification in the browser: **[mygo-ink Storybook (GitHub Pages)](https://iamyoki.github.io/mygo-ink-ui/)**
>
> For AI agents and HTML-only readers, the published site also serves same-origin Markdown docs ([`README.md`](https://iamyoki.github.io/mygo-ink-ui/README.md), [`README.zh-CN.md`](https://iamyoki.github.io/mygo-ink-ui/README.zh-CN.md), [`DESIGN.md`](https://iamyoki.github.io/mygo-ink-ui/DESIGN.md)) and [`llms.txt`](https://iamyoki.github.io/mygo-ink-ui/llms.txt).

[![mygo-ink Storybook Overview (LightPaper)](docs/screenshots/overview-light.png)](https://iamyoki.github.io/mygo-ink-ui/)

| DarkCarbon Polarity | VFX Image — Halftone & Bayer Dither |
| :---: | :---: |
| [![mygo-ink Storybook Overview (DarkCarbon)](docs/screenshots/overview-dark.png)](https://iamyoki.github.io/mygo-ink-ui/) | [![vfx.Image Halftone and Bayer Dither showcase](docs/screenshots/vfx-image.png)](https://iamyoki.github.io/mygo-ink-ui/#/components/vfx-image) |

## Highlights

- **Pure Go GPU rendering** — Zero WebView, HTML, or CSS dependencies. Halftones, ordered Bayer dithering, Risograph washes, gradients, shadows, and paper grain render through `ink/vfx` shaders and seamless cached textures.
- **Props + native `ui.Element` API** — Every component accepts an optional trailing `props ...XxxProps` and returns a native `ui.Element` directly (no builder chains or `.Render()`).
- **Native MyGo `*Base` primitives & Lucide icons** — Form and overlay components build on MyGo `v0.10.0` native `*Base` controls. Icons come from `ink/lucide` (`//go:generate` with lazy `sync.Once` parsing) as `*ui.SVG`.
- **Locale-agnostic by design** — Zero embedded i18n catalog or runtime locale dependency (see [ADR-0004](docs/adr/0004-locale-agnostic-components.md)). Every optional fallback string is configurable via explicit props with concise English defaults.
- **Automated guardrails** — `go test ./...` enforces zero hardcoded palette colors outside `ink/theme`, WCAG AA contrast ratios, single-pass overlay shadow draw order, rect-local shader coordinates, zero CJK literals in non-test `ink/` source, and shader compilation.

## Requirements

Verified against `go.mod`:

- **Go** `1.27.4`
- **MyGo** `github.com/egoist/mygo v0.10.0`

## Installation

```bash
go get github.com/iamyoki/mygo-ink-ui
```

## Quick Start

Save the snippet below as `main.go` in a Go module and run `go run .`:

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
)

func main() {
	t := theme.LightPaper() // Switch to dark mode: theme.DarkCarbon()

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Hello mygo-ink",
			Width:  960,
			Height: 640,
			Content: ui.View(func(c *ui.Context) {
				theme.Apply(c, t)
				data.Surface(c, func() {
					data.Card(c, func() {
						ui.Text(c, "Welcome to mygo-ink-ui").
							Font(t.Typography.Serif).
							FontSize(t.Typography.DisplaySize).
							Bold()
						actions.Button(c, "Get Started", actions.ButtonProps{
							Variant: actions.Primary,
							Icon:    lucide.ArrowRight(),
						})
					}, data.CardProps{
						Variant:    data.CardFlat,
						IndexLabel: "DOC-01",
					})
				}).Fill().Padding(24)
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Packages & Components

All 9 packages under `ink/` ship together, with **40 interactive Story Modules** across 7 component categories in `cmd/storybook`:

| Package | Components / Key APIs | Story Modules | Notes |
| --- | --- | --- | --- |
| `ink/theme` | `Tokens`, `Palette`, `Typography`, `Metrics`, `Motion`, `Elevation`, `LightPaper`, `DarkCarbon`, `FromUI`, `Resolve`, `Apply`, `Scoped`, `WithAlpha`, `ContrastRatio` | — | Dual-polarity tokens, 3-tier overlay-only elevation (`SM`, `MD`, `LG`), WCAG AA contrast helper |
| `ink/lucide` | `*ui.SVG` icon functions (`Sun`, `Moon`, `Search`, `Check`, `ArrowRight`, ...) | — | Generated from `lucide-static` via `go generate ./ink/lucide` |
| `ink/actions` | `Button`, `IconButton`, `ToggleButton`, `ButtonGroup` | 3 | `Primary`, `Secondary`, `Ghost`, `Danger`, `Link` variants; shared-outline `ButtonGroup` |
| `ink/forms` | `Input`, `Checkbox`, `Switch`, `Slider`, `Select`, `RadioGroup`, `Textarea`, `NumberField`, `CheckboxGroup`, `Combobox` | 10 | Unified Form Frame (`Label`, `Description`, `Error`, `Disabled`, `Warning`), plus dedicated Form Frame story |
| `ink/data` | `Surface`, `Card`, `Badge`, `Progress`, `DisplayBanner`, `Divider`, `Accordion`, `Avatar`, `EmptyState`, `ListBox`, `Table`, `TagGroup` | 11 | Root paper canvas (`Surface`, no standalone story), cards, stamps, vertical Bayer scan progress, sortable keyed table, DiceBear/initials avatar |
| `ink/navigation` | `Tabs`, `Segmented` | 2 | Index-card tabs and segmented switches |
| `ink/overlay` | `Modal`, `Drawer`, `TooltipCard`, `Popover`, `Menu` | 5 | Floating overlays using `ElevationSM` / `ElevationLG` and single-pass shadow painting |
| `ink/feedback` | `Alert`, `Toast`, `Spinner`, `Skeleton` | 4 | Inline alerts, floating toasts (`ElevationMD`), geometric spinners, halftone skeleton pattern DSL |
| `ink/vfx` | `Image`, `Texture`, `Gradient`, `Shadow`, `Filter`, `DrawHalftone`, `DrawFusedHalftone`, `DrawRisographWash`, `DrawDotField`, `DrawRadialGlowAt`, `DrawPaperGrain`, `DrawGradient`, `DrawGradientAt`, `DrawScanProgress`, `DrawShadow`, `DrawStylizedImage`, `DrawReveal`, `NewFilterEffect` | 5 | Token-agnostic shader primitives built around two families: **Halftone** (lattice, fused, stipple) and **Bayer Dither** |

### Complete Story Module Index (40)

- **ACTIONS (`ink/actions`, 3):** `Button`, `IconButton & Toggle`, `ButtonGroup`
- **FORMS (`ink/forms`, 10):** `Input`, `Checkbox & Switch`, `Slider`, `Select`, `RadioGroup`, `Textarea`, `NumberField`, `CheckboxGroup`, `Combobox`, `Form Frame`
- **DATA (`ink/data`, 11):** `Card`, `Badge & Stamp`, `Progress & Scan`, `DisplayBanner`, `Divider`, `Accordion`, `Avatar`, `EmptyState`, `ListBox`, `Table`, `TagGroup`
- **NAVIGATION (`ink/navigation`, 2):** `Tabs`, `Segmented`
- **OVERLAY (`ink/overlay`, 5):** `Modal`, `Drawer`, `Tooltip`, `Popover`, `Menu`
- **FEEDBACK (`ink/feedback`, 4):** `Alert`, `Toast`, `Spinner`, `Skeleton`
- **VFX (`ink/vfx`, 5):** `Image`, `Texture`, `Gradient`, `Shadow`, `Filter`

## Locale-Agnostic Components

`ink/*` packages carry **no embedded i18n catalog** and **no runtime locale dependency** ([ADR-0004](docs/adr/0004-locale-agnostic-components.md)):

- Optional visible fallback strings are configured explicitly through props and default to concise English when omitted (`Select` `Placeholder`, `Combobox` `EmptyText` / `Empty`, `ListBox` `EmptyText` / `Empty`, `Table` `Empty`).
- Hidden accessibility labels remain English.
- Theme presets use neutral identifiers (`LightPaper` and `DarkCarbon`).
- `TestNoHardcodedCJKStrings` in `ink/guardrail_test.go` enforces zero hardcoded CJK string literals in non-test `ink/` source.

> [!NOTE]
> Localization belongs in your application layer. Pass translated copy via component props using MyGo's `SetLanguages` / `SetLocale` (as `cmd/storybook` does for EN/ZH) or any i18n library you prefer.

## Theme Switching

`ink/theme` provides two calibrated polarity presets:

| Preset | `Background` / `Surface` | `Accent` | `Border` | Default Paper Grain |
| --- | --- | --- | --- | --- |
| `theme.LightPaper()` | `#ECEBE7` / `#F9F9F6` | `#1E4FE0` | `#1A1C20` | `0.068` (`6.8%`) |
| `theme.DarkCarbon()` | `#161616` / `#202020` | `#3465F2` | `#090909` | `0.042` (`4.2%`) |

Apply a preset at the root of your view, scope it to a subtree, or customize grain and motion settings:

```go
// Choose polarity
t := theme.LightPaper()
if isDark {
	t = theme.DarkCarbon()
}

// Optional adjustments (WithGrainOpacity clamps to [0, 0.12])
t = t.WithGrainOpacity(0.05).WithInstantMotion(true)

// Apply to the active window context (components read it via theme.FromUI)
theme.Apply(c, t)

// Or apply only to a subtree
theme.Scoped(c, t, func() {
	// child elements using theme.FromUI(c) inherit t
})
```

You can also pass `Tokens: &t` on any component's `XxxProps` to preserve custom `GrainOpacity` or `Motion` overrides explicitly.

## Local Development & Storybook

`cmd/storybook` is the single interactive catalog and design specification app (`mygo.json` default entrypoint). It opens on **Overview**, pins **Design System** above all 40 **Story Modules**, provides inline sidebar search (`Ctrl/Cmd+K` or `/`), and switches between English/Chinese and Light/Dark from the top-right utility cluster.

```bash
# Run Storybook desktop app
go run ./cmd/storybook

# Or run with hot reload via MyGo CLI
mygo dev

# Run static checks, unit tests, WCAG AA contrast, shader compilation, and guardrails
go vet ./...
go test ./...

# Build the static WebAssembly site and package same-origin docs + llms.txt
go install github.com/egoist/mygo/cmd/mygo@v0.10.0
mygo build -platform web -o dist
go run ./cmd/pages-pack -web-dir dist/web -repo-dir . -base-url https://iamyoki.github.io/mygo-ink-ui/

# Regenerate ink/lucide SVG bindings
go generate ./ink/lucide
```

## Documentation

- [Design System (`DESIGN.md`)](DESIGN.md) — Locked v2.0 visual contract (palette, elevation tiers, typography, VFX, refused anti-patterns)
- [Coding Standards (`CODING_STANDARDS.md`)](CODING_STANDARDS.md) — Go / MyGo engineering rules and review split
- [Glossary (`GLOSSARY.md`)](GLOSSARY.md) — Canonical domain vocabulary
- [Architecture Decision Records (`docs/adr/`)](docs/adr/) — Storybook shell layout ([ADR-0002](docs/adr/0002-storybook-usage-examples-layout.md)), locale-agnostic components ([ADR-0004](docs/adr/0004-locale-agnostic-components.md))
