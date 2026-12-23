package forms

import (
	"strings"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo/ui"
)

const comboboxNoMatchText = "No matches"

// ComboboxProps configures optional properties for Combobox.
type ComboboxProps struct {
	Placeholder string
	Label       string
	Description string
	Error       string
	Disabled    bool
	State       ValidationState
	Width       float32
	// Empty builds custom empty-state content when no option matches,
	// for example by composing data.EmptyState.
	Empty func()
	// EmptyText is the fallback empty-state caption (default "No matches").
	EmptyText string
	Tokens    *theme.Tokens
}

// Combobox builds a searchable selector on top of MyGo's native ui.ComboboxBase:
// a sharp 0px text field whose typed text filters a Floating Surface option
// panel (ElevationSM). Focus or typing opens the popup; Up/Down move the
// highlight, Enter or a click chooses, Escape closes, and a compact empty state
// renders when no option matches. Existing Select stays button-triggered.
func Combobox(c *ui.Context, key string, value *string, options []SelectOption, props ...ComboboxProps) ui.Element {
	var p ComboboxProps
	if len(props) > 0 {
		p = props[0]
	}
	if value == nil {
		return ui.Box(c)
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	meta := newFieldMeta(p.Label, p.Description, p.Error, p.State, p.Width, p.Disabled)

	build := func() ui.Element {
		a11y := resolveA11yLabel(p.Label, p.Placeholder, "Combobox")
		fc := resolveFieldChrome(t, p.Disabled, meta.state(), false)

		// Keep the root free of padding and border layout so the native
		// ComboboxBase input, which anchors the floating panel, shares the
		// field's left edge and full width. Padding lives inside the input and
		// the field border is stroked over the same rect (never inset).
		root := ui.Row(c.Key("ink-combobox-" + key)).
			AlignItems(ui.Center).
			Gap(t.Space(2)).
			Background(fc.Bg)
		if p.Width > 0 {
			root.Width(p.Width)
		} else {
			root.FillWidth()
		}

		// The text being edited lives in a local; *value is the committed choice.
		q := ui.Local(root, "query", func() string { return comboboxLabel(options, *value) })
		last := ui.Local(root, "last-value", func() string { return *value })
		wasFocused := ui.Local(root, "was-focused", func() bool { return false })
		prevOpen := ui.Local(root, "was-open", func() bool { return false })
		handle := ui.Local(root, "input-handle", func() ui.Handle { return ui.Handle{} })

		if *value != *last {
			*last = *value
			*q = comboboxLabel(options, *value)
		}

		var cb ui.ComboboxParts
		root.Children(func() {
			cb = ui.ComboboxBase(c.Key("ink-combobox-input-"+key), q)
			inp := cb.Input.
				Grow(1).
				MinWidth(0).
				Padding(6, 10).
				Label(a11y).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				TextColor(fc.Text).
				Placeholder(p.Placeholder).
				PlaceholderColor(fc.Muted).
				Disabled(p.Disabled).
				AutoComplete(ui.AutoCompleteList).
				FocusRingColor(pal.Accent).
				FocusRing(false)
			inp.Bind(handle)
			meta.applyAccessibility(inp)

			if !p.Disabled && *q != "" {
				clr := ui.ButtonBase(c.Key("clear")).
					Role(ui.RoleButton).
					Label("Clear").
					Size(24, 24).
					Center().
					Margin(0, t.Space(2), 0, 0).
					Cursor(ui.CursorPointer).
					FocusRingColor(pal.Accent).
					FocusRingOffset(2)
				if clr.Hovered() {
					clr.Background(pal.SurfaceHover)
				}
				clr.Draw(func(painter *ui.Painter, r ui.Rect) {
					painter.Icon(lucide.X(), ui.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W - 10, H: r.H - 10}, pal.TextMuted)
				})
				if clr.Clicked() {
					*value = ""
					*q = ""
					*last = ""
					cb.SetOpen(false)
					c.Invalidate()
				}
			}
		})

		focused := cb.Input.Focused() && !p.Disabled
		prevFocused := *wasFocused
		*wasFocused = focused

		if p.Disabled {
			cb.SetOpen(false)
		} else {
			shown := options
			if cb.Filtering() {
				shown = comboboxMatches(options, *q)
			}
			cb.Popup(func(panel ui.Element) {
				panel.Padding(4, 0)
				chrome.ApplyFloating(panel, t, chrome.FloatingOptions{
					Elevation: theme.ElevationSM,
				})
				if w := root.Bounds().W; w > 0 {
					panel.MinWidth(w)
				}

				if len(shown) == 0 {
					if p.Empty != nil {
						p.Empty()
						return
					}
					emptyText := p.EmptyText
					if emptyText == "" {
						emptyText = comboboxNoMatchText
					}
					data.EmptyState(c, data.EmptyStateProps{
						Icon:    lucide.Search(),
						Title:   emptyText,
						Compact: true,
						Tokens:  &t,
					})
					return
				}

				for _, opt := range shown {
					o := opt
					label := comboboxOptionLabel(o)
					isSelected := *value != "" && o.Value == *value
					rowCur := ui.CursorPointer
					if o.Disabled {
						rowCur = ui.CursorDefault
					}
					item := cb.Item(o.Value).
						Disabled(o.Disabled).
						FillWidth().
						Padding(7, 10).
						Gap(t.Space(2)).
						AlignItems(ui.Center).
						Justify(ui.SpaceBetween).
						Cursor(rowCur).
						FocusRing(false)

					if !o.Disabled && (item.Highlighted() || item.Hovered()) {
						item.Background(pal.SurfaceHover)
					}

					item.Children(func() {
						fg := pal.Text
						fw := 400
						if o.Disabled {
							fg = disabledInk(pal)
						} else if isSelected {
							fg = pal.Accent
							fw = 600
						}
						ui.Text(c, label).
							Font(t.Typography.Sans).
							FontSize(t.Typography.BodySize).
							FontWeight(fw).
							TextColor(fg).
							SingleLine()
						if isSelected {
							ui.Icon(c, lucide.Check()).Size(13, 13).TextColor(pal.Accent)
						}
					})
				}
			})

			if v, ok := cb.Chosen(); ok {
				*value = v
				*q = comboboxLabel(options, v)
				*last = v
				c.Invalidate()
			}
		}

		nowOpen := cb.Open()
		if nowOpen && !*prevOpen && !cb.Filtering() {
			// Opening with a click or key selects the committed label so typing replaces it.
			handle.SelectAll()
		}
		*prevOpen = nowOpen

		if prevFocused && !focused && !nowOpen {
			want := comboboxLabel(options, *value)
			if *q != want {
				*q = want
				c.Invalidate()
			}
		}

		fc = resolveFieldChrome(t, p.Disabled, meta.state(), focused)
		root.DrawOver(func(painter *ui.Painter, r ui.Rect) {
			painter.Stroke(r, fc.Border, 0, fc.BorderWidth)
		})
		return root
	}

	return fieldFrame(c, t, meta, build)
}

func comboboxOptionLabel(o SelectOption) string {
	if o.Label != "" {
		return o.Label
	}
	return o.Value
}

func comboboxLabel(options []SelectOption, value string) string {
	if value == "" {
		return ""
	}
	for _, o := range options {
		if o.Value == value {
			return comboboxOptionLabel(o)
		}
	}
	return value
}

// comboboxMatches filters options by label or value, case-insensitive, with
// prefix matches ordered before substring matches.
func comboboxMatches(options []SelectOption, query string) []SelectOption {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return options
	}
	starts := make([]SelectOption, 0, len(options))
	contains := make([]SelectOption, 0, len(options))
	for _, o := range options {
		label := strings.ToLower(comboboxOptionLabel(o))
		val := strings.ToLower(o.Value)
		switch {
		case strings.HasPrefix(label, q) || strings.HasPrefix(val, q):
			starts = append(starts, o)
		case strings.Contains(label, q) || strings.Contains(val, q):
			contains = append(contains, o)
		}
	}
	return append(starts, contains...)
}
