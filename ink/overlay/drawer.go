package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// DrawerSide controls which edge the drawer docks against.
type DrawerSide uint8

const (
	DrawerRight DrawerSide = iota
	DrawerLeft
)

// DrawerProps configures optional properties for Drawer.
type DrawerProps struct {
	Title      string
	IndexLabel string
	Width      float32 // Defaults to 380
	Side       DrawerSide
	Footer     func()
	Tokens     *theme.Tokens
}

// Drawer renders an edge-anchored side-sheet drawer when *open is true.
func Drawer(c *ui.Context, open *bool, body func(), props ...DrawerProps) ui.Element {
	var p DrawerProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics
	w := p.Width
	if w <= 0 {
		w = 380
	}

	return renderDialogShell(c, open, t, dialogShellConfig{
		KeyPrefix:    "ink-drawer",
		ZIndex:       190,
		Title:        p.Title,
		IndexLabel:   p.IndexLabel,
		ShowClose:    true,
		CloseLabel:   "Close drawer",
		DismissLabel: "Dismiss drawer",
		HeaderPadV:   t.Space(3.5),
		ScrollBody:   true,
		ConfigureRoot: func(scrim ui.Element) {
			if p.Side == DrawerRight {
				scrim.Justify(ui.End)
			} else {
				scrim.Justify(ui.Start)
			}
		},
		StylePanel: func(panel ui.Element) {
			edgeCol := pal.Border
			if pal.Dark {
				edgeCol = pal.BorderSubtle
			}
			bwL, bwR := m.BorderDefault, float32(0)
			if p.Side == DrawerLeft {
				bwL, bwR = 0, m.BorderDefault
			}
			panel.Width(w).MaxWidthPercent(90).FillHeight().
				BorderWidth(0, bwR, 0, bwL).
				BorderColor(edgeCol)
			chrome.ApplyFloating(panel, t, chrome.FloatingOptions{
				Elevation:   theme.ElevationLG,
				SkipBorder:  true,
				SkipDarkRim: true,
			})
		},
		Body:   body,
		Footer: p.Footer,
	})
}
