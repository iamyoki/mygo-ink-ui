package actions

import (
	"strconv"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"
	"github.com/iamyoki/mygo-ink-ui/internal/chrome"

	"github.com/egoist/mygo/ui"
)

// ButtonGroupItem configures one button inside a ButtonGroup.
type ButtonGroupItem struct {
	ID       string // Optional stable key for the item (defaults to its index)
	Label    string
	Icon     *ui.SVG
	Disabled bool
	Active   bool
	OnClick  func()
}

// ButtonGroupProps configures optional properties for ButtonGroup.
type ButtonGroupProps struct {
	Variant  Variant
	Compact  bool
	Disabled bool   // Disables every item in the group
	Label    string // Accessible group label
	Tokens   *theme.Tokens
}

// ButtonGroup arranges related buttons horizontally with one shared 1.5px
// outline and single 1.5px dividers between adjacent buttons.
func ButtonGroup(c *ui.Context, items []ButtonGroupItem, props ...ButtonGroupProps) ui.Element {
	var p ButtonGroupProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	if p.Label == "" {
		p.Label = "Button group"
	}
	row := ui.Row(c).Role(ui.RoleGroup).Label(p.Label).AlignItems(ui.Stretch)
	outerColor := pal.Border
	dividerColor := pal.Border
	if p.Disabled {
		outerColor = pal.Divider
		dividerColor = pal.Divider
	}
	if len(items) > 0 && p.Variant != Link {
		row.Border(m.BorderDefault, outerColor)
		chrome.ApplyDarkInnerRim(row, t, m.BorderDefault)
	}

	row.Children(func() {
		for i, item := range items {
			i, item := i, item
			disabled := p.Disabled || item.Disabled
			key := item.ID
			if key == "" {
				key = strconv.Itoa(i)
			}
			a11y := item.Label
			cur := ui.CursorPointer
			if disabled {
				cur = ui.CursorDefault
			}
			bp := ButtonProps{
				Variant:  p.Variant,
				Compact:  p.Compact,
				Disabled: disabled,
				Active:   item.Active,
				Label:    a11y,
			}

			el := ui.ButtonBase(c.Key("ink-buttongroup-" + key)).
				Role(ui.RoleButton).
				Label(a11y).
				Disabled(disabled).
				Cursor(cur).
				FocusRingColor(pal.Accent).
				FocusRingOffset(-2).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Checked(item.Active)

			if p.Variant == Link {
				el.Padding(4, 2)
			} else if p.Compact {
				el.Padding(5, 10)
			} else {
				el.Padding(7, 14)
			}

			hovered := el.Hovered() && !disabled
			pressed := (el.Pressed() || item.Active) && !disabled
			_, fg, _, _ := buttonColors(t, bp, hovered, pressed)

			if pressed && p.Variant != Ghost && p.Variant != Link && !item.Active {
				el.Translate(0, t.Motion.PressCollapse)
			}

			el.Draw(func(painter *ui.Painter, r ui.Rect) {
				hov := el.Hovered() && !disabled
				prs := (el.Pressed() || item.Active) && !disabled
				bg, _, border, bw := buttonColors(t, bp, hov, prs)

				if bg.A > 0 {
					if !disabled && !item.Active && (p.Variant == Primary || p.Variant == Danger) {
						vfx.DrawRisographWash(painter, r, 0, bg, 0.032, true)
					} else {
						painter.Fill(r, bg, 0)
					}
				}
				if p.Variant == Ghost && hov && !item.Active && !disabled {
					vfx.DrawHalftone(painter, r, vfx.HalftoneOptions{
						Spacing: 2.8,
						Density: 0.16,
						Color:   pal.HalftoneInk,
						Mode:    vfx.HalftoneUniform,
					})
				}
				// Disabled items paint their own disabled border like a
				// standalone Button; in a group the horizontal edges carry the
				// item's border ink while vertical boundaries stay the single
				// shared outer frame and divider (never doubled lines).
				if disabled {
					lineW := bw
					lineColor := border
					if lineW == 0 {
						lineW = m.BorderThin
						lineColor = pal.Divider
					}
					if p.Variant != Link && lineW > 0 && lineColor.A > 0 {
						painter.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: lineW}, lineColor, 0)
						painter.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - lineW, W: r.W, H: lineW}, lineColor, 0)
					}
				} else if pal.ControlRim.A > 0 && p.Variant == Secondary && bw > 0 {
					inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
					painter.Stroke(inner, pal.ControlRim, 0, 1)
				}
				if i > 0 && p.Variant != Link {
					painter.Fill(ui.Rect{X: r.X, Y: r.Y, W: m.BorderDefault, H: r.H}, dividerColor, 0)
				}
			})

			el.Children(func() {
				gap := float32(0)
				if item.Icon != nil && item.Label != "" {
					gap = 6
				}
				ui.Row(c).Gap(gap).AlignItems(ui.Center).Children(func() {
					if item.Icon != nil {
						sz := float32(14)
						if p.Compact && item.Label != "" {
							sz = 12
						} else if item.Label == "" {
							sz = 15
						}
						ui.Box(c).Size(sz, sz).Draw(func(painter *ui.Painter, r ui.Rect) {
							hov := el.Hovered() && !disabled
							prs := (el.Pressed() || item.Active) && !disabled
							_, curFG, _, _ := buttonColors(t, bp, hov, prs)
							painter.Icon(item.Icon, r, curFG)
						})
					}
					if item.Label != "" {
						fs := t.Typography.BodySize
						if p.Compact {
							fs = t.Typography.CaptionSize
						}
						weight := 500
						if item.Active {
							weight = 600
						}
						txt := ui.Text(c, item.Label).
							Font(t.Typography.Sans).
							FontSize(fs).
							FontWeight(weight).
							SingleLine().
							TextColor(fg)
						if !p.Compact {
							txt.Translate(0, -1)
						}
						if p.Variant == Link && (hovered || item.Active) {
							txt.BorderWidth(0, 0, 1, 0).BorderColor(fg)
						}
					}
				})
			})

			if !disabled && el.Clicked() && item.OnClick != nil {
				item.OnClick()
			}
		}
	})

	return row
}
