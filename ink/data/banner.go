package data

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// DisplayBannerBuilder configures the borderless, shadowless FusedInnerEdge display plate.
type DisplayBannerBuilder struct {
	c        *ui.Context
	tok      theme.Tokens
	title    string
	subtitle string
	action   string
	onAction func()
	height   float32
	angleDeg float32
}

// DisplayBanner creates a v2.0 non-semantic printmaking display plate builder.
func DisplayBanner(c *ui.Context, title string) *DisplayBannerBuilder {
	return &DisplayBannerBuilder{
		c:        c,
		tok:      theme.FromUI(c),
		title:    title,
		height:   84,
		angleDeg: 10,
	}
}

func (db *DisplayBannerBuilder) Subtitle(s string) *DisplayBannerBuilder { db.subtitle = s; return db }
func (db *DisplayBannerBuilder) Action(label string, onClick func()) *DisplayBannerBuilder {
	db.action = label
	db.onAction = onClick
	return db
}
func (db *DisplayBannerBuilder) Height(h float32) *DisplayBannerBuilder   { db.height = h; return db }
func (db *DisplayBannerBuilder) Angle(deg float32) *DisplayBannerBuilder  { db.angleDeg = deg; return db }
func (db *DisplayBannerBuilder) Tokens(t theme.Tokens) *DisplayBannerBuilder { db.tok = t; return db }

// Render emits the banner and returns true if its trailing action chip was clicked this frame.
func (db *DisplayBannerBuilder) Render() bool {
	c := db.c
	t := db.tok
	pal := t.Palette
	h := db.height
	if h <= 0 {
		h = 84
	}
	deg := db.angleDeg
	if deg == 0 {
		deg = 10
	}
	clicked := false

	banner := ui.Row(c).
		FillWidth().
		Height(h).
		Padding(0, t.Space(7)).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween)

	px, py, over := banner.PointerPosition()
	banner.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, pal.Surface, 0)
		vfx.DrawFusedHalftone(p, r, vfx.FusedOptions{
			Pitch:     2.6,
			AngleDeg:  deg,
			Density:   1.22,
			Color:     pal.Text,
			Mode:      vfx.FusedInnerEdge,
			EdgeWidth: 24,
		})
		if over {
			p.Clip(r, 0, func() {
				vfx.DrawRadialGlowAt(p, r, t.Metrics.CellSize, px, py, 1.65, 0.56, false,
					ui.RGBA(pal.Surface.R, pal.Surface.G, pal.Surface.B, 0.66), ui.Color{})
			})
		}
	}).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			if db.title != "" {
				haloText(c, db.title, t, pal.Surface, ui.RGBA(pal.Text.R, pal.Text.G, pal.Text.B, 0.88), 22, true, true)
			}
			if db.subtitle != "" {
				haloText(c, db.subtitle, t, pal.Surface.Mix(pal.Text, 0.25), ui.RGBA(pal.Text.R, pal.Text.G, pal.Text.B, 0.80), 10, false, false)
			}
		})

		if db.action != "" {
			chip := ui.ButtonBase(c.Key("banner-action")).
				Role(ui.RoleButton).
				Label(db.action).
				Padding(t.Space(2), t.Space(4.5)).
				AlignItems(ui.Center).
				Cursor(ui.CursorPointer).
				FocusRingColor(pal.Accent).
				FocusRingOffset(2)
			hov := chip.Hovered()
			prs := chip.Pressed()
			if chip.Clicked() {
				clicked = true
				if db.onAction != nil {
					db.onAction()
				}
			}
			if prs {
				chip.Translate(0, 1.5)
			}
			chip.Draw(func(p *ui.Painter, r ui.Rect) {
				bg := pal.Accent
				if hov {
					bg = pal.AccentHover
				}
				if prs {
					bg = pal.AccentPressed
				}
				p.Fill(r, bg, 0)
			}).Children(func() {
				ui.Text(c, db.action).
					Font(t.Typography.Mono).
					FontWeight(700).
					FontSize(t.Typography.CaptionSize).
					LetterSpacing(0.8).
					TextColor(pal.AccentText).
					SingleLine()
			})
		}
	})

	return clicked
}

func haloText(c *ui.Context, label string, t theme.Tokens, fg, halo ui.Color, size float32, serif, bold bool) {
	style := func(el ui.Element, col ui.Color) {
		el.FontSize(size).TextColor(col).SingleLine()
		if serif {
			el.Font(t.Typography.Serif)
		} else {
			el.Font(t.Typography.Sans)
		}
		if bold {
			el.Bold()
		}
	}
	ui.Box(c).AlignItems(ui.Start).Justify(ui.Start).Children(func() {
		style(ui.Text(c.Key("sz-"+label), label), ui.RGBA(0, 0, 0, 0))
		offsets := [][2]float32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
		for i, off := range offsets {
			style(ui.Text(c.Key(fmt.Sprintf("hl-%d-%s", i, label)), label).Absolute().Left(off[0]).Top(off[1]), halo)
		}
		style(ui.Text(c.Key("fg-"+label), label).Absolute().Left(0).Top(0), fg)
	})
}
