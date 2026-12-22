# Product

<!-- impeccable:product-schema 1 -->

## Platform

native (MyGo desktop framework, `github.com/egoist/mygo` v0.10.0 — pure Go GPU-accelerated `ui` package, zero WebView)

## Stack

Go (`go 1.27`), MyGo Native UI (`ui`, `ui/shader`, `ui.Canvas`), module path `mygo-ink`.

## Users

Go desktop application developers building productivity and utility software — note apps, RSS readers, document readers, personal knowledge bases (PKM), and small developer utilities — who want an unmistakable tactile visual identity without sacrificing long-session reading comfort.

## Product Purpose

Provide a cohesive, reusable, GPU-rendered native UI component library (`mygo-ink`) with a distinct editorial-print aesthetic (Neubrutalism × E-Ink × Halftone × Paper), accompanied by an interactive desktop Specimen Workbench (`cmd/demo`) to inspect real rendered pixels, tokens, textures, and motion.

## Positioning

Unlike generic flat desktop themes or loud web-only Neubrutalism kits, `mygo-ink` treats the screen as printed warm proof paper under an e-ink frontlight: 90%+ restrained ivory paper and carbon ink, one vermilion spot ink, crisp 45° halftone offset shadows rendered via native Go fragment shaders (`ui/shader`), and an ultra-subtle deterministic paper grain canvas (`2–4%`) that never muddies body prose.

## Operating Context

Cross-platform desktop windows (Windows, macOS, Linux) running for extended reading and focused operational tasks under varying ambient light. Light mode (`Warm Ivory Paper`) is designed for daytime reading; dark mode (`Carbon Mimeograph / Inverted E-Ink`) is designed for low-light reading without harsh pure-black glare.

## Capabilities and Constraints

- Pure Go native UI built on `github.com/egoist/mygo/ui` and `github.com/egoist/mygo/ui/shader` (no HTML/CSS/WebView runtime).
- Must maintain crisp readability for CJK + Latin mixed typography and `tabular-nums` alignment for indices, metrics, and timestamps.
- MVP Phase 1 delivers: token & theme layer (`ink/theme`), shader halftone & cached paper grain engine (`ink/texture`), 8 core components (`Button`, `Card`, `Input`, `Checkbox`/`Toggle`, `Badge` (含 Tag / Inverse / Stamp 变体), `Progress`/`Meter`, `Tabs`, `Divider`), and the interactive Specimen Workbench (`cmd/demo`).
- Undecided / deferred: additional spot-ink presets (Blueprint Cobalt, Acid Chartreuse), advanced data/overlay components (`Table`, `Tree`, `Sidebar`, `Modal`, `Toast`, `Command Palette`), bundled custom `.ttf`/`.otf` font embedding.

## Brand Commitments

- Name: `mygo-ink` (Go package prefix `ink`).
- Binding aesthetic: Neubrutalism × E-Ink screen × Halftone dots × Paper texture.
- Signature ink pairing: Neutral Cotton Paper (`#F9F9F6` on `#ECEBE7`) × Slate-Navy Ink (`#1A1C20`) × single restrained Cobalt Blue (`#1E4FE0`), plus Neutral Charcoal dark mode (`#161616` × `#202020` × darker `#090909` borders/shadows).
- Structure: sharp `0px` die-cut corners everywhere, `1.5–2px` crisp ink borders, 4-tier distance shadows (`sm` solid dark → `md` solid 22% → `lg` deep halftone → `xl` light halftone for modals/drawers/toasts) supporting diagonal or straight-down direction.
- Texture discipline: "textured structure, spotless prose" — fine uniform cotton stipple (`3.5%` default).
- Motion discipline: instant zero-flash e-ink state switches (`Motion.Instant = true` by default) with crisp tactile press-down while held.

## Evidence on Hand

- Environment verified locally: `go1.27.1 windows/amd64`, `mygo 0.10.0`, `github.com/egoist/mygo@v0.10.0` cached in `GOMODCACHE`.
- Demo content in `cmd/demo` (RSS articles, reading progress, sample notes) is authored synthetic specimen data clearly labeled as sample content.

## Product Principles

1. **Long-session reading first:** Tactile print texture elevates chrome and structure, never sits heavily behind body copy.
2. **One world, dual polarity:** Light warm ivory and dark carbon mimeograph share exact semantic contrast discipline and feel like two sides of the same printed edition.
3. **Mechanical honesty:** Interactive controls depress physically into their shadows; state changes are immediate or crisp e-ink snaps, never gelatinous springs.
4. **Native GPU craft:** Halftone screens and paper fibers are computed natively with `ui/shader` and cached `ui.Canvas`/`ui.Bitmap` assets, crisp at any DPI.
5. **Extensible by token:** Spot colors, motion modes, and grain intensity live cleanly inside `theme.Tokens`, ready for future ink presets and app-level theming.

## Accessibility & Inclusion

- Minimum contrast targets: body and muted text ≥4.5:1 against paper surfaces; large text ≥3:1; strong focus rings using vermilion spot ink offset cleanly outside control borders.
- Explicit `InstantMotion` / reduced-motion mode disabling transitions for users sensitive to motion or preferring authentic zero-frame e-ink refreshes.
- Proper ARIA-style MyGo roles (`RoleButton`, `RoleCheckBox`, `RoleSwitch`, `RoleTab`, `RoleTabList`, `RoleSeparator`, `RoleStatus`) and keyboard focusability on custom controls.
