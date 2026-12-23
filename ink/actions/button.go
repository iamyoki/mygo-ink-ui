package actions

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// Variant selects the ink hierarchy of a flat 0px print button.
type Variant uint8

const (
	Secondary Variant = iota
	Primary
	Ghost
	Danger
	Link
)

// ButtonProps configures optional properties for Button, IconButton, and ToggleButton.
type ButtonProps struct {
	Variant  Variant
	Compact  bool
	Disabled bool
	Active   bool
	Icon     *ui.SVG
	Label    string // Optional accessibility label override (defaults to button text)
	Tokens   *theme.Tokens
}

// Button creates a sharp 0px flat print button returning its native ui.Element.
func Button(c *ui.Context, label string, props ...ButtonProps) ui.Element {
	var p ButtonProps
	if len(props) > 0 {
		p = props[0]
	}
	return buildButton(c, label, false, p)
}

// IconButton creates a compact square icon-only button returning its native ui.Element.
func IconButton(c *ui.Context, ic *ui.SVG, label string, props ...ButtonProps) ui.Element {
	var p ButtonProps
	if len(props) > 0 {
		p = props[0]
	}
	p.Icon = ic
	if p.Label == "" {
		p.Label = label
	}
	p.Compact = true
	return buildButton(c, "", true, p)
}

// ToggleButton creates a toolbar-style icon toggle button (active inverted surface)
// that flips *active automatically on click when active is non-nil.
func ToggleButton(c *ui.Context, ic *ui.SVG, label string, active *bool, props ...ButtonProps) ui.Element {
	var p ButtonProps
	if len(props) > 0 {
		p = props[0]
	}
	p.Variant = Ghost
	p.Icon = ic
	if p.Label == "" {
		p.Label = label
	}
	p.Compact = true
	isActive := active != nil && *active
	p.Active = isActive

	el := buildButton(c, "", true, p)
	el.Checked(isActive)
	if active != nil && !p.Disabled && el.Clicked() {
		*active = !*active
	}
	return el
}

func buttonColors(t theme.Tokens, p ButtonProps, hovered, pressed bool) (bg, fg, border ui.Color, bw float32) {
	pal := t.Palette
	m := t.Metrics

	bg = pal.Control
	fg = pal.Text
	border = pal.Border
	bw = m.BorderDefault

	switch p.Variant {
	case Primary:
		bg = pal.Accent
		fg = pal.AccentText
	case Danger:
		bg = pal.Danger
		fg = pal.DangerText
	case Ghost:
		bg = ui.Transparent
		border = ui.Transparent
		bw = 0
	case Link:
		bg = ui.Transparent
		fg = pal.Accent
		border = ui.Transparent
		bw = 0
	}

	if p.Disabled {
		mutedText := pal.TextMuted.Mix(pal.SurfaceSunken, 0.34)
		switch p.Variant {
		case Primary:
			tinted := pal.Accent.Mix(pal.SurfaceSunken, 0.80)
			if pal.Dark {
				tinted = pal.Accent.Mix(pal.SurfaceSunken, 0.72)
			}
			return tinted, pal.TextMuted.Mix(pal.Accent, 0.16), pal.Divider.Mix(pal.Accent, 0.22), bw
		case Danger:
			tinted := pal.Danger.Mix(pal.SurfaceSunken, 0.82)
			if pal.Dark {
				tinted = pal.Danger.Mix(pal.SurfaceSunken, 0.74)
			}
			return tinted, pal.TextMuted.Mix(pal.Danger, 0.16), pal.Divider.Mix(pal.Danger, 0.20), bw
		case Ghost:
			return pal.SurfaceSunken.Mix(pal.Surface, 0.35), mutedText, ui.Transparent, 0
		case Link:
			return ui.Transparent, mutedText, ui.Transparent, 0
		default:
			return pal.SurfaceSunken, mutedText, pal.Divider, bw
		}
	}

	// Active is a persistent, high-contrast selected state shared with
	// Segmented and ToggleButton: an inverse plate with inverse text rather
	// than the transient pressed surface color.
	if p.Active {
		if p.Variant == Link {
			fg = pal.AccentPressed
			return bg, fg, border, bw
		}
		bg = pal.Inverse
		fg = pal.InverseText
		if p.Variant == Ghost {
			border = ui.Transparent
			bw = 0
		}
		return bg, fg, border, bw
	}

	switch p.Variant {
	case Primary:
		if pressed {
			bg = pal.AccentPressed
		} else if hovered {
			bg = pal.AccentHover
		}
	case Secondary:
		if pressed {
			bg = pal.ControlPressed
		} else if hovered {
			bg = pal.ControlHover
		}
	case Danger:
		if pressed {
			bg = pal.DangerPressed
		} else if hovered {
			bg = pal.DangerHover
		}
	case Ghost:
		if pressed {
			bg = pal.SurfacePressed
		}
	case Link:
		if pressed {
			fg = pal.AccentPressed
		} else if hovered {
			fg = pal.AccentHover
		}
	}
	return bg, fg, border, bw
}

func buildButton(c *ui.Context, label string, iconOnly bool, p ButtonProps) ui.Element {
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	a11y := p.Label
	if a11y == "" {
		a11y = label
	}
	cur := ui.CursorPointer
	if p.Disabled {
		cur = ui.CursorDefault
	}

	el := ui.ButtonBase(c).
		Role(ui.RoleButton).
		Label(a11y).
		Disabled(p.Disabled).
		Cursor(cur).
		FocusRingColor(pal.Accent).
		FocusRingOffset(2).
		AlignItems(ui.Center).
		Justify(ui.Center)

	if iconOnly {
		el.Padding(6)
	} else if p.Variant == Link {
		el.Padding(4, 2)
	} else if p.Compact {
		el.Padding(5, 10)
	} else {
		el.Padding(7, 14)
	}

	hovered := el.Hovered() && !p.Disabled
	pressed := (el.Pressed() || p.Active) && !p.Disabled
	_, fg, _, _ := buttonColors(t, p, hovered, pressed)

	if pressed && p.Variant != Ghost && p.Variant != Link && !p.Active {
		el.Translate(0, t.Motion.PressCollapse)
	}

	el.Draw(func(painter *ui.Painter, r ui.Rect) {
		hov := el.Hovered() && !p.Disabled
		prs := (el.Pressed() || p.Active) && !p.Disabled
		bg, _, border, bw := buttonColors(t, p, hov, prs)

		if bg.A > 0 {
			if !p.Disabled && !p.Active && (p.Variant == Primary || p.Variant == Danger) {
				vfx.DrawRisographWash(painter, r, 0, bg, 0.032, true)
			} else {
				painter.Fill(r, bg, 0)
			}
		}
		if p.Variant == Ghost && hov && !p.Active && !p.Disabled {
			vfx.DrawHalftone(painter, r, vfx.HalftoneOptions{
				Spacing: 2.8,
				Density: 0.16,
				Color:   pal.HalftoneInk,
				Mode:    vfx.HalftoneUniform,
			})
		}
		if p.Disabled && bw == 0 && p.Variant != Link {
			painter.Stroke(r, pal.Divider, 0, m.BorderThin)
		}
		if bw > 0 && border.A > 0 {
			if pal.ControlRim.A > 0 && p.Variant == Secondary && !p.Disabled {
				inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
				painter.Stroke(inner, pal.ControlRim, 0, 1)
			}
			painter.Stroke(r, border, 0, bw)
		}
	})

	el.Children(func() {
		gap := float32(0)
		if p.Icon != nil && label != "" {
			gap = 6
		}
		ui.Row(c).Gap(gap).AlignItems(ui.Center).Children(func() {
			if p.Icon != nil {
				sz := float32(14)
				if p.Compact && label != "" {
					sz = 12
				} else if label == "" {
					sz = 15
				}
				ui.Box(c).Size(sz, sz).Draw(func(painter *ui.Painter, r ui.Rect) {
					hov := el.Hovered() && !p.Disabled
					prs := (el.Pressed() || p.Active) && !p.Disabled
					_, curFG, _, _ := buttonColors(t, p, hov, prs)
					painter.Icon(p.Icon, r, curFG)
				})
			}
			if label != "" {
				fs := t.Typography.BodySize
				if p.Compact {
					fs = t.Typography.CaptionSize
				}
				weight := 500
				if p.Active {
					weight = 600
				}
				txt := ui.Text(c, label).
					Font(t.Typography.Sans).
					FontSize(fs).
					FontWeight(weight).
					SingleLine().
					TextColor(fg)
				if !p.Compact {
					// Body-size line box sits 1px below the button's optical center.
					txt.Translate(0, -1)
				}
				if p.Variant == Link && (hovered || p.Active) {
					txt.BorderWidth(0, 0, 1, 0).BorderColor(fg)
				}
			}
		})
	})

	return el
}
