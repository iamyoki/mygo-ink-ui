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
	Label       string
	Horizontal  bool
	Disabled    bool
	State       ValidationState
	Width       float32
	Description string
	Error       string
	Tokens      *theme.Tokens
}

// RadioGroup renders a sharp 0px radio group backed by MyGo's native ui.RadioBase.
func RadioGroup(c *ui.Context, selected *string, options []RadioOption, props ...RadioGroupProps) ui.Element {
	var p RadioGroupProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	meta := fieldMeta{Description: p.Description, Error: p.Error, State: p.State, Width: p.Width}

	build := func() ui.Element {
		var group ui.Element
		if p.Horizontal {
			group = ui.Row(c).Role(ui.RoleRadioGroup).Gap(t.Space(4)).Wrap().AlignItems(ui.Center)
		} else {
			group = ui.Column(c).Role(ui.RoleRadioGroup).Gap(t.Space(2))
		}
		a11y := resolveA11yLabel(p.Label, "", "RadioGroup")
		group.Label(a11y)
		meta.applyAccessibility(group)
		if p.Width > 0 {
			group.Width(p.Width)
		} else if meta.hasMessages() {
			group.FillWidth()
		}

		state := meta.state()
		group.Children(func() {
			for _, opt := range options {
				o := opt
				dis := p.Disabled || o.Disabled
				isOn := selected != nil && *selected == o.Value
				fc := resolveFieldChrome(t, dis, state, isOn)
				el := ui.RadioBase(c.Key("ink-radio-"+o.Value), selected, o.Value).
					Label(o.Label).
					Disabled(dis).
					Gap(t.Space(2)).
					AlignItems(ui.Center).
					Cursor(fc.Cursor).
					FocusRingColor(pal.Accent).
					FocusRingOffset(2)

				el.Children(func() {
					ui.Box(c).Size(16, 16).Draw(func(painter *ui.Painter, r ui.Rect) {
						hov := el.Hovered() && !dis
						bg := fc.Bg
						if hov && !isOn {
							bg = pal.SurfaceHover
						}
						painter.Fill(r, bg, 0)
						painter.Stroke(r, fc.Border, 0, fc.BorderWidth)
						if isOn {
							dotCol := pal.Accent
							if dis {
								dotCol = disabledInk(pal)
							}
							painter.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}, dotCol, 0)
						}
					})
					ui.Text(c, o.Label).
						Font(t.Typography.Sans).
						FontSize(t.Typography.BodySize).
						TextColor(fc.Text).
						SingleLine()
				})
			}
		})
		return group
	}

	return fieldFrame(c, t, meta, build)
}
