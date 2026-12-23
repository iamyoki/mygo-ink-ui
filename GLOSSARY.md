# mygo-ink-ui

A pure Go desktop component library built on MyGo Native UI with a Sharp Print Brutalism and Restrained E-Ink visual language.

## Language

**Paper Surface**:
The root matte canvas providing the global paper-grain ground across light and dark polarities.
_Avoid_: Canvas wrapper, Grain container

**Floating Surface**:
An elevated overlay panel painted in a single pass of cast shadow, opaque fill, dark inner rim, and crisp border so halftone dots never bleed over foreground content.
_Avoid_: Elevated box, Shadowed card

**Dialog Shell**:
A scrim-backed overlay container with Escape and backdrop dismissal, header chrome, body slot, and optional footer, backing both centered modals and edge-docked drawers.
_Avoid_: Modal base, Popup wrapper

**Form Frame**:
The unified field chrome resolving background fill, validation border, focus highlight, disabled dimming, a visible label above the control, description/error metadata captions below it, and the control's accessibility name across form controls.
_Avoid_: Input wrapper, Field style

**Avatar**:
An identity mark with `AvatarInitials` and `AvatarDiceBear` variants (multiple DiceBear styles), a square default `0px` shape or opt-in circle shape, resolving `Image` > DiceBear > initials in auto mode, loading asynchronously and caching responses by URL; `RegisterAvatarSVG` can preload bundled SVG samples so DiceBear URLs resolve offline.
_Avoid_: Profile picture, User thumb

**Badge**:
The single display-only label chip for statuses, categories, and proof stamps, expressed through variants rather than separate components.
_Avoid_: Chip, Tag as a separate display component

**TagGroup**:
A focusable collection of removable tags for interactive labeling.
_Avoid_: ChipGroup, TagInput

**Skeleton**:
A halftone-textured loading placeholder composed from a text pattern DSL (`-` rectangle, `o` circle, space gap) whose `Size` sets the unit cell dimensions, with `SkeletonShimmer`, `SkeletonFade`, and `SkeletonNone` animation modes.
_Avoid_: Dummy block, Loading bar

**Spinner**:
An indeterminate progress indicator for short waits with Ring, Dots, and Ticks geometric styles, animating by default and holding a static frame under reduced motion or `SpinnerStatic`.
_Avoid_: Throbber, Activity indicator

**EmptyState**:
A reusable centered empty-state block with icon, title, description, and optional action, in standard and compact overlay forms for lists, tables, comboboxes, and other empty regions.
_Avoid_: No-data panel, Zero-state card

**ButtonGroup**:
A horizontal row of related buttons sharing one `1.5px` outer outline and single `1.5px` dividers, with variant, compact, active, and disabled states.
_Avoid_: Button toolbar, Segmented buttons

**CheckboxGroup**:
A Form Frame group of multi-select checkboxes bound to a string-slice selection.
_Avoid_: Check list, Multi radio group

**ListBox**:
A focusable selectable list on a paper `Background` ground with single or multi selection, arrow/Home/End focus navigation, disabled options, and scrolling.
_Avoid_: Option list, Picker list

**Combobox**:
A searchable selector combining a sharp text input with a Floating Surface option panel, keyboard highlight and choice, clear action, and compact EmptyState feedback when nothing matches.
_Avoid_: Autocomplete box, Search dropdown

**NumberField**:
A sharp numeric field with Minus/Plus stepper buttons, optional bounds, step, and precision, Up/Down keyboard stepping, and Form Frame metadata.
_Avoid_: Spinbox, Stepper input

**Table**:
A data table backed by MyGo's native table and list state with sortable columns, keyed single and multi selection, row activation, and EmptyState.
_Avoid_: Data grid, Spreadsheet

**Elevation Tier**:
One of the three overlay-only vertical shadow levels (`SM`, `MD`, `LG`), alongside flat `None` for standard controls and cards.
_Avoid_: Shadow ramp, Z-layer

**Story Module**:
A self-contained catalog entry in `cmd/storybook` owning its metadata, isolated interactive state, preview, controls, and code snippet.
_Avoid_: Demo page, Switch case

**Overview**:
The default landing view in **Main**, presenting the editorial hero, install command, live interactive component showcase, and package index.
_Avoid_: Home page, Landing page, Welcome screen

**Design System**:
The visual specification view in **Main** synced with `DESIGN.md`, covering palette contrast, elevation tiers, typography, halftone/grain, and refused anti-patterns.
_Avoid_: Spec app, Tokens page, cmd/spec

**Sidebar**:
The full-height left Storybook column with the brand header and inline search filter at its top, indexing **Overview**, **Design System**, and every **Story Module** below it.
_Avoid_: Nav, story list, Top Bar

**Main**:
The scrollable Storybook column to the right of the **Sidebar**, holding **Overview**, **Design System**, or a **Story Header** with the story's `Usage` and `Examples` sections, with the language and theme toggles fixed at the window's top-right corner.
_Avoid_: Content pane, canvas

**Story Header**:
The title and summary block at the top of **Main**.
_Avoid_: Page title, hero

**Usage Card**:
The single interactive card under the `Usage` heading: preview and live **Code Panel** stacked in the left column, with the full-height **Controls Panel** as the right column.
_Avoid_: Playground, specimen block

**Example Card**:
A read-only preset card under the `Examples` heading showing one use case with a preview and collapsible code.
_Avoid_: Demo card, variant block

**Example Matrix**:
The first **Example Card**, presenting every variant or state of a story together in one grid.
_Avoid_: Matrix card, variants card

**Controls Panel**:
The always-visible, full-height right-hand column of a **Usage Card** holding Reset and one control per render-affecting prop, laid out label-above-control.
_Avoid_: Inspector, controls sidebar

**Code Panel**:
The snippet area below the preview in a **Usage Card**'s left column and beneath each **Example Card** preview. It collapses by default to a two-line gradient-faded preview; the centered footer toggle keeps `View code` / `Hide code` (localized when switched) in the same place in both states. It stays live from the same state as the preview in a **Usage Card** and read-only in an **Example Card**.
_Avoid_: Code block, source view

**Halftone**:
One of the two VFX effect families: tone is expressed through variable-size and/or variable-density ink dots, covering lattice, fused and stochastic stipple presets.
_Avoid_: DotMatrix, dot matrix, 圆点 as an effect mode

**Bayer Dither**:
The ordered 4×4 threshold effect family used for gradients, shadows, images and subtree filters.
_Avoid_: Ordered dithering as a separate family
