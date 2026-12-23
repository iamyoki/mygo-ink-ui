# Form field metadata is folded into Form Frame, not split into primitives

HeroUI splits field composition into standalone `Label`, `Description`, `ErrorMessage`, `FieldError`, `Fieldset`, and `Form` components. `mygo-ink` instead keeps **Form Frame** as the single field chrome and exposes labels, descriptions, and error messages as props on each form control (`Input`, `Textarea`, `Select`, `Combobox`, `NumberField`, `RadioGroup`, `CheckboxGroup`); no separate label or error primitives are added.

## Considered Options

- **Standalone field primitives (HeroUI model)**: rejected because it multiplies the public API surface and lets consumers assemble field chrome that drifts from the shared **Form Frame** focus, validity, disabled, and accessibility rules.

## Consequences

- **Form Frame** renders the visible field stack itself: `Label` as a Body-14 label above the control, then the control, then `Description` as a muted Caption and `Error` as a Danger Caption below it. The same `Label` prop supplies the control's accessible name; no separate label primitive or external label composition is required.
- Disabled fields dim the label and captions with the canonical disabled ink so a disabled field never reads as an active error state, even when `Error` is populated.
- Field metadata behavior is consistent across controls and testable once in `ink/forms`.
- Adding a new form control means wiring the same label, description, error, width, and disabled props through **Form Frame**, not composing existing primitives.
