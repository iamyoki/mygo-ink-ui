package vfx

import "testing"

func TestShadersCompiled(t *testing.T) {
	checks := []struct {
		name string
		ok   bool
	}{
		{"risograph", risoShader != nil},
		{"screen", screenShader != nil},
		{"shadow", shadowShader != nil},
		{"gradient", gradShader != nil},
		{"scanProgress", scanProgShader != nil},
		{"stylize", stylizeShader != nil},
		{"reveal", revealShader != nil},
		{"filter", filterShader != nil},
	}
	for _, ch := range checks {
		if !ch.ok {
			t.Errorf("shader %s failed to compile", ch.name)
		}
	}
}

func TestBuildPaperImageDeterministic(t *testing.T) {
	a := buildPaperImage(42, false)
	b := buildPaperImage(42, false)
	if len(a.Pix) != len(b.Pix) {
		t.Fatalf("pixel length mismatch: %d vs %d", len(a.Pix), len(b.Pix))
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			t.Fatalf("pixel mismatch at byte %d: %d vs %d", i, a.Pix[i], b.Pix[i])
		}
	}
}
