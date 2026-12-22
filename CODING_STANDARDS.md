# Coding Standards

Engineering review standards for `mygo-ink-ui`. Read during `/code-review` alongside [DESIGN.md](DESIGN.md).

## Source of Truth & Review Split

- **Visual contract:** Colors, corners, borders, elevation tiers, typography, and visual anti-patterns live solely in [DESIGN.md](DESIGN.md). Do not duplicate token tables or component catalogs here.
- **Automated checks (skip during review):** `go vet ./...`, `go test ./...`, and `ink/guardrail_test.go` deterministically enforce hardcoded colors, overlay shadow draw order, rect-local shader coordinates, WCAG AA contrast, shader compilation, and deprecated v1 references.
- **Visual & holistic review:** For new UI components or visual milestones, pair `/code-review` with `/impeccable`:
  - `/impeccable audit` (native source path `audit.native.md`): 5-dimension technical audit (Accessibility, Performance, Appearance & Theming, Platform Conformance, Adaptivity) with P0–P3 scoring.
  - `/impeccable critique` (native path, Assessment A only — skip web-only `impeccable detect`): design-director review against `PRODUCT.md` and `DESIGN.md` using `ui.NewTester` snapshots (`INK_SNAPSHOT_DIR`).
  - `/impeccable harden` / `/impeccable polish`: edge-case hardening and final alignment pass.

## Go / MyGo Engineering Rules

### 1. Component API Shape

- Accept optional trailing `props ...XxxProps` and return native `ui.Element` directly (no Builder chains or trailing `.Render()`).
- Read tokens from `theme.FromUI(c)` by default with an optional `Tokens *theme.Tokens` field on `XxxProps`.
- Accept `*ui.SVG` icons directly from `ink/lucide` (no icon adapter interfaces or wrapper structs).
- Avoid cross-package naming collisions (e.g., `forms.Switch` vs `actions.ToggleButton`).

### 2. Native MyGo `v0.10.0` Primitives First

- Prefer MyGo native `*Base` primitives (`SelectBase`, `RadioBase`, `TextAreaBase`, `AccordionBase`, `SegmentedBase`, `PopoverBase`, `MenuBase`), `ui/editor`, and `ui.Icon` over hand-rolled equivalents.
- Never combine `Role(ui.RoleOption)` with `Selected(true)` on custom-styled option buttons (triggers MyGo's default blue selection bar over custom ink styling).

### 3. State Lifetime & Rendering Hygiene

- Persist per-instance state across frames via `ui.Local` (never bare Go variables in view functions).
- Never retain `ui.Element` across passes; keep `ui.Handle` when cross-pass access is needed.
- Apply tactile press-down with `.Translate(0, dy)` on the whole element so child text moves with chrome.
- Use single-edge `BorderWidth(...)` rather than `ui.Divider()` or half-pixel `p.Line` for structural zone dividers (avoids subpixel shimmer during scroll).
- Reserve `vfx.Filter` (offscreen FBO pass) for targeted hero frames or root polarity filters — never wrap high-count list rows or compact buttons.
- Generate bundled SVG assets via `//go:generate` with lazy `sync.Once` parsing per icon so unused icons remain dead-code-eliminable.

### 4. Interaction & Composition Discipline

- Form controls handle `Disabled`, `Warning`, and `Error` states cleanly.
- Focus changes border color only (constant border width, no outer ring or shadow jitter).
- Buttons share uniform `FontWeight(500)`, call `.SingleLine()`, use `Translate(0, 0)` at rest, and apply icon `Gap` only when an icon is actually rendered.
- Showcase/storybook blocks compose `ink/*` components (e.g., `data.Card`) instead of duplicating container chrome.
- Separate compact panel rows with spacing and subtle surface tint rather than row-by-row horizontal dividers.

### 5. Interactive Test Discipline

- Every `ink/*` package ships `ui.NewTester` unit tests.
- Overlay, dropdown, popover, and menu tests click open and verify **open-state** rendering and `ZIndex` hit-testing.
- Pointer-drag controls (e.g., `Slider`) test drag tracking behavior.
- Animated controls (e.g., scanning `Progress`) advance frames to verify state/motion updates.
