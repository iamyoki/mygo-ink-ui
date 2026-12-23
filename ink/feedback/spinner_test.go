package feedback

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestSpinnerSizesAndLabels(t *testing.T) {
	tok := theme.LightPaper()

	t.Run("label is visible and names the progress indicator", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			Spinner(c, SpinnerProps{Label: "加载中", Size: SpinnerRegular})
		}, 240, 100)
		tt.Frame()

		if !tt.HasText("加载中") {
			t.Fatal("expected spinner label text to render")
		}
		if _, ok := tt.AccessByRole(ui.RoleProgress, "加载中"); !ok {
			t.Fatal("expected accessible spinner named by Label")
		}
	})

	t.Run("empty label keeps a fallback accessible name", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			Spinner(c)
		}, 240, 100)
		tt.Frame()

		if _, ok := tt.AccessByRole(ui.RoleProgress, "Loading"); !ok {
			t.Fatal("expected fallback accessible name Loading")
		}
	})

	t.Run("compact is smaller than regular", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
				Spinner(c, SpinnerProps{Label: "常规", Size: SpinnerRegular})
				Spinner(c, SpinnerProps{Label: "紧凑", Size: SpinnerCompact})
			})
		}, 240, 140)
		tt.Frame()

		regular, ok := tt.AccessByRole(ui.RoleProgress, "常规")
		if !ok {
			t.Fatal("regular spinner not found")
		}
		compact, ok := tt.AccessByRole(ui.RoleProgress, "紧凑")
		if !ok {
			t.Fatal("compact spinner not found")
		}
		if compact.Bounds.H >= regular.Bounds.H {
			t.Fatalf("expected compact spinner height < regular: compact=%.1f regular=%.1f", compact.Bounds.H, regular.Bounds.H)
		}
	})
}

func spinnerPixelsAfterAdvance(t *testing.T, tok theme.Tokens, opts *ui.TesterOptions, props SpinnerProps, d time.Duration) (before, after []byte) {
	t.Helper()
	props.Tokens = &tok
	view := func(c *ui.Context) {
		theme.Apply(c, tok)
		Spinner(c, props)
	}
	var tt *ui.Tester
	if opts != nil {
		tt = ui.NewTesterWith(view, 160, 100, *opts)
	} else {
		tt = ui.NewTester(view, 160, 100)
	}
	tt.Frame()
	before = append([]byte(nil), tt.Image().Pix...)
	tt.Advance(d)
	after = append([]byte(nil), tt.Image().Pix...)
	return before, after
}

func TestSpinnerAnimatesByDefault(t *testing.T) {
	tok := theme.LightPaper() // default tokens still animate loading indicators
	before, after := spinnerPixelsAfterAdvance(t, tok, nil, SpinnerProps{Label: "加载中"}, 350*time.Millisecond)
	if bytes.Equal(before, after) {
		t.Fatal("expected spinner to animate by default")
	}
}

func TestSpinnerStaticMotionStaysStill(t *testing.T) {
	tok := theme.LightPaper()
	before, after := spinnerPixelsAfterAdvance(t, tok, nil, SpinnerProps{Label: "加载中", Motion: SpinnerStatic}, 400*time.Millisecond)
	if !bytes.Equal(before, after) {
		t.Fatal("expected spinner to stay static with Motion: SpinnerStatic")
	}
}

func TestSpinnerReducedMotionPreferenceStaysStill(t *testing.T) {
	tok := theme.LightPaper()
	before, after := spinnerPixelsAfterAdvance(t, tok, &ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	}, SpinnerProps{Label: "加载中"}, 400*time.Millisecond)
	if !bytes.Equal(before, after) {
		t.Fatal("expected spinner to stay static when desktop requests reduced motion")
	}
}

func TestSpinnerManualPhaseIsDeterministic(t *testing.T) {
	tok := theme.LightPaper()
	phaseZero := float32(0)
	phaseHalf := float32(0.5)
	beforeA, afterA := spinnerPixelsAfterAdvance(t, tok, nil, SpinnerProps{Phase: &phaseZero}, 350*time.Millisecond)
	beforeB, _ := spinnerPixelsAfterAdvance(t, tok, nil, SpinnerProps{Phase: &phaseHalf}, 0)
	if !bytes.Equal(beforeA, afterA) {
		t.Fatal("expected explicit Phase to keep the spinner frame fixed")
	}
	if bytes.Equal(beforeA, beforeB) {
		t.Fatal("expected different explicit Phase values to render different frames")
	}
}

func TestSpinnerStylesRenderDistinctMarks(t *testing.T) {
	tok := theme.LightPaper()
	pal := tok.Palette
	phase := float32(0.25)
	var shots [][]byte
	for _, style := range []SpinnerStyle{SpinnerRing, SpinnerDots, SpinnerTicks} {
		style := style
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			Spinner(c, SpinnerProps{Style: style, Phase: &phase, Tokens: &tok})
		}, 120, 100)
		tt.Frame()
		img := tt.Image()
		if !imageHasColor(img, pal.Background, 2) {
			t.Fatalf("style %d: expected background pixels", style)
		}
		if !imageHasAccent(img, pal.Accent, 20) {
			t.Fatalf("style %d: expected cobalt accent pixels", style)
		}
		shots = append(shots, append([]byte(nil), img.Pix...))
	}
	for i := 1; i < len(shots); i++ {
		if bytes.Equal(shots[0], shots[i]) {
			t.Fatalf("expected spinner style %d to render differently from style 0", i)
		}
	}
}

func imageHasColor(img *image.RGBA, want ui.Color, tolerance int) bool {
	target := [3]int{int(want.R), int(want.G), int(want.B)}
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if absInt(int(r>>8)-target[0]) <= tolerance &&
				absInt(int(g>>8)-target[1]) <= tolerance &&
				absInt(int(b>>8)-target[2]) <= tolerance {
				return true
			}
		}
	}
	return false
}

func imageHasAccent(img *image.RGBA, accent ui.Color, tolerance int) bool {
	return imageHasColor(img, accent, tolerance)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
