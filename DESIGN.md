# Design System — `mygo-ink` v2.0

> Status: **v2.0 Locked Visual Contract** — Updated after Texture Lab v1–v6 sign-off (`1.5px` global default, flat paper-stack hierarchy, 3-tier overlay-only downward IGN Bloom shadows, vertical dither-beam progress bar, two-effect-family `ink/vfx/` shared shader-core architecture).
> Core semantic packages (`ink/actions`, `ink/data`, `ink/forms`, `ink/navigation`, `ink/overlay`, `ink/feedback`), `ink/vfx`, and `ink/lucide` are migrated to v2.0.

## 1. Visual Identity

**Sharp Print Brutalism × Restrained E-Ink.**
Calm, durable desktop productivity aesthetic inspired by neutral matte paper and precision drafting instruments:
- **Strictly `0px` die-cut corners** everywhere.
- **Crisp ink borders** (slate-navy on light paper; darker-than-ground charcoal on dark surfaces — never glaring white outer borders).
- **Single restrained Cobalt Blue spot accent** by default (monochrome B&W conversion is achieved via root-level `vfx.Filter` desaturation rather than duplicating theme palettes).
- **Uniform Terminology:** Always use **纸纹 / 底纹** (not 粉粒 / 棉质) and **亮色 / 暗色** (not 中性棉纸 / 中性暗色).

## 2. Color Tokens (`ink/theme/tokens.go`)

Every component MUST read exclusively from `theme.Palette` — **zero hardcoded palette colors** outside `ink/theme/tokens.go` (demo specimen assets scoped to `cmd/` are the sole exception).

| Semantic Token | Light · 亮色 | Dark · 暗色 | Role |
| --- | --- | --- | --- |
| `Background` | `#ECEBE7` | `#161616` | Outer window canvas |
| `Surface` | `#F9F9F6` | `#202020` | Primary cards, elevated rows, panels |
| `SurfaceHover` / `SurfacePressed` | `#F0F0EC` / `#E5E5E0` | `#292929` / `#323232` | Interactive surface states |
| `SurfaceSunken` | `#E4E4DF` | `#111111` | Recessed trays, input wells, meter beds |
| `Control` / `Hover` / `Pressed` | `#F9F9F6` / `#F0F0EC` / `#E5E5E0` | `#2E2E2E` / `#383838` / `#434343` | Secondary button face (lifted in dark mode to match primary weight) |
| `ControlRim` | `Transparent` | `#4A4A4A` | `1px` inner edge highlight on dark secondary buttons |
| `Border` | `#1A1C20` | `#090909` | Structural `0px` ink outline (**darker than ground in dark mode**) |
| `BorderSubtle` | `#D4D4CE` | `#383838` | `1px` neutral inner rim on dark cards & quiet outlines |
| `BorderOnInk` | `#F9F9F6` | `#ECECE8` | Legible ink placed on `Border` swatches/fills |
| `Divider` | `#C7C7C0` | `#303030` | Internal rules & dashed perforations |
| `Text` / `TextMuted` | `#17181B` / `#56585E` | `#ECECE8` / `#9B9B96` | Primary prose (>13:1) / secondary metadata (≥6.0:1) |
| `Accent` / `Hover` / `Pressed` | `#1E4FE0` / `#1640BD` / `#103299` | `#3465F2` / `#4B78F5` / `#2452D6` | Single primary spot accent (actions, focus, active tabs, progress) |
| `AccentText` | `#F9FAFC` | `#F9FAFC` | Text on `Accent` (Light `6.2:1`, Dark `4.7:1`) |
| `Stamp` / `StampText` | `#C83E24` / `#FFFFFF` | `#DF5638` / `#141414` | Reserved strictly for proof stamps (`PROOFED`, etc.) |
| `Success` / `SuccessText` | `#1E6E50` / `#F9FAFC` | `#4EB087` / `#141414` | Semantic positive state (AA ≥ 4.5:1) |
| `Warning` / `WarningText` | `#965808` / `#F9FAFC` | `#E3A842` / `#141414` | Semantic caution state (AA ≥ 4.5:1) |
| `Danger` / `Hover` / `Pressed` / `Text` | `#BE2A2A` / `#A52323` / `#8D1C1C` / `#F9FAFC` | `#E65C5C` / `#EB7373` / `#CF4848` / `#141414` | Destructive actions & error state (AA ≥ 4.5:1) |
| `Selection` | `#1E4FE0` @ `16%` | `#3465F2` @ `28%` | Text selection highlight |
| `Inverse` / `InverseText` | `#17181B` / `#F9F9F6` | `#ECECE8` / `#161616` | High-contrast chips, active ghost toggle |
| `HalftoneInk` | `#1A1C20` @ `30%` | `#ECECE8` @ `30%` | Header fade bands, ghost hover washes (`30%` light ink on dark surfaces) |
| `Scrim` | `#17181B` @ `36%` | `#000000` @ `58%` | Modal / Drawer translucent backdrop scrim |
| `ShadowSM` / `ShadowLG` | `#1A1C20` @ `42%` / `48%` | `#000000` @ `68%` / `72%` | Overlay-only IGN Bloom shadow core inks |

## 3. Geometry, Flatness & 3-Tier Overlay-Only Elevation

- **Corner Radius:** Strictly **`0px`** everywhere (`RadiusSm = RadiusMd = RadiusLg = 0`), except the opt-in `AvatarCircle` shape.
- **Spacing Grid:** `4px` base unit (`t.Space(n)`) for layout rhythm — padding, gaps, margins, and hit targets. Optical geometry (icon strokes, halftone pitch, stepper widths, compact chip padding) may use a `2px` sub-grid or explicit component constants where the 4px step would distort the control; keep such exceptions centralized and documented.
- **Border & Rule Hierarchy (Strict — Zero Redundant Dividers):**

| Tier | Token / Width | Color | Allowed Usage |
| --- | --- | --- | --- |
| **Structural Frame & Zone Divider (Default)** | `BorderDefault = 1.5px` | `pal.Border` (dark mode: + `1px BorderSubtle` inner rim on outer frames) | Default for **both** standalone container/control outlines **AND** zone-separating dividers (`Header`, `Sidebar`, `Card` header, `Usage Card` / `Example Card` controls panel, `Preview <-> Controls`, `Code Panel`) |
| **Editorial Rule (Rare)** | `BorderThin = 1px` | `pal.Divider` | Quiet in-page prose/document dividers only — not for structural chrome |
| **Item Separation** | **No line** | — | Intra-panel rows (`CONTROLS` toggles, settings rows, compact lists). Separate via `Gap` / `Padding` and subtle surface tint — never draw a hairline under every row. |
| **Focus / Selected** | `BorderStrong = 2px` | `pal.Accent` | Selected card, focused input, active emphasis |
- **Global Default Pixel Scale:** **`1.5px`** (`CellSize = 1.5`) across all E-Ink dithering & halftone primitives unless explicitly overridden.
- **Shadow Direction:** Locked **vertical downward (`dx = 0, dy > 0`)**.
- **Shadow Algorithm (Option A):** **IGN-smoothed Radial Bloom fading shadow** — dense core → shrinking square pixels → delicate outer micro-dot breathing halo (`MicroColor`) → strict zero well inside the padded bounding box (zero hard clipping). Tight spreads (`SM`/`MD`) blend **Interleaved Gradient Noise (IGN)** to eliminate repeating `4×4` Bayer lattice gridiness. Sub-DIP default shadow cell is **`0.85px`** (tunable `0.65–1.00px` for HiDPI tuning).
- **Strict Flatness Principle:** Standard **cards, buttons, checkboxes, toggles, inputs, ID badges, and display banners carry `0` shadow** — depth is communicated via crisp borders and surface value steps (`Background` → `Surface` / `SurfaceSunken`). Shadows are **reserved exclusively for floating overlay layers**:

| Tier | Offset (`dx, dy`) | Spread | Density | Intended Components ONLY |
| --- | --- | --- | --- | --- |
| `ElevationNone` | `0, 0` | — | — | **All standard cards, buttons, inputs, checkboxes, toggles, banners** |
| `ElevationSM` | `0, +3px` | `7px` | `0.90` | Tooltip, Popover, Dropdown menu |
| `ElevationMD` | `0, +6px` | `14px` | `0.84` | Toast, Notification, Floating toolbar |
| `ElevationLG` | `0, +10px` | `24px` | `0.78` | Modal dialog, Drawer sheet |

## 4. Typography

- **Sans (UI & Prose):** Windows `"Segoe UI"` / macOS `"PingFang SC"` / Linux `"Noto Sans SC"`.
- **Serif (Editorial Headings & Display):** Windows `"Georgia"` / macOS `"Songti SC"` / Linux `"Noto Serif SC"`.
- **Mono (Indices, Numerals, Metadata):** Windows `"Cascadia Mono"` / macOS `"SF Mono"` / Linux `"JetBrains Mono"` with OpenType `tnum` (`FontFeatures("tnum")`).
- **Scale (DIPs) — five tiers only:** Display `28`, Title `20`, Section `16`, Body `14` (`LineHeight 1.55`), Caption `12`.
- **Alignment & Weight Rule:** Button labels always call `.SingleLine()` and share a uniform **`FontWeight(500)`** across all variants (`Primary`, `Secondary`, `Ghost`, `Danger`), relying on natural layout centering plus a `-1px` optical vertical offset for Body 14 (`Translate(0, -1)`).
- **Selectable Prose:** Reading/document text containers call `.Selectable()`.
- **Optical Text Protection over Dynamic Glows:** Foreground labels rendered above moving/cursor-reactive bright dot glows MUST apply a `1px` 4-way dark optical silhouette rim (`haloText`, invisible sizing placeholder in flow → 4 rim copies → crisp foreground painted **last**) so text remains legible when swept by light.

## 5. `ink/vfx/` Two-Effect-Family Shared Shader Core

All VFX primitives share one ink-screen shader core (`shader_core.go`: `halftoneLattice`, `screenDotMask`, hash/noise helpers, `normalizeStylizeParams`). There are exactly **two effect families**:

- **Halftone** — styles `HalftoneLattice` (网点), `HalftoneFused` (融合), `HalftoneStipple` (星点). Former DotMatrix / Fused standalone shaders / noise-glint are parameters or presets of this family.
- **Bayer Dither** — ordered `4×4` Bayer screen.

`Original` is a bypass only for Image and Filter.

- **`vfx.Image`:** sole image stylization component (`Mode`: Original / Bayer / Halftone; `HalftoneStyle`, `CellSize`, `Strength`, `Levels`, `Saturation`, `Contrast`, `Threshold`, `AngleDeg`, `Jitter`, `Seed`, `PaperColor`, `InkColor`; optional reveal). `Threshold` raises the coverage floor (0..0.9) to suppress low-tone background clutter. `AngleDeg: 0` is an orthogonal grid (no implicit 10° rotation).
- **`vfx.Filter`:** subtree post-processing on native `shader.LayerEffect` / `ColorEffect`, exposing Original / Bayer / Halftone, `Strength`, `CellSize`, `Levels`, `Contrast`, `Threshold`, `Saturation`, `Desaturate`, `AngleDeg`, `Jitter`, `Seed`. Halftone must stay legible for 12–14px Chinese text; `HalftoneStipple` is the fig-7 noise-glow preset.
- **`vfx.Texture`:** procedural pattern primitive owning all five variants — `TextureHalftone`, `TextureFused`, `TextureRisograph`, `TextureDotField`, `TextureSurface` — with Density, Spacing, CellSize, AngleDeg, Jitter, Seed, GrainAmount, Dark, Background. `TextureDotField` scatters sparse random round dots across the whole rect (`Density` = presence density, `Seed` = scatter; no bottom-only band). No standalone Surface story.
- **`vfx.Gradient`:** Bayer or Halftone across `GradientLinearRight`, `GradientLinearDown`, `GradientLinearDiagonal`, `GradientRadial` (with `HalftoneStyle`, `AngleDeg`, `Jitter`, `Seed`).
- **`vfx.Shadow`:** strictly vertical single-pass Shadow → Fill → Stroke container; only `ShadowHalftone` and `ShadowBayer` with `OffsetY`, `Blur`, `Spread`, `Density`, `CellSize`, `Color`, `MicroColor`, `Opacity`. `Blur` is the CSS `box-shadow` blur falloff width (default 12, primary softness control); `Spread` expands the cast silhouette outward on all sides (default 0); both variants share the same silhouette/blur coverage field so Bayer casts around left/right/top/bottom. No `OffsetX`, no Solid variant, no diagonal shadows.
- **`vfx.Video`:** deferred until concrete video-frame demand arises.

**Performance Rule:**
- High-frequency primitives (`Texture`, `Shadow`, `Gradient`, `Image`) render as direct fragment shaders (zero offscreen FBO allocation, full batching, crisp DirectWrite text).
- `vfx.Filter` incurs one offscreen FBO pass per wrapped subtree — reserve it for targeted hero cards, posters, media frames, or root-level B&W desaturation.

**Scroll Anchor Rule (MyGo `ui/shader`):**
- In MyGo `ui/shader`, `pos` is strictly rect-local DIPs while `r.X`/`r.Y` shift with `ui.Scroll`. Always use element-local `p := pos` (never `pos + r.XY`) so patterns scroll rigidly with their containers.

## 6. Interactive Controls & Component Patterns

- **Sliders vs Progress Bars (STRICTLY SEPARATED):**
  - **Slider:** Restrained **solid-color track (`4px`) + crisp `0px` square thumb (`10–12px`)** — zero noisy dither on drag tracks.
  - **Progress Bar:** Solid theme-color fill (`Accent` / `Text` / semantic) + **purely vertical `1.5px` Bayer `4×4` ordered-dithered scanning glow beam** (`beamW = min(Progress*0.28, 0.16)`, tint mix `0.32–0.72`, **zero skew, no flat white cutout slab**).
- **Form Frame:** Every form field with metadata renders one vertical stack: a visible `Label` above the control (Sans Body `14`, weight `500`, `pal.Text`), then the control, then optional `Description` (muted Caption) and `Error` (Danger Caption) below it. The same `Label` prop supplies the control's accessibility name. Disabled fields dim the label and both captions to the canonical disabled ink — never leave a Danger-colored caption under a disabled control. Error non-empty escalates the control border to Danger; disabled always wins over error and focus. No separate label primitive exists; consumers do not compose labels outside the control.
- **`DisplayBanner` (Approved Non-Semantic Pattern):** Borderless, shadowless `FusedInnerEdge` print plate (`pitch = 2.6px`, `1.5px` rim feel, solid ink core), wide soft cursor-tracking Radial Bloom (`1.65×H`), optical `haloText` rim; **only the trailing action chip (`ENTER →`) is interactive**.
- **Selection Pattern:** Selectable lists and tables sit on a paper `Background` ground (or `CardSunken` tray) and highlight the selected item as a borderless lifted `Surface` plate with a small `5px` cobalt square dot — never nested outlined boxes.
- **Disabled Pattern:** Quiet, unmistakable inactive state — **no diagonal hatch**. Shift background, border, AND text simultaneously toward desaturated neutral gray (`pal.SurfaceSunken` / `pal.Divider` / muted ink). `Primary` and `Danger` retain only a faint desaturated trace of their semantic hue so the control clearly reads disabled.
- **Motion:** Instant zero-flash state switches (`Motion.Instant = true`) with crisp tactile vertical press sink (translating the **entire** button element including text via `.Translate(0, pressCollapse)`). Indeterminate loading indicators (`Spinner`, `Skeleton`) animate by default; `ReduceMotion` or an explicit static setting holds a recognizable static frame.
- **Avatar:** Square `0px` by default; `AvatarCircle` opts into a circular clip. `AvatarInitials` and `AvatarDiceBear` variants expose multiple DiceBear styles, async loading, URL caching, and initials fallback.
- **Badge / Tag Group:** `Badge(BadgeTag)` and removable `TagGroup` tags share one structural chip chrome: `1.5px` `pal.Border` outline in both themes, plus the `1px` `pal.BorderSubtle` inner rim on dark enabled tags — never flip the tag border to a thinner `1px` outline in dark mode.
- **Skeleton:** Halftone-printed placeholders (not flat `SurfaceSunken` blocks) described by a text pattern DSL — `-` rectangular cells, `o` circular cells, spaces as gaps — with unit `Size`, `Shimmer`/`Fade` animations, and a `None` static frame. Dark mode raises halftone density so the placeholder frame stays legible on `Surface`.
- **Spinner:** Ring, Dots, and Ticks geometric styles in `Accent` / `TextMuted` / `Divider`; animates by default and holds a static frame under reduced motion or `SpinnerStatic`.

## 7. New Component Authoring Checklist

Every component under `ink/` MUST:
1. Default to `theme.FromUI(c)` with optional `Tokens *theme.Tokens` on `XxxProps`, and use **zero hardcoded palette colors** (`ui.Hex`/`ui.RGB`/`ui.RGBA`; use `theme.WithAlpha` for opacity adjustments).
2. Use `0px` corners and assign an explicit overlay-only `theme.Elevation` tier (`None` for cards/buttons/inputs; `SM`/`MD`/`LG` for overlays only).
3. Use element-local shader coordinates (`p := pos`, zero window-space anchor pinning).
4. Include dark-mode `BorderSubtle` / `ControlRim` discipline (never glaring white outer borders).
5. Set MyGo accessibility `Role(...)`, `Label(...)`, `Disabled(...)`, and `FocusRingColor(pal.Accent)`.
6. Handle `Hovered`, `Pressed`, `Focused`, `Disabled` (desaturated gray, no hatch), and `Empty` states cleanly.
7. Accept `*ui.SVG` icons from `ink/lucide` rendered via native `ui.Icon` — zero emoji or Unicode glyph substitutes.
8. Ship interactive unit tests using `ui.NewTester`.

## 8. Anti-Patterns (Refused)

- No rounded corners (`radius > 0`), blurred Gaussian drop shadows, or neon glows.
- No shadows on standard cards, buttons, inputs, or ID badges.
- No noisy/dithered slider tracks or flat solid-white cutout blocks inside progress beams.
- No window-space shader anchors (`pos + r.XY`) inside scrollable containers.
- No interior moiré/pinhole noise inside `FusedInnerEdge` solid cores.
- No aged yellow/sepia paper casts or playful pastel accents on default chrome.
- No glaring white borders or white shadows in dark mode.
- No nested outlined boxes for list selection.
- No redundant row-by-row horizontal dividers inside inspector/controls panels (prefer whitespace and rhythm).
- No diagonal hatch overlays on disabled buttons.
- No `100ms` screen-flash transitions or bouncy springs.
- No emoji/Unicode icon substitutes.
