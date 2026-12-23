package feedback

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func skeletonNear(c color.Color, want ui.Color, tolerance int) bool {
	r, g, b, _ := c.RGBA()
	dr := int(r>>8) - int(want.R)
	dg := int(g>>8) - int(want.G)
	db := int(b>>8) - int(want.B)
	return dr*dr+dg*dg+db*db <= tolerance*tolerance
}

func skeletonPixelNear(img *image.RGBA, x, y int, want ui.Color, tolerance int) bool {
	if !image.Pt(x, y).In(img.Bounds()) {
		return false
	}
	return skeletonNear(img.At(x, y), want, tolerance)
}

func skeletonHasNear(img *image.RGBA, r ui.Rect, want ui.Color, tolerance int) bool {
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W), int(r.Y+r.H)
	for y := max(0, y0); y < min(y1, img.Rect.Dy()); y++ {
		for x := max(0, x0); x < min(x1, img.Rect.Dx()); x++ {
			if skeletonNear(img.At(x, y), want, tolerance) {
				return true
			}
		}
	}
	return false
}

func TestSkeletonPatternComposition(t *testing.T) {
	tok := theme.LightPaper()
	pal := tok.Palette
	pattern := "o ----\n------\n------\n---"
	const cellSize = float32(20)
	const rowGap = float32(4)

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(pal.Background).Padding(16).Children(func() {
			Skeleton(c, SkeletonProps{
				Pattern:   pattern,
				Size:      cellSize,
				Animation: SkeletonNone,
				Label:     "构图占位",
			})
		})
	}, 280, 240)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleStatus, "构图占位")
	if !ok {
		t.Fatal("could not locate Skeleton accessibility node")
	}
	if !info.Busy {
		t.Fatal("expected Skeleton status to report busy")
	}
	wantW := 6 * cellSize
	wantH := 4*cellSize + 3*rowGap
	if math.Abs(float64(info.Bounds.W-wantW)) > 0.5 || math.Abs(float64(info.Bounds.H-wantH)) > 0.5 {
		t.Fatalf("expected %.1fx%.1f pattern bounds, got %.1fx%.1f", wantW, wantH, info.Bounds.W, info.Bounds.H)
	}

	img := tt.Image()
	x, y := int(info.Bounds.X), int(info.Bounds.Y)
	// The first cell is a circle: its square corner is outside the circle.
	if !skeletonPixelNear(img, x+1, y+1, pal.Background, 12) {
		t.Fatalf("circle corner = %v, want Background %v", img.At(x+1, y+1), pal.Background)
	}
	if skeletonPixelNear(img, x+int(cellSize/2), y+int(cellSize/2), pal.Background, 6) {
		t.Fatal("circle center should be drawn, not background")
	}
	// Rows 2 and 3 are full-width bars; row 4 is half width.
	if skeletonPixelNear(img, x+int(wantW)-4, y+int(cellSize+rowGap+cellSize/2), pal.Background, 6) {
		t.Fatal("full-width bar should reach the right edge")
	}
	row4y := y + int(3*(cellSize+rowGap)+cellSize/2)
	if !skeletonPixelNear(img, x+int(wantW)-4, row4y, pal.Background, 12) {
		t.Fatalf("short bar right side = %v, want Background", img.At(x+int(wantW)-4, row4y))
	}
	if skeletonPixelNear(img, x+int(2*cellSize), row4y, pal.Background, 6) {
		t.Fatal("short bar should be drawn on its left half")
	}
}

func TestSkeletonHalftoneFill(t *testing.T) {
	tok := theme.LightPaper()
	pal := tok.Palette
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(pal.Background).Padding(16).Children(func() {
			Skeleton(c, SkeletonProps{
				Pattern:   "--------",
				Size:      24,
				Animation: SkeletonNone,
				Label:     "半调占位",
			})
		})
	}, 260, 120)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleStatus, "半调占位")
	if !ok {
		t.Fatal("could not locate Skeleton accessibility node")
	}
	img := tt.Image()
	b := info.Bounds
	if !skeletonHasNear(img, b, pal.Surface, 8) {
		t.Fatal("expected Skeleton ground fill to use Surface")
	}
	if !skeletonHasNear(img, b, pal.BorderSubtle, 12) {
		t.Fatal("expected Skeleton quiet outline to use BorderSubtle")
	}
	// Halftone dots create many tonal steps between Surface and HalftoneInk.
	distinct := map[uint32]bool{}
	for yy := int(b.Y) + 4; yy < int(b.Y+b.H)-4; yy++ {
		for xx := int(b.X) + 4; xx < int(b.X+b.W)-4; xx++ {
			r, g, bl, _ := img.At(xx, yy).RGBA()
			distinct[(r>>8)<<16|(g>>8)<<8|(bl>>8)] = true
		}
	}
	if len(distinct) < 4 {
		t.Fatalf("expected halftone tonal variation inside Skeleton, got %d colors", len(distinct))
	}
	// No cast shadow / flatness: the area outside the block stays page background.
	if !skeletonPixelNear(img, int(b.X)+int(b.W)+3, int(b.Y)+int(b.H/2), pal.Background, 10) {
		t.Fatal("expected flat Skeleton without shadow outside bounds")
	}
}

func TestSkeletonPatternTrimsBlankLinesAndDefaults(t *testing.T) {
	layout := parseSkeletonPattern("\n\n  --\n- \n\n")
	if len(layout.rows) != 2 || layout.cols != 4 {
		t.Fatalf("expected 2 rows with 4 columns after trimming, got rows=%d cols=%d", len(layout.rows), layout.cols)
	}
	// Leading space is a gap cell; trailing spaces are trimmed.
	cells := layout.cells(0)
	if len(cells) != 1 || cells[0].col != 2 || cells[0].length != 2 {
		t.Fatalf("unexpected row 0 cells: %+v", cells)
	}
	blank := parseSkeletonPattern(" \n\t\n")
	if len(blank.rows) != 1 || blank.cols != 1 || blank.rows[0][0] != '-' {
		t.Fatalf("blank pattern should default to single '-', got %+v", blank)
	}
}

func TestSkeletonDefaultDimensions(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		Skeleton(c)
	}, 200, 120)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleStatus, "Loading")
	if !ok {
		t.Fatal("expected default Loading status node for Skeleton")
	}
	if math.Abs(float64(info.Bounds.W-tok.Space(3))) > 0.5 || math.Abs(float64(info.Bounds.H-tok.Space(3))) > 0.5 {
		t.Fatalf("expected default %vx%v cell bounds, got %.1fx%.1f", tok.Space(3), tok.Space(3), info.Bounds.W, info.Bounds.H)
	}
}

func skeletonPixelsAfterAdvance(t *testing.T, tok theme.Tokens, opts *ui.TesterOptions, props SkeletonProps, d time.Duration) (before, after []byte) {
	t.Helper()
	props.Tokens = &tok
	view := func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(tok.Palette.Background).Padding(12).Children(func() {
			Skeleton(c, props)
		})
	}
	var tt *ui.Tester
	if opts != nil {
		tt = ui.NewTesterWith(view, 220, 120, *opts)
	} else {
		tt = ui.NewTester(view, 220, 120)
	}
	tt.Frame()
	before = append([]byte(nil), tt.Image().Pix...)
	tt.Advance(d)
	after = append([]byte(nil), tt.Image().Pix...)
	return before, after
}

func TestSkeletonAnimations(t *testing.T) {
	tok := theme.LightPaper()
	base := SkeletonProps{Pattern: "--------", Size: 20, Label: "加载"}

	shimmer := base
	before, after := skeletonPixelsAfterAdvance(t, tok, nil, shimmer, 400*time.Millisecond)
	if bytes.Equal(before, after) {
		t.Fatal("expected default SkeletonShimmer to animate")
	}

	fade := base
	fade.Animation = SkeletonFade
	before, after = skeletonPixelsAfterAdvance(t, tok, nil, fade, 300*time.Millisecond)
	if bytes.Equal(before, after) {
		t.Fatal("expected SkeletonFade to animate")
	}

	static := base
	static.Animation = SkeletonNone
	before, after = skeletonPixelsAfterAdvance(t, tok, nil, static, 400*time.Millisecond)
	if !bytes.Equal(before, after) {
		t.Fatal("expected SkeletonNone to stay static")
	}
}

func TestSkeletonReducedMotionStaysStill(t *testing.T) {
	tok := theme.LightPaper()
	before, after := skeletonPixelsAfterAdvance(t, tok, &ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	}, SkeletonProps{Pattern: "----", Size: 20}, 400*time.Millisecond)
	if !bytes.Equal(before, after) {
		t.Fatal("expected Skeleton to stay static when desktop requests reduced motion")
	}
}

func TestSkeletonManualPhaseIsDeterministic(t *testing.T) {
	tok := theme.LightPaper()
	phaseA := float32(0.15)
	phaseB := float32(0.55)
	beforeA, afterA := skeletonPixelsAfterAdvance(t, tok, nil, SkeletonProps{Pattern: "----", Size: 20, Phase: &phaseA}, 350*time.Millisecond)
	beforeB, _ := skeletonPixelsAfterAdvance(t, tok, nil, SkeletonProps{Pattern: "----", Size: 20, Phase: &phaseB}, 0)
	if !bytes.Equal(beforeA, afterA) {
		t.Fatal("expected explicit Phase to keep Skeleton fixed")
	}
	if bytes.Equal(beforeA, beforeB) {
		t.Fatal("expected different Phase values to render different shimmer frames")
	}
}

func TestSkeletonDarkHalftoneStaysLegible(t *testing.T) {
	tok := theme.DarkCarbon()
	pal := tok.Palette
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(pal.Background).Padding(16).Children(func() {
			Skeleton(c, SkeletonProps{
				Pattern:   "--------",
				Size:      20,
				Animation: SkeletonNone,
				Label:     "Dark placeholder",
			})
		})
	}, 260, 140)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleStatus, "Dark placeholder")
	if !ok {
		t.Fatal("missing Skeleton status node")
	}
	img := tt.Image()
	inner := 3
	total, lit := 0, 0
	threshold := int(pal.Surface.R) + 20
	for y := int(info.Bounds.Y) + inner; y < int(info.Bounds.Y+info.Bounds.H)-inner; y++ {
		for x := int(info.Bounds.X) + inner; x < int(info.Bounds.X+info.Bounds.W)-inner; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			total++
			if int(r>>8) > threshold {
				lit++
			}
		}
	}
	if total == 0 || float64(lit)/float64(total) < 0.15 {
		t.Fatalf("dark Skeleton halftone coverage too faint: %d/%d pixels above Surface+20", lit, total)
	}
}

func TestSkeletonThemeSwitch(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", theme.LightPaper()},
		{"dark", theme.DarkCarbon()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tok := tc.tok
			pal := tok.Palette
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c, tok)
				ui.Box(c).Fill().Background(pal.Background).Padding(16).Children(func() {
					Skeleton(c, SkeletonProps{
						Pattern:   "o ---\n-----",
						Size:      12,
						Animation: SkeletonNone,
						Label:     "主题占位",
					})
				})
			}, 200, 120)
			tt.Frame()

			info, ok := tt.AccessByRole(ui.RoleStatus, "主题占位")
			if !ok {
				t.Fatalf("%s: missing Skeleton status node", tc.name)
			}
			img := tt.Image()
			if !skeletonHasNear(img, info.Bounds, pal.Surface, 8) {
				t.Fatalf("%s: expected Surface fill", tc.name)
			}
			if !skeletonHasNear(img, info.Bounds, pal.BorderSubtle, 12) {
				t.Fatalf("%s: expected BorderSubtle outline", tc.name)
			}
			// The halftone ground must remain legible against Surface in both polarities.
			distinct := map[uint32]bool{}
			for yy := int(info.Bounds.Y) + 3; yy < int(info.Bounds.Y+info.Bounds.H)-3; yy++ {
				for xx := int(info.Bounds.X) + 3; xx < int(info.Bounds.X+info.Bounds.W)-3; xx++ {
					r, g, b, _ := img.At(xx, yy).RGBA()
					distinct[(r>>8)<<16|(g>>8)<<8|(b>>8)] = true
				}
			}
			if len(distinct) < 4 {
				t.Fatalf("%s: expected legible halftone tonal variation, got %d colors", tc.name, len(distinct))
			}
		})
	}
}
