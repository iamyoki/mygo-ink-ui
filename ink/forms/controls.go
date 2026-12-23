package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// CheckProps configures optional properties for Checkbox and Toggle.
type CheckProps struct {
	Disabled bool
	Tokens   *theme.Tokens
}

// Checkbox creates a sharp 0px flat square checkbox that toggles *checked on click.
func Checkbox(c *ui.Context, label string, checked *bool, props ...CheckProps) ui.Element {
	var p CheckProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	return checkboxControl(c, t, label, checked, p.Disabled, StateDefault)
}

// checkboxControl builds the shared Checkbox visual and keyboard behavior. The
// validation state flows from Form Frame so grouped checkboxes can render
// Warning/Error borders without changing the standalone Checkbox API.
func checkboxControl(c *ui.Context, t theme.Tokens, label string, checked *bool, disabled bool, state ValidationState) ui.Element {
	pal := t.Palette
	m := t.Metrics

	fc := resolveFieldChrome(t, disabled, state, false)
	el := ui.ButtonBase(c).
		Role(ui.RoleCheckBox).
		Label(label).
		Checked(*checked).
		Disabled(disabled).
		Gap(t.Space(2.5)).
		AlignItems(ui.Center).
		AlignSelf(ui.Start).
		Cursor(fc.Cursor).
		FocusRingColor(pal.Accent).
		FocusRingOffset(3)

	if !disabled && el.Clicked() {
		*checked = !*checked
		el.Checked(*checked)
	}

	el.Children(func() {
		ui.Box(c).Size(18, 18).Draw(func(painter *ui.Painter, r ui.Rect) {
			hov := el.Hovered() && !disabled
			isOn := *checked
			switch {
			case disabled:
				painter.Fill(r, pal.SurfaceSunken, 0)
				painter.Stroke(r, pal.Divider, 0, m.BorderDefault)
			case isOn:
				bg := pal.Accent
				if hov {
					bg = pal.AccentHover
				}
				painter.Fill(r, bg, 0)
				sc := pal.Border
				if state != StateDefault {
					sc = fc.Border
				}
				painter.Stroke(r, sc, 0, m.BorderDefault)
				painter.Icon(lucide.Check(), ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}, pal.AccentText)
			default:
				bg := pal.Surface
				if hov {
					bg = pal.SurfaceHover
				}
				painter.Fill(r, bg, 0)
				painter.Stroke(r, fc.Border, 0, m.BorderDefault)
			}
		})
		if label != "" {
			ui.Text(c, label).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				TextColor(fc.Text)
		}
	})
	return el
}

// Switch creates a compact 30×16 sharp mechanical switch that toggles *on on click.
func Switch(c *ui.Context, label string, on *bool, props ...CheckProps) ui.Element {
	var p CheckProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	fc := resolveFieldChrome(t, p.Disabled, StateDefault, false)
	el := ui.ButtonBase(c).
		Role(ui.RoleSwitch).
		Label(label).
		Checked(*on).
		Disabled(p.Disabled).
		MinHeight(28).
		Gap(t.Space(2.5)).
		AlignItems(ui.Center).
		AlignSelf(ui.Start).
		Cursor(fc.Cursor).
		FocusRingColor(pal.Accent).
		FocusRingOffset(3)

	if !p.Disabled && el.Clicked() {
		*on = !*on
		el.Checked(*on)
	}

	el.Children(func() {
		const trackW, trackH, thumbSz float32 = 30, 16, 10
		ui.Box(c).Size(trackW, trackH).Draw(func(painter *ui.Painter, r ui.Rect) {
			hov := el.Hovered() && !p.Disabled
			isOn := *on
			if isOn && !p.Disabled {
				bg := pal.Accent
				if hov {
					bg = pal.AccentHover
				}
				painter.Fill(r, bg, 0)
			} else {
				painter.Fill(r, pal.SurfaceSunken, 0)
				if !p.Disabled {
					vfx.DrawHalftone(painter, r, vfx.HalftoneOptions{
						Spacing: 2.8,
						Density: 0.20,
						Color:   pal.HalftoneInk,
						Mode:    vfx.HalftoneUniform,
					})
				}
			}
			border := pal.Border
			if p.Disabled {
				border = pal.Divider
			} else if pal.Dark && !isOn {
				border = pal.BorderSubtle
			}
			painter.Stroke(r, border, 0, m.BorderDefault)

			thumbX := r.X + 3
			if isOn {
				thumbX = r.X + trackW - thumbSz - 3
			}
			thumb := ui.Rect{X: thumbX, Y: r.Y + 3, W: thumbSz, H: thumbSz}
			thumbFill := pal.Surface
			if isOn && !p.Disabled {
				thumbFill = pal.AccentText
			}
			painter.Fill(thumb, thumbFill, 0)
			painter.Stroke(thumb, border, 0, 1.5)
		})
		if label != "" {
			ui.Text(c, label).
				Font(t.Typography.Sans).
				FontSize(t.Typography.BodySize).
				TextColor(fc.Text)
		}
	})
	return el
}
