package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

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
	if open == nil || !*open {
		return ui.Box(c)
	}
	var p DrawerProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics
	w := p.Width
	if w <= 0 {
		w = 380
	}
	if c.Shortcut(0, ui.KeyEscape) {
		*open = false
		return ui.Box(c)
	}

	scrim := ui.Row(c.Key("ink-drawer-scrim")).
		Absolute().Top(0).Left(0).Right(0).Bottom(0).
		ZIndex(190).
		Background(pal.Scrim)
	if p.Side == DrawerRight {
		scrim.Justify(ui.End)
	} else {
		scrim.Justify(ui.Start)
	}

	scrim.Children(func() {
		hit := ui.ButtonBase(c.Key("ink-drawer-backdrop-hit")).
			Absolute().Top(0).Left(0).Right(0).Bottom(0).
			ZIndex(0).
			Label("Dismiss drawer")
		if hit.Clicked() {
			*open = false
		}

		edgeCol := pal.Border
		if pal.Dark {
			edgeCol = pal.BorderSubtle
		}
		bwL, bwR := m.BorderDefault, float32(0)
		if p.Side == DrawerLeft {
			bwL, bwR = 0, m.BorderDefault
		}

		sheet := ui.Column(c.Key("ink-drawer-panel")).
			ZIndex(1).
			Width(w).
			MaxWidthPercent(90).
			FillHeight().
			Role(ui.RoleDialog).
			Label(p.Title).
			Draw(func(painter *ui.Painter, r ui.Rect) {
				vfx.DrawElevationShadow(painter, r, theme.ElevationLG, t)
				painter.Fill(r, pal.Surface, 0)
				if p.Side == DrawerLeft {
					painter.Line(r.X+r.W-bwR*0.5, r.Y, r.X+r.W-bwR*0.5, r.Y+r.H, bwR, edgeCol)
				} else {
					painter.Line(r.X+bwL*0.5, r.Y, r.X+bwL*0.5, r.Y+r.H, bwL, edgeCol)
				}
			})

		sheet.Children(func() {
			ui.Row(c).
				FillWidth().
				Padding(t.Space(3.5), t.Space(4)).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				BorderWidth(0, 0, m.BorderDefault, 0).
				BorderColor(pal.Border).
				Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						if p.IndexLabel != "" {
							ui.Text(c, p.IndexLabel).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).LetterSpacing(0.6).TextColor(pal.TextMuted)
						}
						ui.Text(c, p.Title).Font(t.Typography.Sans).FontSize(t.Typography.SectionSize).FontWeight(600).TextColor(pal.Text)
					})
					if actions.IconButton(c.Key("drawer-close"), lucide.X(), "Close drawer", actions.ButtonProps{Variant: actions.Ghost, Tokens: &t}).Clicked() {
						*open = false
					}
				})

			ui.Scroll(c).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Padding(t.Space(4)).Gap(t.Space(3)).AlignItems(ui.Start).Children(body)
			})

			if p.Footer != nil {
				ui.Row(c).
					FillWidth().
					Padding(t.Space(3), t.Space(4)).
					Justify(ui.End).
					AlignItems(ui.Center).
					Gap(t.Space(2.5)).
					BorderWidth(m.BorderDefault, 0, 0, 0).
					BorderColor(pal.Border).
					Children(p.Footer)
			}
		})
	})

	return scrim
}
