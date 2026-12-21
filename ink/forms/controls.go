package forms

import (
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// CheckBuilder configures a flat Checkbox or Toggle control.
type CheckBuilder struct {
	el       ui.Element
	tok      theme.Tokens
	disabled bool
	changed  bool
	isToggle bool
	checked  *bool
	label    string
	labelTxt ui.Element
}

// Checkbox creates a sharp 0px flat stamp square checkbox reading tokens from theme.FromUI(c).
func Checkbox(c *ui.Context, label string, checked *bool) *CheckBuilder {
	t := theme.FromUI(c)
	cb := &CheckBuilder{tok: t, checked: checked, label: label}
	cb.el = ui.ButtonBase(c).
		Role(ui.RoleCheckBox).
		Label(label).
		Checked(*checked).
		Gap(t.Space(2.5)).
		AlignItems(ui.Center).
		AlignSelf(ui.Start).
		Cursor(ui.CursorPointer).
		FocusRingColor(t.Palette.Accent).
		FocusRingOffset(3)

	cb.el.Children(func() {
		ui.Box(c).Size(18, 18).Draw(func(p *ui.Painter, r ui.Rect) {
			pal := cb.tok.Palette
			m := cb.tok.Metrics
			hov := cb.el.Hovered() && !cb.disabled
			isOn := *cb.checked
			switch {
			case cb.disabled:
				p.Fill(r, pal.SurfaceSunken, 0)
				vfx.DiagonalHatch(p, r, 0, 5, pal.HatchInk)
				p.Stroke(r, pal.Divider, 0, m.BorderDefault)
			case isOn:
				bg := pal.Accent
				if hov {
					bg = pal.AccentHover
				}
				p.Fill(r, bg, 0)
				p.Stroke(r, pal.Border, 0, m.BorderDefault)
				p.Icon(lucide.Check(), ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}, pal.AccentText)
			default:
				bg := pal.Surface
				if hov {
					bg = pal.SurfaceHover
				}
				p.Fill(r, bg, 0)
				sc := pal.Border
				if pal.Dark {
					sc = pal.BorderSubtle
				}
				p.Stroke(r, sc, 0, m.BorderDefault)
			}
		})
		if label != "" {
			cb.labelTxt = ui.Text(c, label).
				Font(t.Typography.Sans).
				FontSize(t.Typography.ControlSize).
				TextColor(t.Palette.Text)
		}
	})
	cb.sync()
	return cb
}

// Toggle creates a sharp flat mechanical switch reading tokens from theme.FromUI(c).
func Toggle(c *ui.Context, label string, on *bool) *CheckBuilder {
	t := theme.FromUI(c)
	cb := &CheckBuilder{tok: t, checked: on, label: label, isToggle: true}
	cb.el = ui.ButtonBase(c).
		Role(ui.RoleSwitch).
		Label(label).
		Checked(*on).
		Gap(t.Space(2.5)).
		AlignItems(ui.Center).
		AlignSelf(ui.Start).
		Cursor(ui.CursorPointer).
		FocusRingColor(t.Palette.Accent).
		FocusRingOffset(3)

	cb.el.Children(func() {
		const trackW, trackH, thumbSz float32 = 30, 16, 10
		ui.Box(c).Size(trackW, trackH).Draw(func(p *ui.Painter, r ui.Rect) {
			pal := cb.tok.Palette
			m := cb.tok.Metrics
			hov := cb.el.Hovered() && !cb.disabled
			isOn := *cb.checked
			if isOn && !cb.disabled {
				bg := pal.Accent
				if hov {
					bg = pal.AccentHover
				}
				p.Fill(r, bg, 0)
			} else {
				p.Fill(r, pal.SurfaceSunken, 0)
				if !cb.disabled {
					vfx.DrawHalftone(p, r, vfx.HalftoneOptions{
						Spacing: 2.8,
						Density: 0.20,
						Color:   pal.HalftoneInk,
						Mode:    vfx.HalftoneUniform,
					})
				} else {
					vfx.DiagonalHatch(p, r, 0, 5, pal.HatchInk)
				}
			}
			border := pal.Border
			if cb.disabled {
				border = pal.Divider
			} else if pal.Dark && !isOn {
				border = pal.BorderSubtle
			}
			p.Stroke(r, border, 0, m.BorderDefault)

			thumbX := r.X + 3
			if isOn {
				thumbX = r.X + trackW - thumbSz - 3
			}
			thumb := ui.Rect{X: thumbX, Y: r.Y + 3, W: thumbSz, H: thumbSz}
			thumbFill := pal.Surface
			if isOn && !cb.disabled {
				thumbFill = pal.AccentText
			}
			p.Fill(thumb, thumbFill, 0)
			p.Stroke(thumb, border, 0, 1.5)
		})
		if label != "" {
			cb.labelTxt = ui.Text(c, label).
				Font(t.Typography.Sans).
				FontSize(t.Typography.ControlSize).
				TextColor(t.Palette.Text)
		}
	})
	cb.sync()
	return cb
}

func (cb *CheckBuilder) sync() {
	pal := cb.tok.Palette
	cb.el.Disabled(cb.disabled).FocusRingColor(pal.Accent)
	if cb.disabled {
		cb.el.Cursor(ui.CursorDefault)
	} else {
		cb.el.Cursor(ui.CursorPointer)
	}
	if cb.label != "" {
		fg := pal.Text
		if cb.disabled {
			fg = pal.TextMuted
		}
		cb.labelTxt.TextColor(fg)
	}
}

func (cb *CheckBuilder) Disabled(on bool) *CheckBuilder {
	cb.disabled = on
	cb.sync()
	return cb
}

func (cb *CheckBuilder) Tokens(t theme.Tokens) *CheckBuilder {
	cb.tok = t
	cb.sync()
	return cb
}

// Changed toggles *checked when clicked (respecting Disabled) and returns true if toggled.
func (cb *CheckBuilder) Changed() bool {
	if cb.disabled || cb.changed {
		return cb.changed
	}
	if cb.el.Clicked() {
		*cb.checked = !*cb.checked
		cb.el.Checked(*cb.checked)
		cb.changed = true
		return true
	}
	return false
}

func (cb *CheckBuilder) Element() ui.Element { return cb.el }
