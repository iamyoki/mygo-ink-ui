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
	if got := base.WithInstantMotion(true).StepDuration(); got != 0 {
		t.Fatalf("expected 0 duration in instant mode, got %v", got)
	}
}
