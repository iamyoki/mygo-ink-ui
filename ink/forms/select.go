package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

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
	Tokens      *theme.Tokens
}

// Select builds a sharp 0px dropdown selector on top of MyGo's native ui.SelectBase
// (true floating popup, keyboard arrows/Home/End/Enter/Space/Escape, outside-click dismiss).
func Select(c *ui.Context, key string, value *string, options []SelectOption, props ...SelectProps) ui.Element {
	var p SelectProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics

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

	a11y := p.Label
	if a11y == "" {
		a11y = p.Placeholder
	}
	if a11y == "" {
		a11y = "Select"
	}

	bg := pal.Surface
	if p.Disabled {
		bg = pal.SurfaceSunken
	}
	border := pal.Border
	if p.Disabled {
		border = pal.Divider
	} else if p.State == StateError {
		border = pal.Danger
	} else if p.State == StateWarning {
		border = pal.Warning
	} else if trigger.Focused() {
		border = pal.Accent
	} else if pal.Dark {
		border = pal.BorderSubtle
	}

	cur := ui.CursorPointer
	if p.Disabled {
		cur = ui.CursorDefault
	}

	trigger.
		Label(a11y).
		Disabled(p.Disabled).
		Padding(6, 10).
		Gap(t.Space(2)).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Cursor(cur).
		Background(bg).
		Border(m.BorderDefault, border).
		FocusRing(false)

	if p.Width > 0 {
		trigger.Width(p.Width)
	} else {
		trigger.FillWidth()
	}

	trigger.Children(func() {
		fg := pal.Text
		if p.Disabled || isPlaceholder {
			fg = pal.TextMuted
		}
		ui.Text(c, display).
			Font(t.Typography.Sans).
			FontSize(t.Typography.ControlSize).
			TextColor(fg).
			SingleLine().
			Grow(1)

		iconCol := pal.TextMuted
		if p.Disabled {
			iconCol = pal.TextMuted.Mix(pal.SurfaceSunken, 0.35)
		}
		ui.Icon(c, lucide.ChevronDown()).Size(14, 14).TextColor(iconCol)
	})

	if !p.Disabled {
		sel.Popup(func(panel ui.Element) {
			panel.Padding(4, 0).Draw(func(painter *ui.Painter, r ui.Rect) {
				vfx.DrawElevationShadow(painter, r, theme.ElevationSM, t)
				painter.Fill(r, pal.Surface, 0)
				if pal.Dark {
					painter.Stroke(ui.Rect{X: r.X + m.BorderDefault, Y: r.Y + m.BorderDefault, W: max(0, r.W-m.BorderDefault*2), H: max(0, r.H-m.BorderDefault*2)}, pal.BorderSubtle, 0, 1)
				}
				painter.Stroke(r, pal.Border, 0, m.BorderDefault)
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
						fg = pal.TextMuted.Mix(pal.SurfaceSunken, 0.35)
					} else if isSelected {
						fg = pal.Accent
						fw = 600
					}
					ui.Text(c, o.Label).
						Font(t.Typography.Sans).
						FontSize(t.Typography.ControlSize).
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
