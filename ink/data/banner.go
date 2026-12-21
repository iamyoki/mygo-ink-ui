package data

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// DisplayBannerProps configures optional properties for DisplayBanner.
type DisplayBannerProps struct {
	Subtitle string
	Action   string
	OnAction func()
	Height   float32 // Defaults to 84
	AngleDeg float32 // Defaults to 10
	Tokens   *theme.Tokens
}

// DisplayBanner creates a borderless, shadowless FusedInnerEdge display plate.
func DisplayBanner(c *ui.Context, title string, props ...DisplayBannerProps) ui.Element {
	var p DisplayBannerProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	h := p.Height
	if h <= 0 {
		h = 84
	}
	deg := p.AngleDeg
	if deg == 0 {
		deg = 10
	}

	banner := ui.Row(c).
		FillWidth().
		Height(h).
		Padding(0, t.Space(7)).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween)

	px, py, over := banner.PointerPosition()
	banner.Draw(func(painter *ui.Painter, r ui.Rect) {
		painter.Fill(r, pal.Surface, 0)
		vfx.DrawFusedHalftone(painter, r, vfx.FusedOptions{
			Pitch:     2.6,
			AngleDeg:  deg,
			Density:   1.22,
			Color:     pal.Text,
			Mode:      vfx.FusedInnerEdge,
			EdgeWidth: 24,
		})
		if over {
			painter.Clip(r, 0, func() {
				vfx.DrawRadialGlowAt(painter, r, t.Metrics.CellSize, px, py, 1.65, 0.56, false,
					ui.RGBA(pal.Surface.R, pal.Surface.G, pal.Surface.B, 0.66), ui.Color{})
			})
		}
	}).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			if title != "" {
				haloText(c, title, t, pal.Surface, ui.RGBA(pal.Text.R, pal.Text.G, pal.Text.B, 0.88), 22, true, true)
			}
			if p.Subtitle != "" {
				haloText(c, p.Subtitle, t, pal.Surface.Mix(pal.Text, 0.25), ui.RGBA(pal.Text.R, pal.Text.G, pal.Text.B, 0.80), 10, false, false)
			}
		})

		if p.Action != "" {
			chip := ui.ButtonBase(c.Key("banner-action")).
				Role(ui.RoleButton).
				Label(p.Action).
				Padding(t.Space(2), t.Space(4.5)).
				AlignItems(ui.Center).
				Cursor(ui.CursorPointer).
				FocusRingColor(pal.Accent).
				FocusRingOffset(2)
			hov := chip.Hovered()
			prs := chip.Pressed()
			if chip.Clicked() && p.OnAction != nil {
				p.OnAction()
			}
			if prs {
				chip.Translate(0, 1.5)
			}
			chip.Draw(func(painter *ui.Painter, r ui.Rect) {
				bg := pal.Accent
				if hov {
					bg = pal.AccentHover
				}
				if prs {
					bg = pal.AccentPressed
				}
				painter.Fill(r, bg, 0)
			}).Children(func() {
				ui.Text(c, p.Action).
					Font(t.Typography.Mono).
					FontWeight(700).
					FontSize(t.Typography.CaptionSize).
					LetterSpacing(0.8).
					TextColor(pal.AccentText).
					SingleLine()
			})
		}
	})

	return banner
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
