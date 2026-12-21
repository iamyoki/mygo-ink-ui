package data

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// BadgeVariant selects the restrained ink treatment of a compact label chip.
type BadgeVariant uint8

const (
	BadgeTag BadgeVariant = iota
	BadgeInverse
	BadgeStamp
	BadgeSuccess
	BadgeWarning
	BadgeDanger
)

// BadgeProps configures optional properties for Badge.
type BadgeProps struct {
	Variant BadgeVariant
	Tokens  *theme.Tokens
}

// Badge creates a sharp 0px monospace tag, inverse chip, or proof stamp.
func Badge(c *ui.Context, label string, props ...BadgeProps) ui.Element {
	var p BadgeProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette

	bg := pal.SurfaceSunken
	fg := pal.Text
	border := pal.Border
	bw := t.Metrics.BorderThin
	dbl := false

	switch p.Variant {
	case BadgeTag:
		if pal.Dark {
			border = pal.BorderSubtle
		}
	case BadgeInverse:
		bg = pal.Inverse
		fg = pal.InverseText
		border = pal.Inverse
	case BadgeStamp:
		bg = ui.Transparent
		fg = pal.Stamp
		border = pal.Stamp
		bw = 1.5
		dbl = true
	case BadgeSuccess:
		bg = pal.Success.Mix(pal.Surface, 0.88)
		fg = pal.Success
		border = pal.Success
	case BadgeWarning:
		bg = pal.Warning.Mix(pal.Surface, 0.88)
		fg = pal.Warning
		border = pal.Warning
	case BadgeDanger:
		bg = pal.Danger.Mix(pal.Surface, 0.88)
		fg = pal.Danger
		border = pal.Danger
	}

	padV, padH := float32(3), float32(7)
	if dbl {
		padV, padH = 4, 9
	}

	return ui.Row(c).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Padding(padV, padH).
		Draw(func(painter *ui.Painter, r ui.Rect) {
			if bg.A > 0 {
				painter.Fill(r, bg, 0)
			}
			painter.Stroke(r, border, 0, bw)
			if dbl {
				inner := ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}
				painter.Stroke(inner, border, 0, 0.75)
			}
		}).
		Children(func() {
			ui.Text(c, label).
				Font(t.Typography.Mono).
				FontSize(t.Typography.MicroSize).
				FontWeight(600).
				FontFeatures("tnum").
				LetterSpacing(0.5).
				SingleLine().
				TextColor(fg)
		})
}
