package feedback

import (
	"bytes"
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
			Spinner(c, SpinnerProps{Label: "建立索引", Size: SpinnerRegular})
		}, 240, 100)
		tt.Frame()

		if !tt.HasText("建立索引") {
			t.Fatal("expected spinner label text to render")
		}
		if _, ok := tt.AccessByRole(ui.RoleProgress, "建立索引"); !ok {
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

func TestSpinnerInstantMotionModeStaysStill(t *testing.T) {
	tok := theme.LightPaper() // default Motion.Instant = true: zero-animation mode
	before, after := spinnerPixelsAfterAdvance(t, tok, nil, SpinnerProps{Label: "加载中"}, 400*time.Millisecond)
	if !bytes.Equal(before, after) {
		t.Fatal("expected spinner to stay static with Motion.Instant enabled")
	}
}

func TestSpinnerReducedMotionPreferenceStaysStill(t *testing.T) {
	tok := theme.LightPaper().WithInstantMotion(false)
	before, after := spinnerPixelsAfterAdvance(t, tok, &ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	}, SpinnerProps{Label: "加载中"}, 400*time.Millisecond)
	if !bytes.Equal(before, after) {
		t.Fatal("expected spinner to stay static when desktop requests reduced motion")
	}
}

func TestSpinnerAnimatesWhenMotionAllowed(t *testing.T) {
	tok := theme.LightPaper().WithInstantMotion(false)
	before, after := spinnerPixelsAfterAdvance(t, tok, nil, SpinnerProps{Label: "加载中"}, 350*time.Millisecond)
	if bytes.Equal(before, after) {
		t.Fatal("expected spinner spokes to advance when instant motion mode is off")
	}
}

func TestSpinnerManualPhaseIsDeterministic(t *testing.T) {
	tok := theme.LightPaper().WithInstantMotion(false)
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
