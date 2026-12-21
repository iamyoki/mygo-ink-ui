package forms

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// SliderProps configures optional properties for Slider.
type SliderProps struct {
	Label     string
	Min       float32
	Max       float32 // Defaults to 1 when Max <= Min
	ValueText string
	Disabled  bool
	Tokens    *theme.Tokens
}

// Slider creates a restrained 4px solid-track slider with a sharp 0px square thumb.
func Slider(c *ui.Context, key string, value *float32, props ...SliderProps) ui.Element {
	var p SliderProps
	if len(props) > 0 {
		p = props[0]
	}
	if value == nil {
		return ui.Box(c)
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	minV, maxV := p.Min, p.Max
	if maxV <= minV {
		maxV = minV + 1
	}
	if *value < minV {
		*value = minV
	}
	if *value > maxV {
		*value = maxV
	}
	norm := (*value - minV) / (maxV - minV)

	return ui.Row(c).FillWidth().Gap(t.Space(2.5)).AlignItems(ui.Center).Children(func() {
		if p.Label != "" {
			fg := pal.TextMuted
			if p.Disabled {
				fg = pal.TextMuted.Mix(pal.Background, 0.4)
			}
			ui.Text(c, p.Label).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).TextColor(fg)
		}

		a11y := p.Label
		if a11y == "" {
			a11y = "Slider"
		}
		cur := ui.CursorPointer
		if p.Disabled {
			cur = ui.CursorDefault
		}
		track := ui.Box(c.Key("ink-slider-"+key)).
			Role(ui.RoleSlider).
			Label(a11y).
			Disabled(p.Disabled).
			Grow(1).
			Height(20).
			Cursor(cur)

		// Persist actual rendered track width across frames.
		trackW := ui.Local(track, "track-w", func() float32 { return 0 })
		px, _, over := track.PointerPosition()
		pressed := track.Pressed() && !p.Disabled
		if (pressed || (track.Clicked() && !p.Disabled)) && *trackW > 0 {
			ratio := px / *trackW
			if ratio < 0 {
				ratio = 0
			}
			if ratio > 1 {
				ratio = 1
			}
			next := minV + ratio*(maxV-minV)
			if next != *value {
				*value = next
				norm = ratio
			}
		}

		track.Draw(func(painter *ui.Painter, r ui.Rect) {
			*trackW = r.W
			cy := r.Y + r.H*0.5
			barH := float32(4)
			painter.Fill(ui.Rect{X: r.X, Y: cy - barH*0.5, W: r.W, H: barH}, pal.Divider, 0)
			fillCol := pal.Accent
			if p.Disabled {
				fillCol = pal.TextMuted
			}
			fillW := r.W * norm
			painter.Fill(ui.Rect{X: r.X, Y: cy - barH*0.5, W: fillW, H: barH}, fillCol, 0)
			thumb := float32(10)
			if (over || pressed) && !p.Disabled {
				thumb = 12
			}
			tx := r.X + fillW - thumb*0.5
			if tx < r.X {
				tx = r.X
			}
			if tx > r.X+r.W-thumb {
				tx = r.X + r.W - thumb
			}
			painter.Fill(ui.Rect{X: tx, Y: cy - thumb*0.5, W: thumb, H: thumb}, pal.Surface, 0)
			painter.Stroke(ui.Rect{X: tx, Y: cy - thumb*0.5, W: thumb, H: thumb}, pal.Border, 0, 1.5)
		})

		vt := p.ValueText
		if vt == "" {
			vt = fmt.Sprintf("%.0f%%", norm*100)
		}
		ui.Text(c, vt).Width(48).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontFeatures("tnum").TextColor(pal.Text).TextAlign(ui.End)
	})
}
