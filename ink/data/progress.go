package data

import (
	"fmt"
	"math"
	"time"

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

// ProgressProps configures optional properties for Progress.
type ProgressProps struct {
	Label       string
	ShowPercent bool
	ShowTicks   bool
	Height      float32  // Defaults to 12
	Tone        ProgressTone
	Scan        bool     // Enables continuous animated vertical dither beam (~2.2s sweep)
	ScanPhase   *float32 // Optional manual phase (0..1); overrides Scan when non-nil
	Tokens      *theme.Tokens
}

// Progress creates a theme-color bar with optional vertical 1.5px Bayer dithered scan glow.
func Progress(c *ui.Context, value float32, props ...ProgressProps) ui.Element {
	var p ProgressProps
	if len(props) > 0 {
		p = props[0]
	}
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	t := theme.FromUI(c)
	if p.Tokens != nil {
		t = *p.Tokens
	}
	pal := t.Palette
	m := t.Metrics
	h := p.Height
	if h <= 0 {
		h = 12
	}
	scanPhase := float32(-1)
	if p.ScanPhase != nil {
		scanPhase = *p.ScanPhase
	} else if p.Scan {
		const periodMs = 2200
		scanPhase = float32(time.Now().UnixMilli()%periodMs) / float32(periodMs)
		c.After(16 * time.Millisecond)
	}
	fillColor := pal.Accent
	switch p.Tone {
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
	a11yName := p.Label
	if a11yName == "" {
		a11yName = "Progress"
	}
	pct := int(math.Round(float64(value * 100)))

	return ui.Column(c).FillWidth().Gap(t.Space(1.5)).Children(func() {
		if p.Label != "" || p.ShowPercent {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				if p.Label != "" {
					ui.Text(c, p.Label).Font(t.Typography.Sans).FontSize(t.Typography.CaptionSize).FontWeight(500).TextColor(pal.Text)
				} else {
					ui.Box(c)
				}
				if p.ShowPercent {
					ui.Text(c, fmt.Sprintf("%3d%%", pct)).Font(t.Typography.Mono).FontSize(t.Typography.MicroSize).FontWeight(600).FontFeatures("tnum").TextColor(pal.TextMuted)
				}
			})
		}

		ui.Box(c).
			Role(ui.RoleStatus).
			Label(fmt.Sprintf("%s %d%%", a11yName, pct)).
			FillWidth().
			Height(h).
			Draw(func(painter *ui.Painter, r ui.Rect) {
				vfx.DrawScanProgress(painter, r, value, scanPhase, m.CellSize, fillColor, glowColor, pal.SurfaceSunken)
				painter.Stroke(r, pal.Divider, 0, m.BorderThin)
			})

		if p.ShowTicks {
			ui.Box(c).FillWidth().Height(8).Draw(func(painter *ui.Painter, r ui.Rect) {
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
					if float32(i)/float32(minor) <= value+0.001 && isMajor {
						col = pal.Border
					}
					painter.Line(tx, r.Y, tx, r.Y+tickH, 1, col)
				}
			})
		}
	})
}
