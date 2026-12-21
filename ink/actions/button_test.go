package actions

import (
	"image/color"
	"math"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestButtonClickAndDisabled(t *testing.T) {
	tok := theme.LightPaper()
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Row(c).Gap(12).Children(func() {
			if Button(c, "Save", ButtonProps{Variant: Primary}).Clicked() {
				clicks++
			}
			if Button(c, "Locked", ButtonProps{Disabled: true}).Clicked() {
				clicks += 100
			}
		})
	}, 400, 120)
	tt.Frame()

	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("expected clicks=1, got %d", clicks)
	}
	_ = tt.Click("Locked")
	if clicks != 1 {
		t.Fatalf("disabled button should not increment clicks, got %d", clicks)
	}
}

func TestButtonVerticalTextCentering(t *testing.T) {
	tok := theme.LightPaper()
	accent := tok.Palette.Accent
	white := tok.Palette.AccentText

	cases := []struct {
		name      string
		label     string
		compact   bool
		maxAbsDif float64
	}{
		{"cjk_normal", "确认提交", false, 1.0},
		{"latin_normal_nodesc", "SAVE", false, 1.0},
		{"latin_normal_desc", "Primary", false, 3.0}, // 'y' descender extends below baseline
		{"cjk_compact", "确认", true, 1.0},
		{"latin_compact", "Save", true, 1.0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c, tok)
				ui.Box(c).Fill().Background(tok.Palette.Surface).Center().Children(func() {
					Button(c, tc.label, ButtonProps{Variant: Primary, Compact: tc.compact})
				})
			}, 260, 90)
			tt.Frame()
			img := tt.Image()
			b := img.Bounds()

			// Locate the blue Primary button fill box.
			bx0, by0, bx1, by1 := b.Max.X, b.Max.Y, -1, -1
			nearAccent := func(px color.Color) bool {
				r, g, bl, _ := px.RGBA()
				dr := int(r>>8) - int(accent.R)
				dg := int(g>>8) - int(accent.G)
				db := int(bl>>8) - int(accent.B)
				return dr*dr+dg*dg+db*db < 400
			}
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if nearAccent(img.At(x, y)) {
						if x < bx0 {
							bx0 = x
						}
						if x > bx1 {
							bx1 = x
						}
						if y < by0 {
							by0 = y
						}
						if y > by1 {
							by1 = y
						}
					}
				}
			}
			if bx1 < 0 {
				t.Fatalf("could not find Primary button fill")
			}

			// Inside button fill (inset by 2px to avoid border), locate foreground text ink.
			tx0, tx1 := bx1, bx0
			ty0, ty1 := by1, by0
			for y := by0 + 2; y <= by1-2; y++ {
				for x := bx0 + 2; x <= bx1-2; x++ {
					r, g, bl, _ := img.At(x, y).RGBA()
					// Distance toward white text vs blue fill.
					dr := int(r>>8) - int(accent.R)
					dg := int(g>>8) - int(accent.G)
					db := int(bl>>8) - int(accent.B)
					dWhite := (int(r>>8)-int(white.R))*(int(r>>8)-int(white.R)) +
						(int(g>>8)-int(white.G))*(int(g>>8)-int(white.G)) +
						(int(bl>>8)-int(white.B))*(int(bl>>8)-int(white.B))
					if dr*dr+dg*dg+db*db > 2500 && dWhite < 45000 {
						if x < tx0 {
							tx0 = x
						}
						if x > tx1 {
							tx1 = x
						}
						if y < ty0 {
							ty0 = y
						}
						if y > ty1 {
							ty1 = y
						}
					}
				}
			}
			leftGap := tx0 - bx0
			rightGap := bx1 - tx1
			topGap := ty0 - by0
			botGap := by1 - ty1
			t.Logf("%s: btn=%dx%d, text=%dx%d, L=%d R=%d (hDiff=%d), T=%d B=%d (vDiff=%d)",
				tc.name, bx1-bx0+1, by1-by0+1, tx1-tx0+1, ty1-ty0+1, leftGap, rightGap, leftGap-rightGap, topGap, botGap, topGap-botGap)
			if math.Abs(float64(leftGap-rightGap)) > 1.0 {
				t.Errorf("text not horizontally centered: leftGap=%d rightGap=%d (hDiff=%d)", leftGap, rightGap, leftGap-rightGap)
			}
			if math.Abs(float64(topGap-botGap)) > tc.maxAbsDif {
				t.Errorf("text not vertically centered: topGap=%d botGap=%d (vDiff=%d, max=%.0f)", topGap, botGap, topGap-botGap, tc.maxAbsDif)
			}
		})
	}
}
