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

// DividerProps configures optional properties for Divider.
type DividerProps struct {
	Style  DividerStyle
	Label  string
	Tokens *theme.Tokens
}

// Divider creates a horizontal editorial rule returning its native ui.Element.
func Divider(c *ui.Context, props ...DividerProps) ui.Element {
	var p DividerProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	if p.Label != "" {
		return ui.Row(c).
			Role(ui.RoleSeparator).
			FillWidth().
			AlignItems(ui.Center).
			Gap(t.Space(2.5)).
			Children(func() {
				drawLineBox(c, t, p.Style, true)
				ui.Text(c, p.Label).
					Font(t.Typography.Mono).
					FontSize(t.Typography.MicroSize).
					FontWeight(600).
					LetterSpacing(0.8).
					SingleLine().
					TextColor(pal.TextMuted)
				drawLineBox(c, t, p.Style, true)
			})
	}
	return drawLineBox(c, t, p.Style, false).Role(ui.RoleSeparator)
}

func drawLineBox(c *ui.Context, t theme.Tokens, style DividerStyle, grow bool) ui.Element {
	pal := t.Palette
	b := ui.Box(c).Height(1)
	if grow {
		b.Grow(1)
	} else {
		b.FillWidth()
	}
	b.Draw(func(painter *ui.Painter, r ui.Rect) {
		y := r.Y + 0.5
		switch style {
		case DividerDashed:
			for x := r.X; x < r.X+r.W; x += 9 {
				x2 := min(x+5, r.X+r.W)
				painter.Line(x, y, x2, y, t.Metrics.BorderThin, pal.Divider)
			}
		case DividerPerforated:
			for x := r.X; x < r.X+r.W; x += 6 {
				x2 := min(x+2, r.X+r.W)
				painter.Line(x, y, x2, y, t.Metrics.BorderThin, pal.TextMuted.Mix(pal.Background, 0.35))
			}
		default:
			painter.Line(r.X, y, r.X+r.W, y, t.Metrics.BorderThin, pal.Divider)
		}
	})
	return b
}
