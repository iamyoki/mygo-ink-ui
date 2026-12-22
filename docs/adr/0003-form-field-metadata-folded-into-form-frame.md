# Form field metadata is folded into Form Frame, not split into primitives

HeroUI splits field composition into standalone `Label`, `Description`, `ErrorMessage`, `FieldError`, `Fieldset`, and `Form` components. `mygo-ink` instead keeps **Form Frame** as the single field chrome and exposes labels, descriptions, and error messages as props on each form control (`Input`, `Textarea`, `Select`, `Combobox`, `NumberField`, `RadioGroup`, `CheckboxGroup`); no separate label or error primitives are added.

## Considered Options

- **Standalone field primitives (HeroUI model)**: rejected because it multiplies the public API surface and lets consumers assemble field chrome that drifts from the shared **Form Frame** focus, validity, disabled, and accessibility rules.

## Consequences

- Field metadata behavior is consistent across controls and testable once in `ink/forms`.
- Adding a new form control means wiring the same metadata props through **Form Frame**, not composing existing primitives.
