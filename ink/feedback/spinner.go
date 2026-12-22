package feedback

import (
	"math"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

// SpinnerSize selects the diameter and label scale of a Spinner.
type SpinnerSize uint8

const (
	SpinnerRegular SpinnerSize = iota
	SpinnerCompact
)

// SpinnerProps configures optional properties for Spinner.
type SpinnerProps struct {
	Label  string
	Size   SpinnerSize
	Phase  *float32 // Optional manual phase (0..1); fixes the frame when non-nil
	Tokens *theme.Tokens
}

// Spinner creates a sharp, flat loading indicator with an optional visible label.
// It always exposes an accessible progress role, falling back to "Loading".
func Spinner(c *ui.Context, props ...SpinnerProps) ui.Element {
	var p SpinnerProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	diameter := float32(24)
	labelSize := t.Typography.BodySize
	gap := t.Space(2.5)
	if p.Size == SpinnerCompact {
		diameter = 16
		labelSize = t.Typography.CaptionSize
		gap = t.Space(2)
	}

	a11yName := p.Label
	if a11yName == "" {
		a11yName = "Loading"
	}
	var phase float32
	if p.Phase != nil {
		phase = clampPhase(*p.Phase)
	} else if !t.Motion.Instant && !c.Preferences().ReduceMotion {
		const periodMs = 900
		phase = float32(c.Now().UnixMilli()%periodMs) / float32(periodMs)
		c.After(16 * time.Millisecond)
	}

	return ui.Row(c).
		Role(ui.RoleProgress).
		Label(a11yName).
		AlignItems(ui.Center).
		Gap(gap).
		Children(func() {
			ui.Box(c).
				Size(diameter, diameter).
				Shrink(0).
				Draw(func(painter *ui.Painter, r ui.Rect) {
					drawSpinner(painter, r, pal, m, phase)
				})
			if p.Label != "" {
				ui.Text(c, p.Label).
					Font(t.Typography.Sans).
					FontSize(labelSize).
					FontWeight(500).
					SingleLine().
					TextColor(pal.Text)
			}
		})
}

func clampPhase(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v >= 1 {
		return 1 - 1e-6
	}
	return v
}

func drawSpinner(painter *ui.Painter, r ui.Rect, pal theme.Palette, m theme.Metrics, phase float32) {
	const spokes = 8
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	radius := min(r.W, r.H) / 2
	stroke := float32(2)
	if radius <= 9 {
		stroke = m.BorderDefault
	}
	outer := radius - stroke/2
	inner := radius * 0.42

	lead := int(math.Floor(float64(phase)*spokes)) % spokes
	if lead < 0 {
		lead += spokes
	}
	for i := 0; i < spokes; i++ {
		ang := float32(i)*2*math.Pi/spokes - math.Pi/2
		dx, dy := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
		age := (lead - i + spokes) % spokes
		alpha := 1 - float32(age)/spokes*0.85
		col := theme.WithAlpha(pal.TextMuted, alpha)
		if i == lead {
			col = pal.Accent
		}
		painter.Line(cx+dx*inner, cy+dy*inner, cx+dx*outer, cy+dy*outer, stroke, col)
	}
}
