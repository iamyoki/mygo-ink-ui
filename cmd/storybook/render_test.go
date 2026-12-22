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

	// Default collapsed state (both Controls and Code hidden).
	tt.Frame()
	saveShot(t, dir, "sb-v8-button-collapsed.png", tt)

	// Expanded Primary block (both Controls and Code visible, full-height Controls column).
	app.openControls["btn-pri"] = true
	app.openCode["btn-pri"] = true
	tt.Frame()
	saveShot(t, dir, "sb-v8-button-expanded-light.png", tt)

	// Verify IconButton copy-code action copies snippet to clipboard.
	if err := tt.Click("复制代码"); err != nil {
		t.Fatalf("click copy code: %v", err)
	}
	if got := tt.Clipboard(); got == "" {
		t.Fatal("expected code snippet copied to clipboard")
	}

	// Dark mode with expanded Primary block.
	app.dark = true
	tt.Frame()
	saveShot(t, dir, "sb-v8-button-expanded-dark.png", tt)

	// Input page (light mode, verifying unified padding & clean border).
	app.dark = false
	app.active = 2 // input
	tt.Frame()
	saveShot(t, dir, "sb-v15-input-light.png", tt)

	// Select page (light mode, verifying OPEN dropdown rendering & shadow layering).
	app.active = 5 // select
	tt.Frame()
	if err := tt.Click("Cobalt Blue · 钴蓝"); err != nil {
		t.Fatalf("open select in snapshot test: %v", err)
	}
	tt.Frame()
	saveShot(t, dir, "sb-v16-select-open-light.png", tt)

	// Accordion page.
	app.active = 13 // accordion
	tt.Frame()
	saveShot(t, dir, "sb-v18-accordion-light.png", tt)

	// Segmented page.
	app.active = 15 // segmented
	tt.Frame()
	saveShot(t, dir, "sb-v18-segmented-light.png", tt)

	// Menu page (OPEN state!).
	app.active = 20 // menu
	tt.Frame()
	if err := tt.Click("更多操作"); err != nil {
		t.Fatalf("open menu in snapshot test: %v", err)
	}
	tt.Frame()
	saveShot(t, dir, "sb-v18-menu-open-light.png", tt)

	// Surface page (light & dark, verifying global grain switch inside Surface component).
	app.dark = false
	app.active = len(stories) - 5 // surface
	tt.Frame()
	saveShot(t, dir, "sb-v19-surface-light.png", tt)
	app.dark = true
	tt.Frame()
	saveShot(t, dir, "sb-v19-surface-dark.png", tt)

	// VFX pages (light mode visual verification).
	app.dark = false
	app.active = len(stories) - 4 // vfx-texture
	tt.Frame()
	saveShot(t, dir, "sb-v20-vfx-texture.png", tt)
	app.active = len(stories) - 3 // vfx-gradient
	tt.Frame()
	saveShot(t, dir, "sb-v20-vfx-gradient.png", tt)
	app.active = len(stories) - 2 // vfx-shadow
	tt.Frame()
	saveShot(t, dir, "sb-v20-vfx-shadow.png", tt)
	app.active = len(stories) - 1 // vfx-filter
	tt.Frame()
	saveShot(t, dir, "sb-v20-vfx-filter.png", tt)
}
