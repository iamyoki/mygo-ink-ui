package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func saveShot(t *testing.T, dir, name string, tt *ui.Tester) {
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
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatalf("encode %s: %v", name, err)
	}
}

func TestStorybookRenders(t *testing.T) {
	dir := os.Getenv("INK_SNAPSHOT_DIR")
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.Frame()
	saveShot(t, dir, "sb-v7-button-light.png", tt)

	// Switch to dark mode on Button story.
	app.dark = true
	tt.Frame()
	saveShot(t, dir, "sb-v7-button-dark.png", tt)

	// Test copy-code clipboard button on Button story!
	app.dark = false
	tt.Frame()
	if err := tt.Click("复制代码"); err != nil {
		t.Fatalf("click copy code: %v", err)
	}
	if got := tt.Clipboard(); got == "" {
		t.Fatal("expected code snippet copied to clipboard")
	}

	// IconButton story.
	app.active = 1 // iconbutton
	tt.Frame()
	saveShot(t, dir, "sb-v7-iconbutton-light.png", tt)

	// DisplayBanner story.
	app.active = 8 // banner
	tt.Frame()
	saveShot(t, dir, "sb-v7-banner-light.png", tt)

	// Progress story (vertical dither beam).
	app.active = 7 // progress
	tt.Frame()
	saveShot(t, dir, "sb-v7-progress-light.png", tt)

	// Dynamic DotMatrix Poster story.
	app.active = 16 // poster
	tt.Frame()
	saveShot(t, dir, "sb-v7-poster-light.png", tt)
}
