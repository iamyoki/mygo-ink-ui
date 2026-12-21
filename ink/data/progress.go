package data

import (
	"fmt"
	"math"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// ProgressTone chooses the ink filling the active portion of a progress bar.
type ProgressTone uint8

const (
	ProgressAccent ProgressTone = iota
	ProgressInk
	ProgressSuccess
	ProgressWarning
	ProgressDanger
)

// ProgressBuilder configures a theme-color bar with vertical 1.5px Bayer dithered scan glow.
type ProgressBuilder struct {
	c           *ui.Context
	tok         theme.Tokens
	value       float32
	label       string
	showPercent bool
	showTicks   bool
	height      float32
	tone        ProgressTone
	scanPhase   float32
}

// Progress creates a v2.0 progress bar builder reading tokens from theme.FromUI(c).
func Progress(c *ui.Context, value float32) *ProgressBuilder {
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	return &ProgressBuilder{
		c:         c,
		tok:       theme.FromUI(c),
		value:     value,
		height:    12,
		tone:      ProgressAccent,
		scanPhase: -1,
	}
}

func (p *ProgressBuilder) Label(s string) *ProgressBuilder      { p.label = s; return p }
func (p *ProgressBuilder) ShowPercent() *ProgressBuilder        { p.showPercent = true; return p }
func (p *ProgressBuilder) ShowTicks() *ProgressBuilder          { p.showTicks = true; return p }
func (p *ProgressBuilder) Height(h float32) *ProgressBuilder    { p.height = h; return p }
func (p *ProgressBuilder) Tone(t ProgressTone) *ProgressBuilder { p.tone = t; return p }
func (p *ProgressBuilder) Accent() *ProgressBuilder             { p.tone = ProgressAccent; return p }
func (p *ProgressBuilder) Ink() *ProgressBuilder                { p.tone = ProgressInk; return p }
func (p *ProgressBuilder) Success() *ProgressBuilder            { p.tone = ProgressSuccess; return p }
func (p *ProgressBuilder) Warning() *ProgressBuilder            { p.tone = ProgressWarning; return p }
func (p *ProgressBuilder) Danger() *ProgressBuilder             { p.tone = ProgressDanger; return p }
func (p *ProgressBuilder) ScanPhase(ph float32) *ProgressBuilder {
	p.scanPhase = ph
	return p
}
func (p *ProgressBuilder) Static() *ProgressBuilder { p.scanPhase = -1; return p }
func (p *ProgressBuilder) Tokens(t theme.Tokens) *ProgressBuilder {
	p.tok = t
	return p
}

// Render emits the configured progress bar.
func (pb *ProgressBuilder) Render() ui.Element {
	c := pb.c
	t := pb.tok
	pal := t.Palette
	m := t.Metrics
	h := pb.height
	if h <= 0 {
		h = 12
	}
	fillColor := pal.Accent
	switch pb.tone {
	case ProgressInk:
		fillColor = pal.Text
	case ProgressSuccess:
		fillColor = pal.Success
	case ProgressWarning:
		fillColor = pal.Warning
	case ProgressDanger:
		fillColor = pal.Danger
	}
	glowColor := pal.Surface
	if pal.Dark {
		glowColor = pal.Text
	}
	a11yName := pb.label
	if a11yName == "" {
		a11yName = "Progress"
	}
	pct := int(math.Round(float64(pb.value * 100)))

	return ui.Column(c).FillWidth().Gap(t.Space(1.5)).Children(func() {
		if pb.label != "" || pb.showPercent {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				if pb.label != "" {
					ui.Text(c, pb.label).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).FontWeight(500).TextColor(pal.Text)
				} else {
					ui.Box(c)
				}
				if pb.showPercent {
					ui.Text(c, fmt.Sprintf("%3d%%", pct)).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).FontFeatures("tnum").TextColor(pal.TextMuted)
				}
			})
		}

		ui.Box(c).
			Role(ui.RoleStatus).
			Label(fmt.Sprintf("%s %d%%", a11yName, pct)).
			FillWidth().
			Height(h).
			Draw(func(p *ui.Painter, r ui.Rect) {
				vfx.DrawScanProgress(p, r, pb.value, pb.scanPhase, m.CellSize, fillColor, glowColor, pal.SurfaceSunken)
				p.Stroke(r, pal.Divider, 0, m.BorderThin)
			})

		if pb.showTicks {
			ui.Box(c).FillWidth().Height(8).Draw(func(p *ui.Painter, r ui.Rect) {
				const major, minor = 4, 20
				for i := 0; i <= minor; i++ {
					tx := r.X + 1 + (r.W-2)*float32(i)/float32(minor)
					isMajor := i%(minor/major) == 0
					tickH := float32(4.2)
					col := pal.TextMuted.Mix(pal.Background, 0.48)
					if isMajor {
						tickH = 7.5
						col = pal.TextMuted
					}
					if float32(i)/float32(minor) <= pb.value+0.001 && isMajor {
						col = pal.Border
					}
					p.Line(tx, r.Y, tx, r.Y+tickH, 1, col)
				}
			})
		}
	})
}
