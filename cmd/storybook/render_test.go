package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func storyIndex(t *testing.T, app *storybookApp, id string) int {
	t.Helper()
	for i, s := range app.stories {
		if s.ID == id {
			return i
		}
	}
	t.Fatalf("story %q not found", id)
	return -1
}

func parseStoryFilter(raw string) map[string]bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	filter := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		if id := strings.TrimSpace(part); id != "" {
			filter[id] = true
		}
	}
	if len(filter) == 0 {
		return nil
	}
	return filter
}

func shouldCapture(filter map[string]bool, id string) bool {
	return filter == nil || filter[id]
}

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

func TestAllStoriesRender(t *testing.T) {
	app := newStorybookApp()
	if len(app.stories) != 29 {
		t.Fatalf("expected 29 registered stories, got %d", len(app.stories))
	}
	tt := ui.NewTester(app.view, 1260, 1180)
	for i, st := range app.stories {
		app.active = i
		app.dark = false
		tt.Frame()
		if !tt.HasText(st.Name) {
			t.Errorf("story %q (%s): expected header %q rendered", st.ID, st.Pkg, st.Name)
		}
	}
}

func TestStorybookRenders(t *testing.T) {
	dir := os.Getenv("INK_SNAPSHOT_DIR")
	filter := parseStoryFilter(os.Getenv("INK_SNAPSHOT_STORY"))
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)

	if shouldCapture(filter, "button") {
		app.dark = false
		app.active = storyIndex(t, app, "button")
		// Default collapsed state (both Controls and Code hidden).
		tt.Frame()
		saveShot(t, dir, "button-collapsed.png", tt)

		// Expanded Primary block (both Controls and Code visible, full-height Controls column).
		app.openControls["btn-pri"] = true
		app.openCode["btn-pri"] = true
		tt.Frame()
		saveShot(t, dir, "button-expanded-light.png", tt)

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
		saveShot(t, dir, "button-expanded-dark.png", tt)
	}

	if shouldCapture(filter, "input") {
		app.dark = false
		app.active = storyIndex(t, app, "input")
		tt.Frame()
		saveShot(t, dir, "input-light.png", tt)
	}

	if shouldCapture(filter, "select") {
		// Verify OPEN dropdown rendering & shadow layering.
		app.dark = false
		app.active = storyIndex(t, app, "select")
		tt.Frame()
		if err := tt.Click("Cobalt Blue · 钴蓝"); err != nil {
			t.Fatalf("open select in snapshot test: %v", err)
		}
		tt.Frame()
		saveShot(t, dir, "select-open-light.png", tt)
	}

	if shouldCapture(filter, "accordion") {
		app.dark = false
		app.active = storyIndex(t, app, "accordion")
		tt.Frame()
		saveShot(t, dir, "accordion-light.png", tt)
	}

	if shouldCapture(filter, "segmented") {
		app.dark = false
		app.active = storyIndex(t, app, "segmented")
		tt.Frame()
		saveShot(t, dir, "segmented-light.png", tt)
	}

	if shouldCapture(filter, "menu") {
		app.dark = false
		app.active = storyIndex(t, app, "menu")
		tt.Frame()
		if err := tt.Click("更多操作"); err != nil {
			t.Fatalf("open menu in snapshot test: %v", err)
		}
		tt.Frame()
		saveShot(t, dir, "menu-open-light.png", tt)
	}

	if shouldCapture(filter, "surface") {
		app.dark = false
		app.active = storyIndex(t, app, "surface")
		tt.Frame()
		saveShot(t, dir, "surface-light.png", tt)
		app.dark = true
		tt.Frame()
		saveShot(t, dir, "surface-dark.png", tt)
	}

	for _, id := range []string{"vfx-texture", "vfx-gradient", "vfx-shadow", "vfx-filter"} {
		if shouldCapture(filter, id) {
			app.dark = false
			app.active = storyIndex(t, app, id)
			tt.Frame()
			saveShot(t, dir, id+".png", tt)
		}
	}
}
