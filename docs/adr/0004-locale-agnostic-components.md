# Components stay locale-agnostic with explicit props and English fallbacks

`ink/*` components carry no embedded i18n catalog or runtime locale dependency. Every visible fallback string (`Select` placeholder, `Combobox` no-match state, `ListBox` empty state, `Table` empty state) is exposed explicitly via props with concise English defaults when omitted; accessibility labels stay English, and `theme` presets use neutral identifiers (`LightPaper` / `DarkCarbon`).

## Considered Options

- **MyGo `i18n.NewLibraryCatalog` (`"ink"` namespace)**: rejected because explicit props are clearer than implicit global locale state, keep the library lighter with no bundled translation files or `mygo/i18n` coupling, and let apps choose any localization strategy freely.

## Consequences

- Consumers own all user-visible wording via props.
- `ink/guardrail_test.go` will guard against hardcoded CJK strings in non-test `ink/` files.
- Hidden accessibility labels stay English rather than auto-translating with `mygo.App.SetLocale`.
