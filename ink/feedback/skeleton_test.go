package feedback

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func pixelNear(img *image.RGBA, x, y int, want ui.Color) bool {
	if !image.Pt(x, y).In(img.Bounds()) {
		return false
	}
	r, g, b, _ := img.At(x, y).RGBA()
	dr := int(r>>8) - int(want.R)
	dg := int(g>>8) - int(want.G)
	db := int(b>>8) - int(want.B)
	return dr*dr+dg*dg+db*db <= 100
}

func nearColor(c color.Color, want ui.Color) bool {
	r, g, b, _ := c.RGBA()
	dr := int(r>>8) - int(want.R)
	dg := int(g>>8) - int(want.G)
	db := int(b>>8) - int(want.B)
	return dr*dr+dg*dg+db*db <= 100
}

func TestSkeletonSingleBlock(t *testing.T) {
	tok := theme.LightPaper()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(tok.Palette.Background).Padding(16).Children(func() {
			Skeleton(c, SkeletonProps{Width: 180, Height: 48, Label: "加载占位"})
		})
	}, 300, 140)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleStatus, "加载占位")
	if !ok {
		t.Fatal("could not locate Skeleton accessibility node")
	}
	if math.Abs(float64(info.Bounds.W-180)) > 0.5 || math.Abs(float64(info.Bounds.H-48)) > 0.5 {
		t.Fatalf("expected exact 180x48 placeholder bounds, got %.1fx%.1f", info.Bounds.W, info.Bounds.H)
	}
	if !info.Busy {
		t.Fatal("expected Skeleton status to report busy")
	}

	img := tt.Image()
	bx := int(math.Round(float64(info.Bounds.X)))
	by := int(math.Round(float64(info.Bounds.Y)))
	bw := int(math.Round(float64(info.Bounds.W)))
	bh := int(math.Round(float64(info.Bounds.H)))

	if !pixelNear(img, bx+bw/2, by+bh/2, tok.Palette.SurfaceSunken) {
		t.Fatal("expected Skeleton fill to use SurfaceSunken")
	}

	foundBorder := false
	for x := bx; x < bx+bw && !foundBorder; x++ {
		for _, y := range []int{by, by + 1, by + bh - 2, by + bh - 1} {
			if nearColor(img.At(x, y), tok.Palette.BorderSubtle) {
				foundBorder = true
				break
			}
		}
	}
	if !foundBorder {
		t.Fatal("expected Skeleton border to use BorderSubtle")
	}

	if !pixelNear(img, bx+bw+2, by+bh/2, tok.Palette.Background) {
		t.Fatal("expected flat Skeleton with no cast shadow outside its bounds")
	}
	if !pixelNear(img, bx+bw/2, by+bh+2, tok.Palette.Background) {
		t.Fatal("expected flat Skeleton with no cast shadow below its bounds")
	}
}

func checkSkeletonMultiline(t *testing.T, tok theme.Tokens) {
	t.Helper()
	const (
		width   = 200
		height  = 12
		lines   = 3
		lineGap = 8
	)
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(tok.Palette.Background).Padding(16).Children(func() {
			Skeleton(c, SkeletonProps{Width: width, Height: height, Lines: lines, Label: "多行占位"})
		})
	}, 320, 160)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleStatus, "多行占位")
	if !ok {
		t.Fatal("could not locate multiline Skeleton accessibility node")
	}
	wantH := float32(lines*height + (lines-1)*lineGap)
	if math.Abs(float64(info.Bounds.W-width)) > 0.5 || math.Abs(float64(info.Bounds.H-wantH)) > 0.5 {
		t.Fatalf("expected %dx%.0f multiline placeholder bounds, got %.1fx%.1f", width, wantH, info.Bounds.W, info.Bounds.H)
	}

	img := tt.Image()
	bx := int(math.Round(float64(info.Bounds.X)))
	by := int(math.Round(float64(info.Bounds.Y)))
	bw := int(math.Round(float64(info.Bounds.W)))

	for i := 0; i < lines; i++ {
		cy := by + i*(height+lineGap) + height/2
		if !pixelNear(img, bx+bw/2, cy, tok.Palette.SurfaceSunken) {
			t.Fatalf("expected line %d fill to use SurfaceSunken", i)
		}
		if i < lines-1 {
			gy := by + (i+1)*height + i*lineGap + lineGap/2
			if !pixelNear(img, bx+bw/2, gy, tok.Palette.Background) {
				t.Fatalf("expected gap %d between lines to stay background", i)
			}
		}
	}
}

func TestSkeletonMultiline(t *testing.T) {
	checkSkeletonMultiline(t, theme.LightPaper())
}

func TestSkeletonThemeSwitch(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(tok.Palette.Background).Padding(16).Children(func() {
			Skeleton(c, SkeletonProps{Width: 200, Height: 40, Label: "主题占位"})
		})
	}, 300, 120)
	tt.Frame()

	checkFillAndBorder := func(label string, want theme.Tokens) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleStatus, "主题占位")
		if !ok {
			t.Fatalf("%s: could not locate Skeleton accessibility node", label)
		}
		img := tt.Image()
		bx := int(math.Round(float64(info.Bounds.X)))
		by := int(math.Round(float64(info.Bounds.Y)))
		bw := int(math.Round(float64(info.Bounds.W)))
		bh := int(math.Round(float64(info.Bounds.H)))
		if !pixelNear(img, bx+bw/2, by+bh/2, want.Palette.SurfaceSunken) {
			t.Fatalf("%s: expected SurfaceSunken fill", label)
		}
		foundBorder := false
		for x := bx; x < bx+bw && !foundBorder; x++ {
			for _, y := range []int{by, by + 1, by + bh - 2, by + bh - 1} {
				if nearColor(img.At(x, y), want.Palette.BorderSubtle) {
					foundBorder = true
					break
				}
			}
		}
		if !foundBorder {
			t.Fatalf("%s: expected BorderSubtle border", label)
		}
		if !pixelNear(img, bx+bw+2, by+bh/2, want.Palette.Background) {
			t.Fatalf("%s: expected flat background outside placeholder", label)
		}
	}

	checkFillAndBorder("light", tok)

	tok = theme.DarkCarbon()
	tt.Frame()
	checkFillAndBorder("dark", tok)
	checkSkeletonMultiline(t, theme.DarkCarbon())
}

func TestSkeletonDefaults(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Skeleton(c)
		})
	}, 300, 120)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleStatus, "Loading")
	if !ok {
		t.Fatal("expected default Loading status node for Skeleton")
	}
	if math.Abs(float64(info.Bounds.H-tok.Space(3))) > 0.5 {
		t.Fatalf("expected default height %.1f, got %.1f", tok.Space(3), info.Bounds.H)
	}
	if info.Bounds.W <= 0 {
		t.Fatalf("expected default skeleton to fill available width, got %.1f", info.Bounds.W)
	}
}
