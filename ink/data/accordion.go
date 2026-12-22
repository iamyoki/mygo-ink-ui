package data

import (
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// AccordionItem defines one collapsible section inside an Accordion.
type AccordionItem struct {
	Title string
	Open  *bool
	Body  func()
}

// AccordionProps configures optional properties for Accordion.
type AccordionProps struct {
	Borderless bool // Hides the outer frame border (useful inside Cards or panels)
	Tokens     *theme.Tokens
}

// Accordion renders a sharp 0px collapsible section stack backed by MyGo's native ui.AccordionBase.
// Following MyGo's native style, expanded sections share one clean surface with no divider between
// trigger and body; separators appear only between adjacent items.
func Accordion(c *ui.Context, items []AccordionItem, props ...AccordionProps) ui.Element {
	var p AccordionProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics

	acc := ui.AccordionBase(c)
	root := acc.Root.FillWidth().Background(pal.Surface)
	if !p.Borderless {
		root.Border(m.BorderDefault, pal.Border)
		if pal.Dark {
			root.DrawOver(func(painter *ui.Painter, r ui.Rect) {
				painter.Stroke(ui.Rect{X: r.X + m.BorderDefault, Y: r.Y + m.BorderDefault, W: max(0, r.W-m.BorderDefault*2), H: max(0, r.H-m.BorderDefault*2)}, pal.BorderSubtle, 0, 1)
			})
		}
	}

	root.Children(func() {
		for i, item := range items {
			it := item
			if it.Open == nil {
				continue
			}
			sec := acc.Item(it.Open)
			isOpen := *it.Open

			var topBorder float32
			if i > 0 {
				topBorder = m.BorderDefault
			}

			trig := sec.Trigger.
				FillWidth().
				Padding(11, 14).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Cursor(ui.CursorPointer).
				BorderWidth(topBorder, 0, 0, 0).
				BorderColor(pal.Border).
				FocusRingColor(pal.Accent)
			if trig.Hovered() {
				trig.Background(pal.SurfaceHover)
			}

			trig.Children(func() {
				ui.Text(c, it.Title).
					Font(t.Typography.Sans).
					FontSize(t.Typography.ControlSize).
					FontWeight(600).
					TextColor(pal.Text).
					SingleLine()
				ic := lucide.ChevronDown()
				if isOpen {
					ic = lucide.ChevronUp()
				}
				ui.Icon(c, ic).Size(14, 14).TextColor(pal.TextMuted)
			})

			sec.Panel(func() {
				ui.Column(c).FillWidth().Padding(0, 14, 14, 14).Gap(t.Space(2)).Children(it.Body)
			})
		}
	})

	return root
}
