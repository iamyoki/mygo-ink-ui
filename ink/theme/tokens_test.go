package theme

import "testing"

func TestPaletteContrast(t *testing.T) {
	editions := []Tokens{LightPaper(), DarkCarbon()}
	for _, ed := range editions {
		p := ed.Palette
		checks := []struct {
			name string
			fg   float64
			min  float64
		}{
			{"Text on Background", ContrastRatio(p.Text, p.Background), 10.0},
			{"Text on Surface", ContrastRatio(p.Text, p.Surface), 10.0},
			{"TextMuted on Background", ContrastRatio(p.TextMuted, p.Background), 4.5},
			{"TextMuted on Surface", ContrastRatio(p.TextMuted, p.Surface), 4.5},
			{"Text on Control", ContrastRatio(p.Text, p.Control), 10.0},
			{"AccentText on Accent", ContrastRatio(p.AccentText, p.Accent), 4.5},
			{"StampText on Stamp", ContrastRatio(p.StampText, p.Stamp), 4.5},
			{"SuccessText on Success", ContrastRatio(p.SuccessText, p.Success), 4.5},
			{"WarningText on Warning", ContrastRatio(p.WarningText, p.Warning), 4.5},
			{"DangerText on Danger", ContrastRatio(p.DangerText, p.Danger), 4.5},
			{"BorderOnInk on Border", ContrastRatio(p.BorderOnInk, p.Border), 10.0},
			{"InverseText on Inverse", ContrastRatio(p.InverseText, p.Inverse), 10.0},
		}
		for _, ch := range checks {
			if ch.fg < ch.min {
				t.Errorf("%s: %s contrast = %.2f, want >= %.2f", p.Name, ch.name, ch.fg, ch.min)
			}
		}
	}
}

func TestGrainOpacityClamping(t *testing.T) {
	base := LightPaper()
	if got := base.WithGrainOpacity(-0.2).GrainOpacity; got != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
	if got := base.WithGrainOpacity(0.5).GrainOpacity; got != 0.12 {
		t.Fatalf("expected 0.12, got %v", got)
	}
	if !base.WithInstantMotion(true).Motion.Instant {
		t.Fatalf("expected Instant motion enabled")
	}
	if base.Motion.PressCollapse != 0.5 {
		t.Fatalf("expected PressCollapse=0.5, got %v", base.Motion.PressCollapse)
	}
}

func TestHalftoneInkPolarity(t *testing.T) {
	light := LightPaper().Palette
	if light.HalftoneInk.R >= light.Surface.R {
		t.Fatalf("light HalftoneInk should be darker than Surface: ink=%+v surface=%+v", light.HalftoneInk, light.Surface)
	}
	dark := DarkCarbon().Palette
	if dark.HalftoneInk.R <= dark.Surface.R {
		t.Fatalf("dark HalftoneInk should be lighter than Surface: ink=%+v surface=%+v", dark.HalftoneInk, dark.Surface)
	}
	if dark.HalftoneInk.A == 0 || dark.HalftoneInk.A == 255 {
		t.Fatalf("dark HalftoneInk should be a translucent wash, got alpha=%d", dark.HalftoneInk.A)
	}
}

func TestWithAlphaAndResolve(t *testing.T) {
	base := LightPaper()
	got := WithAlpha(base.Palette.Accent, 0.5)
	if got.R != base.Palette.Accent.R || got.G != base.Palette.Accent.G || got.B != base.Palette.Accent.B || got.A == 255 {
		t.Fatalf("unexpected WithAlpha result: %+v", got)
	}
	if WithAlpha(base.Palette.Accent, -1).A != 0 {
		t.Fatalf("expected negative alpha clamped to 0")
	}
	if WithAlpha(base.Palette.Accent, 2).A != 255 {
		t.Fatalf("expected >1 alpha clamped to 255")
	}
}

func TestPresetNamesAreNeutral(t *testing.T) {
	if got := LightPaper().Palette.Name; got != "LightPaper" {
		t.Errorf("LightPaper().Palette.Name = %q, want %q", got, "LightPaper")
	}
	if got := DarkCarbon().Palette.Name; got != "DarkCarbon" {
		t.Errorf("DarkCarbon().Palette.Name = %q, want %q", got, "DarkCarbon")
	}
}
