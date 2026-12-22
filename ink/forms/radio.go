package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// RadioOption describes one option inside a RadioGroup.
type RadioOption struct {
	Value    string
	Label    string
	Disabled bool
}

// RadioGroupProps configures optional properties for RadioGroup.
type RadioGroupProps struct {
	Horizontal bool
	Disabled   bool
	Tokens     *theme.Tokens
}

// RadioGroup renders a sharp 0px radio group backed by MyGo's native ui.RadioBase.
func RadioGroup(c *ui.Context, selected *string, options []RadioOption, props ...RadioGroupProps) ui.Element {
	var p RadioGroupProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics

	group := ui.Column(c).Role(ui.RoleRadioGroup).Gap(t.Space(2))
	if p.Horizontal {
		group = ui.Row(c).Role(ui.RoleRadioGroup).Gap(t.Space(4)).Wrap().AlignItems(ui.Center)
	}

	return group.Children(func() {
		for _, opt := range options {
			o := opt
			dis := p.Disabled || o.Disabled
			isOn := selected != nil && *selected == o.Value
			cur := ui.CursorPointer
			if dis {
				cur = ui.CursorDefault
			}
			el := ui.RadioBase(c.Key("ink-radio-"+o.Value), selected, o.Value).
				Label(o.Label).
				Disabled(dis).
				Gap(t.Space(2)).
				AlignItems(ui.Center).
				Cursor(cur).
				FocusRingColor(pal.Accent).
				FocusRingOffset(2)

			el.Children(func() {
				ui.Box(c).Size(16, 16).Draw(func(painter *ui.Painter, r ui.Rect) {
					hov := el.Hovered() && !dis
					bg := pal.Surface
					border := pal.Border
					if dis {
						bg = pal.SurfaceSunken
						border = pal.Divider
					} else if isOn {
						border = pal.Accent
					} else if hov {
						bg = pal.SurfaceHover
					} else if pal.Dark {
						border = pal.BorderSubtle
					}
					painter.Fill(r, bg, 0)
					painter.Stroke(r, border, 0, m.BorderDefault)
					if isOn {
						dotCol := pal.Accent
						if dis {
							dotCol = pal.TextMuted.Mix(pal.SurfaceSunken, 0.35)
						}
						painter.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}, dotCol, 0)
					}
				})
				fg := pal.Text
				if dis {
					fg = pal.TextMuted
				}
				ui.Text(c, o.Label).
					Font(t.Typography.Sans).
					FontSize(t.Typography.ControlSize).
					TextColor(fg).
					SingleLine()
			})
		}
	})
}
