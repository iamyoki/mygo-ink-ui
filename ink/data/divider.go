package data

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// DividerStyle selects rule line aesthetics.
type DividerStyle uint8

const (
	DividerSolid DividerStyle = iota
	DividerDashed
	DividerPerforated
)

// DividerBuilder configures a horizontal editorial rule or perforated line.
type DividerBuilder struct {
	c     *ui.Context
	tok   theme.Tokens
	style DividerStyle
	label string
}

// Divider creates a horizontal editorial rule reading tokens from theme.FromUI(c).
func Divider(c *ui.Context) *DividerBuilder {
	t := theme.FromUI(c)
	return &DividerBuilder{c: c, tok: t, style: DividerSolid}
}

func (d *DividerBuilder) Style(s DividerStyle) *DividerBuilder { d.style = s; return d }
func (d *DividerBuilder) Solid() *DividerBuilder               { d.style = DividerSolid; return d }
func (d *DividerBuilder) Dashed() *DividerBuilder              { d.style = DividerDashed; return d }
func (d *DividerBuilder) Perforated() *DividerBuilder          { d.style = DividerPerforated; return d }
func (d *DividerBuilder) Label(s string) *DividerBuilder       { d.label = s; return d }
func (d *DividerBuilder) Tokens(t theme.Tokens) *DividerBuilder {
	d.tok = t
	return d
}

// Render emits the divider element. Call this when using Divider as a standalone statement.
func (d *DividerBuilder) Render() ui.Element {
	c := d.c
	t := d.tok
	pal := t.Palette
	if d.label != "" {
		return ui.Row(c).
			Role(ui.RoleSeparator).
			FillWidth().
			AlignItems(ui.Center).
			Gap(t.Space(2.5)).
			Children(func() {
				drawLineBox(c, t, d.style, true)
				ui.Text(c, d.label).
					Font(t.Typography.Mono).
					FontSize(t.Typography.MicroSize).
					FontWeight(600).
					LetterSpacing(0.8).
					SingleLine().
					TextColor(pal.TextMuted)
				drawLineBox(c, t, d.style, true)
			})
	}
	return drawLineBox(c, t, d.style, false).Role(ui.RoleSeparator)
}

func drawLineBox(c *ui.Context, t theme.Tokens, style DividerStyle, grow bool) ui.Element {
	pal := t.Palette
	b := ui.Box(c).Height(1)
	if grow {
		b.Grow(1)
	} else {
		b.FillWidth()
	}
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		y := r.Y + 0.5
		switch style {
		case DividerDashed:
			for x := r.X; x < r.X+r.W; x += 9 {
				x2 := min(x+5, r.X+r.W)
				p.Line(x, y, x2, y, t.Metrics.BorderThin, pal.Divider)
			}
		case DividerPerforated:
			for x := r.X; x < r.X+r.W; x += 6 {
				x2 := min(x+2, r.X+r.W)
				p.Line(x, y, x2, y, t.Metrics.BorderThin, pal.TextMuted.Mix(pal.Background, 0.35))
			}
		default:
			p.Line(r.X, y, r.X+r.W, y, t.Metrics.BorderThin, pal.Divider)
		}
	})
	return b
}
