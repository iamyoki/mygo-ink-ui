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

// SpinnerStyle selects the geometric form of the loading indicator.
type SpinnerStyle uint8

const (
	SpinnerRing  SpinnerStyle = iota // Track ring with a rotating cobalt arc (default)
	SpinnerDots                      // Orbiting square dots with a fading trail
	SpinnerTicks                     // Radial tick ring
)

// SpinnerMotion selects whether the indicator animates.
type SpinnerMotion uint8

const (
	SpinnerAnimate SpinnerMotion = iota // Animate by default unless ReduceMotion is active
	SpinnerStatic                       // Hold a recognizable static frame
)

// SpinnerProps configures optional properties for Spinner.
type SpinnerProps struct {
	Label  string
	Size   SpinnerSize
	Style  SpinnerStyle
	Motion SpinnerMotion
	Phase  *float32 // Optional manual phase (0..1); fixes the frame when non-nil
	Tokens *theme.Tokens
}

// Spinner creates a sharp, flat loading indicator with an optional visible label.
// It exposes an accessible progress role, falling back to "Loading", and animates
// by default; Motion: SpinnerStatic or the desktop ReduceMotion preference holds
// a recognizable static frame instead.
func Spinner(c *ui.Context, props ...SpinnerProps) ui.Element {
	var p SpinnerProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette

	diameter := float32(28)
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
	phase := float32(0.2)
	animated := p.Motion == SpinnerAnimate && !c.Preferences().ReduceMotion
	if p.Phase != nil {
		phase = clampPhase(*p.Phase)
	} else if animated {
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
					switch p.Style {
					case SpinnerDots:
						drawSpinnerDots(painter, r, pal, p.Size, phase)
					case SpinnerTicks:
						drawSpinnerTicks(painter, r, pal, p.Size, phase)
					default:
						drawSpinnerRing(painter, r, pal, p.Size, phase)
					}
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

func spinnerStroke(size SpinnerSize, regular float32, compact float32) float32 {
	if size == SpinnerCompact {
		return compact
	}
	return regular
}

func drawSpinnerRing(painter *ui.Painter, r ui.Rect, pal theme.Palette, size SpinnerSize, phase float32) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	stroke := spinnerStroke(size, 2.2, 1.8)
	ring := min(r.W, r.H)/2 - stroke
	if ring <= 0 {
		return
	}
	track := (&ui.Path{}).Circle(cx, cy, ring)
	track.Cap(ui.ButtCap)
	painter.StrokePath(track, stroke, pal.Divider)

	const arcSpan float32 = 0.28
	start := phase
	end := start + arcSpan
	drawArc := func(from, to float32) {
		arc := (&ui.Path{}).Circle(cx, cy, ring).Trim(from, to)
		arc.Cap(ui.ButtCap)
		painter.StrokePath(arc, stroke, pal.Accent)
	}
	if end <= 1 {
		drawArc(start, end)
	} else {
		drawArc(start, 1)
		drawArc(0, end-1)
	}
}

func drawSpinnerDots(painter *ui.Painter, r ui.Rect, pal theme.Palette, size SpinnerSize, phase float32) {
	const count = 8
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	dot := spinnerStroke(size, 3.2, 2.4)
	orbit := min(r.W, r.H)/2 - dot/2 - spinnerStroke(size, 1.0, 0.5)
	if orbit <= 0 {
		return
	}
	lead := int(math.Floor(float64(phase)*count)) % count
	if lead < 0 {
		lead += count
	}
	for i := 0; i < count; i++ {
		ang := float64(i)*2*math.Pi/count - math.Pi/2
		px := cx + float32(math.Cos(ang))*orbit
		py := cy + float32(math.Sin(ang))*orbit
		age := (lead - i + count) % count
		alpha := 0.28 + 0.72*(1-float32(age)/count)
		col := theme.WithAlpha(pal.TextMuted, alpha)
		if i == lead {
			col = pal.Accent
		}
		painter.Fill(ui.Rect{X: px - dot/2, Y: py - dot/2, W: dot, H: dot}, col, 0)
	}
}

func fillSpinnerRadialBar(painter *ui.Painter, cx, cy, inner, outer, halfWidth, ang float32, col ui.Color) {
	dx, dy := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
	px, py := -dy, dx
	x0, y0 := cx+dx*inner, cy+dy*inner
	x1, y1 := cx+dx*outer, cy+dy*outer
	path := (&ui.Path{}).
		MoveTo(x0+px*halfWidth, y0+py*halfWidth).
		LineTo(x1+px*halfWidth, y1+py*halfWidth).
		LineTo(x1-px*halfWidth, y1-py*halfWidth).
		LineTo(x0-px*halfWidth, y0-py*halfWidth).
		Close()
	painter.FillPath(path, col)
}

func drawSpinnerTicks(painter *ui.Painter, r ui.Rect, pal theme.Palette, size SpinnerSize, phase float32) {
	const count = 8
	width := spinnerStroke(size, 2.6, 2)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	outer := min(r.W, r.H)/2 - 0.5
	inner := outer * 0.38
	if outer <= inner {
		return
	}
	lead := int(math.Floor(float64(phase)*float64(count))) % count
	if lead < 0 {
		lead += count
	}
	for i := 0; i < count; i++ {
		ang := float32(i)*2*math.Pi/float32(count) - math.Pi/2
		age := (lead - i + count) % count
		alpha := 0.28 + 0.72*(1-float32(age)/float32(count))
		col := theme.WithAlpha(pal.TextMuted, alpha)
		if i == lead {
			col = pal.Accent
		}
		fillSpinnerRadialBar(painter, cx, cy, inner, outer, width/2, ang, col)
	}
}
