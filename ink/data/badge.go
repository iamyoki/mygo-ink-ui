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

type badgeState struct {
	tok     theme.Tokens
	variant BadgeVariant
}

// BadgeBuilder configures a sharp 0px monospace tag, inverse chip, or proof stamp.
type BadgeBuilder struct {
	el  ui.Element
	st  *badgeState
	txt ui.Element
}

// Badge creates a sharp 0px monospace badge reading tokens from theme.FromUI(c).
func Badge(c *ui.Context, label string) *BadgeBuilder {
	t := theme.FromUI(c)
	st := &badgeState{tok: t, variant: BadgeTag}
	b := &BadgeBuilder{st: st}

	b.el = ui.Row(c).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Padding(3, 7).
		Draw(func(p *ui.Painter, r ui.Rect) {
			bg, _, border, bw, dbl := b.colors()
			if bg.A > 0 {
				p.Fill(r, bg, 0)
			}
			p.Stroke(r, border, 0, bw)
			if dbl {
				inner := ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: r.W - 5, H: r.H - 5}
				p.Stroke(inner, border, 0, 0.75)
			}
		})
	b.el.Children(func() {
		b.txt = ui.Text(c, label).
			Font(t.Typography.Mono).
			FontSize(t.Typography.MicroSize).
			FontWeight(600).
			FontFeatures("tnum").
			LetterSpacing(0.5).
			SingleLine().
			TextColor(t.Palette.Text)
	})
	b.sync()
	return b
}

func (b *BadgeBuilder) colors() (bg, fg, border ui.Color, bw float32, dbl bool) {
	pal := b.st.tok.Palette
	bg = pal.SurfaceSunken
	fg = pal.Text
	border = pal.Border
	bw = b.st.tok.Metrics.BorderThin
	switch b.st.variant {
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
	return bg, fg, border, bw, dbl
}

func (b *BadgeBuilder) sync() {
	_, fg, _, _, dbl := b.colors()
	if dbl {
		b.el.Padding(4, 9)
	} else {
		b.el.Padding(3, 7)
	}
	b.txt.TextColor(fg)
}

func (b *BadgeBuilder) Variant(v BadgeVariant) *BadgeBuilder { b.st.variant = v; b.sync(); return b }
func (b *BadgeBuilder) Tag() *BadgeBuilder                   { return b.Variant(BadgeTag) }
func (b *BadgeBuilder) Inverse() *BadgeBuilder               { return b.Variant(BadgeInverse) }
func (b *BadgeBuilder) Stamp() *BadgeBuilder                 { return b.Variant(BadgeStamp) }
func (b *BadgeBuilder) Success() *BadgeBuilder               { return b.Variant(BadgeSuccess) }
func (b *BadgeBuilder) Warning() *BadgeBuilder               { return b.Variant(BadgeWarning) }
func (b *BadgeBuilder) Danger() *BadgeBuilder                { return b.Variant(BadgeDanger) }
func (b *BadgeBuilder) Tokens(t theme.Tokens) *BadgeBuilder  { b.st.tok = t; b.sync(); return b }
func (b *BadgeBuilder) Element() ui.Element                  { return b.el }
