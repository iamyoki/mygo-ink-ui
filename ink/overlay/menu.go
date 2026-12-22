package overlay

import (
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// MenuItem describes one entry inside a Menu popup.
type MenuItem struct {
	Label     string
	Icon      *ui.SVG
	Shortcut  string
	Danger    bool
	Disabled  bool
	Separator bool
	OnClick   func()
}

// MenuProps configures optional properties for Menu.
type MenuProps struct {
	MinWidth float32 // Defaults to 200
	Tokens   *theme.Tokens
}

// Menu renders a dropdown action menu backed by MyGo's native ui.MenuBase
// (keyboard nav, Escape/outside-click dismiss, ElevationSM shadow).
func Menu(c *ui.Context, open *bool, triggerLabel string, items []MenuItem, props ...MenuProps) ui.Element {
	var p MenuProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics
	minW := p.MinWidth
	if minW <= 0 {
		minW = 200
	}

	menu := ui.MenuBase(c, open)
	trig := menu.Trigger.
		Label(triggerLabel).
		Padding(6, 12).
		Background(pal.Control).
		Border(m.BorderDefault, pal.Border).
		Cursor(ui.CursorPointer).
		FocusRingColor(pal.Accent)
	if trig.Hovered() {
		trig.Background(pal.ControlHover)
	}
	trig.Children(func() {
		ui.Text(c, triggerLabel).
			Font(t.Typography.Sans).
			FontSize(t.Typography.ControlSize).
			FontWeight(500).
			TextColor(pal.Text).
			SingleLine()
	})

	menu.Popup(func(panel ui.Element) {
		panel.MinWidth(minW).Padding(4, 0).Draw(func(painter *ui.Painter, r ui.Rect) {
			vfx.DrawElevationShadow(painter, r, theme.ElevationSM, t)
			painter.Fill(r, pal.Surface, 0)
			if pal.Dark {
				painter.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, pal.BorderSubtle, 0, 1)
			}
			painter.Stroke(r, pal.Border, 0, m.BorderDefault)
		})

		for _, it := range items {
			entry := it
			if entry.Separator {
				ui.Box(c).FillWidth().Padding(4, 0).Children(func() {
					ui.Box(c).FillWidth().Height(1).Background(pal.Divider)
				})
				continue
			}
			row := menu.Item().
				Disabled(entry.Disabled).
				FillWidth().
				Padding(6, 12).
				Gap(t.Space(2.5)).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Cursor(ui.CursorPointer).
				FocusRing(false)
			if entry.Disabled {
				row.Cursor(ui.CursorDefault)
			} else if row.Highlighted() || row.Hovered() {
				row.Background(pal.SurfaceHover)
			}
			if !entry.Disabled && row.Clicked() && entry.OnClick != nil {
				entry.OnClick()
			}

			row.Children(func() {
				ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
					fg := pal.Text
					if entry.Disabled {
						fg = pal.TextMuted.Mix(pal.SurfaceSunken, 0.35)
					} else if entry.Danger {
						fg = pal.Danger
					}
					if entry.Icon != nil {
						ui.Icon(c, entry.Icon).Size(14, 14).TextColor(fg)
					}
					ui.Text(c, entry.Label).
						Font(t.Typography.Sans).
						FontSize(t.Typography.ControlSize).
						TextColor(fg).
						SingleLine()
				})
				if entry.Shortcut != "" {
					ui.Text(c, entry.Shortcut).
						Font(t.Typography.Mono).
						FontSize(t.Typography.MicroSize).
						FontFeatures("tnum").
						TextColor(pal.TextMuted).
						SingleLine()
				}
			})
		}
	})

	return trig
}
