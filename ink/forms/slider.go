package forms

import (
	"fmt"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// SliderBuilder configures a calm, restrained solid-color slider (distinct from Progress).
type SliderBuilder struct {
	c         *ui.Context
	tok       theme.Tokens
	key       string
	value     *float32
	label     string
	minV      float32
	maxV      float32
	valueText string
	disabled  bool
}

// Slider creates a restrained 4px solid-track slider with a sharp 0px square thumb.
func Slider(c *ui.Context, key string, value *float32) *SliderBuilder {
	return &SliderBuilder{
		c:     c,
		tok:   theme.FromUI(c),
		key:   key,
		value: value,
		minV:  0,
		maxV:  1,
	}
}

func (s *SliderBuilder) Label(l string) *SliderBuilder         { s.label = l; return s }
func (s *SliderBuilder) Range(minV, maxV float32) *SliderBuilder { s.minV = minV; s.maxV = maxV; return s }
func (s *SliderBuilder) ValueText(v string) *SliderBuilder     { s.valueText = v; return s }
func (s *SliderBuilder) Disabled(on bool) *SliderBuilder       { s.disabled = on; return s }
func (s *SliderBuilder) Tokens(t theme.Tokens) *SliderBuilder  { s.tok = t; return s }

// Render emits the slider and returns true if *value changed this frame.
func (s *SliderBuilder) Render() bool {
	if s.value == nil {
		return false
	}
	c := s.c
	t := s.tok
	pal := t.Palette
	minV, maxV := s.minV, s.maxV
	if maxV <= minV {
		maxV = minV + 1
	}
	if *s.value < minV {
		*s.value = minV
	}
	if *s.value > maxV {
		*s.value = maxV
	}
	norm := (*s.value - minV) / (maxV - minV)
	changed := false

	ui.Row(c).FillWidth().Gap(t.Space(2.5)).AlignItems(ui.Center).Children(func() {
		if s.label != "" {
			fg := pal.TextMuted
			if s.disabled {
				fg = pal.TextMuted.Mix(pal.Background, 0.4)
			}
			ui.Text(c, s.label).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).TextColor(fg)
		}

		a11y := s.label
		if a11y == "" {
			a11y = "Slider"
		}
		track := ui.Box(c.Key("ink-slider-"+s.key)).
			Role(ui.RoleSlider).
			Label(a11y).
			Disabled(s.disabled).
			Grow(1).
			Height(20).
			Cursor(ui.CursorPointer)
		if s.disabled {
			track.Cursor(ui.CursorDefault)
		}

		// Persist actual rendered track width across frames (never reset to 160).
		trackW := ui.Local(track, "track-w", func() float32 { return 0 })
		px, _, over := track.PointerPosition()
		pressed := track.Pressed() && !s.disabled
		if (pressed || (track.Clicked() && !s.disabled)) && *trackW > 0 {
			ratio := px / *trackW
			if ratio < 0 {
				ratio = 0
			}
			if ratio > 1 {
				ratio = 1
			}
			next := minV + ratio*(maxV-minV)
			if next != *s.value {
				*s.value = next
				norm = ratio
				changed = true
			}
		}

		track.Draw(func(p *ui.Painter, r ui.Rect) {
			*trackW = r.W
			cy := r.Y + r.H*0.5
			barH := float32(4)
			p.Fill(ui.Rect{X: r.X, Y: cy - barH*0.5, W: r.W, H: barH}, pal.Divider, 0)
			fillCol := pal.Accent
			if s.disabled {
				fillCol = pal.TextMuted
			}
			fillW := r.W * norm
			p.Fill(ui.Rect{X: r.X, Y: cy - barH*0.5, W: fillW, H: barH}, fillCol, 0)
			thumb := float32(10)
			if (over || pressed) && !s.disabled {
				thumb = 12
			}
			tx := r.X + fillW - thumb*0.5
			if tx < r.X {
				tx = r.X
			}
			if tx > r.X+r.W-thumb {
				tx = r.X + r.W - thumb
			}
			p.Fill(ui.Rect{X: tx, Y: cy - thumb*0.5, W: thumb, H: thumb}, pal.Surface, 0)
			p.Stroke(ui.Rect{X: tx, Y: cy - thumb*0.5, W: thumb, H: thumb}, pal.Border, 0, 1.5)
		})

		vt := s.valueText
		if vt == "" {
			vt = fmt.Sprintf("%.0f%%", norm*100)
		}
		ui.Text(c, vt).Width(48).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontFeatures("tnum").TextColor(pal.Text).TextAlign(ui.End)
	})
	return changed
}
