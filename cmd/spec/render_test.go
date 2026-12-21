package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func saveShot(t *testing.T, dir, name string, tester *ui.Tester) {
	t.Helper()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	defer f.Close()
	if err := png.Encode(f, tester.Image()); err != nil {
		t.Fatalf("encode %s: %v", name, err)
	}
}

func TestSpecRenders(t *testing.T) {
	dir := os.Getenv("INK_SNAPSHOT_DIR")
	app := &specApp{grainOn: true}
	tt := ui.NewTester(app.view, 1180, 900)
	tt.Frame()
	saveShot(t, dir, "spec-01-light.png", tt)

	app.dark = true
	tt.Frame()
	saveShot(t, dir, "spec-02-dark.png", tt)
}
