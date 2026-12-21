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

type btnState struct {
	tok      theme.Tokens
	variant  Variant
	disabled bool
	compact  bool
	active   bool
	label    string
	a11y     string
	iconSVG  *ui.SVG
}

// ButtonBuilder configures and exposes events for a flat 0px print button.
// It emits the element immediately so callers never need a trailing .Build().
type ButtonBuilder struct {
	el       ui.Element
	st       *btnState
	labelTxt ui.Element
	iconBox  ui.Element
	row      ui.Element
	iconOnly bool
}

// Button creates a sharp 0px flat print button reading tokens from theme.FromUI(c).
func Button(c *ui.Context, label string) *ButtonBuilder {
	t := theme.FromUI(c)
	st := &btnState{
		tok:     t,
		variant: Secondary,
		label:   label,
		a11y:    label,
	}
	el := ui.ButtonBase(c).
		Role(ui.RoleButton).
		Label(label).
		Cursor(ui.CursorPointer).
		Padding(7, 14).
		FocusRingColor(t.Palette.Accent).
		FocusRingOffset(2).
		AlignItems(ui.Center).
		Justify(ui.Center)

	b := &ButtonBuilder{el: el, st: st}

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		b.paint(p, r)
	})

	el.Children(func() {
		b.row = ui.Row(c).Gap(6).AlignItems(ui.Center)
		b.row.Children(func() {
			b.iconBox = ui.Box(c).Size(0, 0).Draw(func(p *ui.Painter, r ui.Rect) {
				if st.iconSVG == nil || r.W <= 0 || r.H <= 0 {
					return
				}
				p.Icon(st.iconSVG, r, b.currentFG())
			})
			if label != "" {
				b.labelTxt = ui.Text(c, label).
					Font(t.Typography.Sans).
					FontSize(t.Typography.ControlSize).
					FontWeight(500).
					SingleLine().
					TextColor(t.Palette.Text)
			}
		})
	})

	b.sync()
	return b
}

// IconButton creates a compact square icon-only button with required accessibility label.
func IconButton(c *ui.Context, ic *ui.SVG, label string) *ButtonBuilder {
	b := Button(c, "")
	b.iconOnly = true
	b.st.iconSVG = ic
	b.st.a11y = label
	b.st.compact = true
	b.el.Label(label).Padding(6)
	b.sync()
	return b
}

func (b *ButtonBuilder) currentColors() (bg, fg, border ui.Color, bw float32, hovered, pressed bool) {
	st := b.st
	pal := st.tok.Palette
	m := st.tok.Metrics
	hovered = b.el.Hovered() && !st.disabled
	pressed = (b.el.Pressed() || st.active) && !st.disabled

	bg = pal.Control
	fg = pal.Text
	border = pal.Border
	bw = m.BorderDefault

	switch st.variant {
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

	if st.disabled {
		// Unmistakable inactive gray: soften fill, border, and text together (no diagonal hatch).
		mutedText := pal.TextMuted.Mix(pal.SurfaceSunken, 0.34)
		mutedBorder := pal.Divider
		switch st.variant {
		case Primary:
			tinted := pal.Accent.Mix(pal.SurfaceSunken, 0.80)
			if pal.Dark {
				tinted = pal.Accent.Mix(pal.SurfaceSunken, 0.72)
			}
			return tinted, pal.TextMuted.Mix(pal.Accent, 0.16), pal.Divider.Mix(pal.Accent, 0.22), bw, false, false
		case Danger:
			tinted := pal.Danger.Mix(pal.SurfaceSunken, 0.82)
			if pal.Dark {
				tinted = pal.Danger.Mix(pal.SurfaceSunken, 0.74)
			}
			return tinted, pal.TextMuted.Mix(pal.Danger, 0.16), pal.Divider.Mix(pal.Danger, 0.20), bw, false, false
		case Ghost:
			return pal.SurfaceSunken.Mix(pal.Surface, 0.35), mutedText, ui.Transparent, 0, false, false
		case Link:
			return ui.Transparent, mutedText, ui.Transparent, 0, false, false
		default:
			return pal.SurfaceSunken, mutedText, mutedBorder, bw, false, false
		}
	}

	switch st.variant {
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
		if st.active {
			bg = pal.Inverse
			fg = pal.InverseText
		} else if pressed {
			bg = pal.SurfacePressed
		}
	case Link:
		if pressed {
			fg = pal.AccentPressed
		} else if hovered {
			fg = pal.AccentHover
		}
	}
	return bg, fg, border, bw, hovered, pressed
}

func (b *ButtonBuilder) currentFG() ui.Color {
	_, fg, _, _, _, _ := b.currentColors()
	return fg
}

func (b *ButtonBuilder) paint(p *ui.Painter, r ui.Rect) {
	st := b.st
	pal := st.tok.Palette
	m := st.tok.Metrics
	bg, _, border, bw, hovered, _ := b.currentColors()

	if bg.A > 0 {
		if !st.disabled && (st.variant == Primary || st.variant == Danger) {
			vfx.DrawRisographWash(p, r, 0, bg, 0.032, true)
		} else {
			p.Fill(r, bg, 0)
		}
	}
	if st.variant == Ghost && hovered && !st.active && !st.disabled {
		vfx.DrawHalftone(p, r, vfx.HalftoneOptions{
			Spacing: 2.8,
			Density: 0.16,
			Color:   pal.HalftoneInk,
			Mode:    vfx.HalftoneUniform,
		})
	}
	if st.disabled && bw == 0 && st.variant != Link {
		p.Stroke(r, pal.Divider, 0, m.BorderThin)
	}
	if bw > 0 && border.A > 0 {
		if pal.ControlRim.A > 0 && st.variant == Secondary && !st.disabled {
			inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
			p.Stroke(inner, pal.ControlRim, 0, 1)
		}
		p.Stroke(r, border, 0, bw)
	}
}

func (b *ButtonBuilder) sync() {
	st := b.st
	t := st.tok
	_, fg, _, _, _, pressed := b.currentColors()

	b.el.Disabled(st.disabled).
		Label(st.a11y).
		FocusRingColor(t.Palette.Accent)
	if st.disabled {
		b.el.Cursor(ui.CursorDefault)
	} else {
		b.el.Cursor(ui.CursorPointer)
	}
	if !b.iconOnly {
		if st.variant == Link {
			b.el.Padding(4, 2)
		} else if st.compact {
			b.el.Padding(5, 10)
		} else {
			b.el.Padding(7, 14)
		}
	}
	if pressed && st.variant != Ghost && st.variant != Link && !st.active {
		b.el.Translate(0, 0.5)
	} else {
		b.el.Translate(0, 0)
	}
	if st.iconSVG != nil && st.label != "" {
		b.row.Gap(6)
	} else {
		b.row.Gap(0)
	}
	if st.iconSVG != nil {
		sz := float32(14)
		if st.compact && st.label != "" {
			sz = 12
		} else if st.label == "" {
			sz = 15
		}
		b.iconBox.Size(sz, sz)
	} else {
		b.iconBox.Size(0, 0)
	}
	if st.label != "" {
		fs := t.Typography.ControlSize
		if st.compact {
			fs = t.Typography.CaptionSize
		}
		b.labelTxt.Translate(0, 0)
		b.labelTxt.Font(t.Typography.Sans).FontSize(fs).FontWeight(500).TextColor(fg)
		if st.variant == Link && b.el.Hovered() && !st.disabled {
			b.labelTxt.BorderWidth(0, 0, 1, 0).BorderColor(fg)
		} else {
			b.labelTxt.BorderWidth(0, 0, 0, 0)
		}
	}
}

func (b *ButtonBuilder) Variant(v Variant) *ButtonBuilder { b.st.variant = v; b.sync(); return b }
func (b *ButtonBuilder) Primary() *ButtonBuilder          { return b.Variant(Primary) }
func (b *ButtonBuilder) Secondary() *ButtonBuilder        { return b.Variant(Secondary) }
func (b *ButtonBuilder) Ghost() *ButtonBuilder            { return b.Variant(Ghost) }
func (b *ButtonBuilder) Danger() *ButtonBuilder           { return b.Variant(Danger) }
func (b *ButtonBuilder) Link() *ButtonBuilder             { return b.Variant(Link) }
func (b *ButtonBuilder) Compact() *ButtonBuilder          { b.st.compact = true; b.sync(); return b }
func (b *ButtonBuilder) CompactSet(on bool) *ButtonBuilder {
	b.st.compact = on
	b.sync()
	return b
}
func (b *ButtonBuilder) Disabled(on bool) *ButtonBuilder { b.st.disabled = on; b.sync(); return b }
func (b *ButtonBuilder) Active(on bool) *ButtonBuilder   { b.st.active = on; b.sync(); return b }
func (b *ButtonBuilder) Icon(ic *ui.SVG) *ButtonBuilder {
	b.st.iconSVG = ic
	b.sync()
	return b
}
func (b *ButtonBuilder) Label(s string) *ButtonBuilder { b.st.a11y = s; b.sync(); return b }
func (b *ButtonBuilder) Tokens(t theme.Tokens) *ButtonBuilder {
	b.st.tok = t
	b.sync()
	return b
}

func (b *ButtonBuilder) Clicked() bool       { return b.el.Clicked() }
func (b *ButtonBuilder) Hovered() bool       { return b.el.Hovered() }
func (b *ButtonBuilder) Pressed() bool       { return b.el.Pressed() }
func (b *ButtonBuilder) Element() ui.Element { return b.el }
