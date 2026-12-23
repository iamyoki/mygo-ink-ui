package feedback

import (
	"math"
	"strings"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"
	"github.com/iamyoki/mygo-ink-ui/ink/vfx"

	"github.com/egoist/mygo/ui"
)

// SkeletonAnimation selects the loading treatment of a Skeleton composition.
type SkeletonAnimation uint8

const (
	// SkeletonShimmer sweeps a denser halftone band across the composition.
	SkeletonShimmer SkeletonAnimation = iota
	// SkeletonFade pulses the halftone density in and out.
	SkeletonFade
	// SkeletonNone holds a static halftone frame.
	SkeletonNone
)

// SkeletonProps configures optional properties for Skeleton.
//
// Pattern is a compact text composition: each "-" is a rectangular cell, each
// "o" is a circular cell, and spaces are empty gap cells. Leading/trailing blank
// lines are ignored, and each line's character count sets its relative width.
// Size is the unit cell dimension (not the overall dimension): a row of 4 dashes
// with Size 12 renders 48 DIPs wide, and the stack height is rows*Size plus the
// 4 DIP row gaps.
type SkeletonProps struct {
	Size      float32 // Unit cell width and height in DIPs; defaults to t.Space(3) (12)
	Pattern   string  // Composition DSL; defaults to "-"
	Animation SkeletonAnimation
	Phase     *float32 // Optional manual phase (0..1); fixes the frame when non-nil
	Label     string   // Accessible status label; "Loading" when empty.
	Tokens    *theme.Tokens
}

type skeletonCell struct {
	shape  byte // '-' or 'o'
	col    int
	length int // run length for '-' runs
}

type skeletonLayout struct {
	rows [][]rune
	cols int
}

func parseSkeletonPattern(pattern string) skeletonLayout {
	pattern = strings.ReplaceAll(pattern, "\r\n", "\n")
	pattern = strings.ReplaceAll(pattern, "\r", "\n")
	pattern = strings.ReplaceAll(pattern, "\t", " ")
	lines := strings.Split(pattern, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}

	layout := skeletonLayout{}
	for _, line := range lines {
		line = strings.TrimRight(line, " ")
		runes := []rune(line)
		if len(runes) > layout.cols {
			layout.cols = len(runes)
		}
		layout.rows = append(layout.rows, runes)
	}
	if len(layout.rows) == 0 || layout.cols == 0 {
		return skeletonLayout{rows: [][]rune{[]rune("-")}, cols: 1}
	}
	return layout
}

func (l skeletonLayout) cells(row int) []skeletonCell {
	var cells []skeletonCell
	runes := l.rows[row]
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '-':
			start := i
			for i+1 < len(runes) && runes[i+1] == '-' {
				i++
			}
			cells = append(cells, skeletonCell{shape: '-', col: start, length: i - start + 1})
		case 'o', 'O':
			cells = append(cells, skeletonCell{shape: 'o', col: i, length: 1})
		}
	}
	return cells
}

// Skeleton creates a sharp 0px halftone loading placeholder described by a text
// composition; its row and cell geometry follows the pattern DSL, and it
// animates by default unless ReduceMotion is active or Animation is SkeletonNone.
func Skeleton(c *ui.Context, props ...SkeletonProps) ui.Element {
	var p SkeletonProps
	if len(props) > 0 {
		p = props[0]
	}
	t := theme.Resolve(c, p.Tokens)
	pal := t.Palette
	m := t.Metrics

	cellSize := p.Size
	if cellSize <= 0 {
		cellSize = t.Space(3)
	}
	rowGap := t.Space(1)
	layout := parseSkeletonPattern(p.Pattern)
	rows := len(layout.rows)
	totalW := float32(layout.cols) * cellSize
	totalH := float32(rows)*cellSize + float32(rows-1)*rowGap

	label := p.Label
	if label == "" {
		label = "Loading"
	}

	phase := float32(0.2)
	if p.Phase != nil {
		phase = clampPhase(*p.Phase)
	} else if p.Animation != SkeletonNone && !c.Preferences().ReduceMotion {
		period := int64(1500)
		if p.Animation == SkeletonFade {
			period = 1200
		}
		phase = float32(c.Now().UnixMilli()%period) / float32(period)
		c.After(16 * time.Millisecond)
	}

	fill := pal.Surface
	border := pal.BorderSubtle
	bw := m.BorderDefault
	halftone := pal.HalftoneInk

	root := ui.Box(c).
		Size(totalW, totalH).
		Role(ui.RoleStatus).
		Label(label).
		Busy(true)
	root.Draw(func(painter *ui.Painter, r ui.Rect) {
		drawShape := func(shape ui.Rect, radius float32) {
			if shape.W <= 0 || shape.H <= 0 {
				return
			}
			painter.Clip(shape, radius, func() {
				painter.Fill(shape, fill, radius)
				// Dark surfaces need a denser halftone ground to keep the
				// recognizable static placeholder frame legible against Surface.
				darkBoost := float32(0.10)
				if !pal.Dark {
					darkBoost = 0
				}
				density := float32(0.15)
				switch p.Animation {
				case SkeletonFade:
					pulse := 0.5 - 0.5*float32(math.Cos(float64(phase)*2*math.Pi))
					density = 0.035 + 0.22*pulse
				case SkeletonNone:
					density = 0.16
				default:
					density = 0.13
				}
				density += darkBoost
				vfx.DrawHalftone(painter, r, vfx.HalftoneOptions{
					Spacing: 3.0,
					Density: density,
					Color:   halftone,
					Mode:    vfx.HalftoneUniform,
				})
				if p.Animation == SkeletonShimmer {
					sweepW := max(t.Space(8), r.W*0.32)
					sweepX := r.X + phase*(r.W+sweepW) - sweepW
					band := ui.Rect{X: sweepX, Y: r.Y, W: sweepW, H: r.H}
					if inter := skeletonIntersect(shape, band); inter.W > 0 && inter.H > 0 {
						painter.Clip(inter, 0, func() {
							vfx.DrawHalftone(painter, r, vfx.HalftoneOptions{
								Spacing: 2.4,
								Density: 0.34 + darkBoost,
								Color:   halftone,
								Mode:    vfx.HalftoneUniform,
							})
						})
					}
				}
			})
			painter.Stroke(shape, border, radius, bw)
		}

		for row := 0; row < rows; row++ {
			y := r.Y + float32(row)*(cellSize+rowGap)
			for _, cell := range layout.cells(row) {
				if cell.shape == 'o' {
					cellX := r.X + float32(cell.col)*cellSize
					shape := ui.Rect{
						X: cellX,
						Y: y,
						W: cellSize,
						H: cellSize,
					}
					drawShape(shape, cellSize/2)
					continue
				}
				shape := ui.Rect{
					X: r.X + float32(cell.col)*cellSize,
					Y: y,
					W: float32(cell.length) * cellSize,
					H: cellSize,
				}
				drawShape(shape, 0)
			}
		}
	})
	return root
}

func skeletonIntersect(a, b ui.Rect) ui.Rect {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.X+a.W, b.X+b.W)
	y1 := min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}
