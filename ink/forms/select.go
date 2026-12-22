package forms

import (
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// SelectOption represents one selectable entry in a Select dropdown.
type SelectOption struct {
	Value    string
	Label    string
	Disabled bool
}

// SelectProps configures optional properties for Select.
type SelectProps struct {
	Placeholder string
	Label       string
	Disabled    bool
	State       ValidationState
	Width       float32
	Description string
	Error       string
	Tokens      *theme.Tokens
}

// Select builds a sharp 0px dropdown selector on top of MyGo's native ui.SelectBase
// (true floating popup, keyboard arrows/Home/End/Enter/Space/Escape, outside-click dismiss).
func Select(c *ui.Context, key string, value *string, options []SelectOption, props ...SelectProps) ui.Element {
	var p SelectProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	meta := fieldMeta{Description: p.Description, Error: p.Error, State: p.State, Width: p.Width}

	build := func() ui.Element {
		sel := ui.SelectBase(c.Key("ink-select-"+key), value)
		trigger := sel.Trigger

		selectedLabel := ""
		for _, opt := range options {
			if value != nil && opt.Value == *value {
				selectedLabel = opt.Label
				break
			}
		}
		display := selectedLabel
		isPlaceholder := false
		if display == "" {
			display = p.Placeholder
			if display == "" {
				display = "请选择..."
			}
			isPlaceholder = true
		}

		a11y := resolveA11yLabel(p.Label, p.Placeholder, "Select")
		meta.applyAccessibility(trigger)
		fc := resolveFieldChrome(t, p.Disabled, meta.state(), trigger.Focused() && !p.Disabled)

		trigger.
			Label(a11y).
			Disabled(p.Disabled).
			Padding(6, 10).
			Gap(t.Space(2)).
			AlignItems(ui.Center).
			Justify(ui.SpaceBetween).
			Cursor(fc.Cursor).
			Background(fc.Bg).
			Border(fc.BorderWidth, fc.Border).
			FocusRing(false)

		if p.Width > 0 {
			trigger.Width(p.Width)
		} else {
			trigger.FillWidth()
		}

		trigger.Children(func() {
			fg := fc.Text
			if isPlaceholder && !p.Disabled {
				fg = fc.Muted
			}
			ui.Text(c, display).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				TextColor(fg).
				SingleLine().
				Grow(1)

			ui.Icon(c, lucide.ChevronDown()).Size(14, 14).TextColor(fc.Muted)
		})

		if !p.Disabled {
			sel.Popup(func(panel ui.Element) {
				panel.Padding(4, 0)
				chrome.ApplyFloating(panel, t, chrome.FloatingOptions{
					Elevation: theme.ElevationSM,
				})

				for _, opt := range options {
					o := opt
					isSelected := value != nil && o.Value == *value
					rowCur := ui.CursorPointer
					if o.Disabled {
						rowCur = ui.CursorDefault
					}
					item := sel.Item(o.Value).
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
						ui.Text(c, o.Label).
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
		}

		return trigger
	}

	return fieldFrame(c, t, meta, build)
}
