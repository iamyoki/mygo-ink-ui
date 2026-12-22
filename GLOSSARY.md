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
The unified field chrome resolving background fill, validation border, focus highlight, disabled dimming, and accessibility label across form controls.
_Avoid_: Input wrapper, Field style

**Elevation Tier**:
One of the three overlay-only vertical shadow levels (`SM`, `MD`, `LG`), alongside flat `None` for standard controls and cards.
_Avoid_: Shadow ramp, Z-layer

**Story Module**:
A self-contained catalog entry in `cmd/storybook` owning its metadata, isolated interactive state, preview, controls, and code snippet.
_Avoid_: Demo page, Switch case
