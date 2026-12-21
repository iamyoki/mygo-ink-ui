package lucide

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLazyCachingAndRender(t *testing.T) {
	icons := []struct {
		name string
		fn   func() *ui.SVG
	}{
		{"Check", Check},
		{"X", X},
		{"Search", Search},
		{"Sun", Sun},
		{"Moon", Moon},
		{"FileText", FileText},
		{"Printer", Printer},
		{"Info", Info},
		{"TriangleAlert", TriangleAlert},
		{"Layers", Layers},
	}

	for _, ic := range icons {
		a := ic.fn()
		if a == nil {
			t.Fatalf("%s() returned nil", ic.name)
		}
		b := ic.fn()
		if a != b {
			t.Fatalf("%s() did not return cached *ui.SVG pointer", ic.name)
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(8).Children(func() {
			ui.Icon(c, Search()).Size(16, 16)
			ui.Icon(c, Check()).Size(16, 16)
		})
	}, 120, 60)
	tt.Frame()
}
