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
	if len(app.stories) != 40 {
		t.Fatalf("expected 40 registered stories, got %d", len(app.stories))
	}
	tt := ui.NewTester(app.view, 1260, 1180)
	for i, st := range app.stories {
		app.active = i
		app.dark = false
		tt.Frame()
		if !tt.HasText(st.Name) {
			t.Errorf("story %q (%s): expected header %q rendered", st.ID, st.Pkg, st.Name)
		}
		for _, want := range []string{"Usage", "Examples", "CONTROLS", "ALL VARIANTS", "查看代码"} {
			if !tt.HasText(want) {
				t.Errorf("story %q: expected %q rendered", st.ID, want)
			}
		}
		if tt.HasText("LIVE CODE") {
			t.Errorf("story %q: explanatory LIVE CODE label should not render", st.ID)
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
		tt.Frame()
		saveShot(t, dir, "button-light.png", tt)

		// Usage card is interactive with always-open controls and live code.
		for _, want := range []string{"Usage", "Examples", "CONTROLS", "ALL VARIANTS", "查看代码"} {
			if !tt.HasText(want) {
				t.Errorf("expected %q on button story", want)
			}
		}

		app.dark = true
		tt.Frame()
		saveShot(t, dir, "button-dark.png", tt)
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

	if shouldCapture(filter, "table") {
		app.dark = false
		app.active = storyIndex(t, app, "table")
		tt.Frame()
		saveShot(t, dir, "table-light.png", tt)

		app.dark = true
		tt.Frame()
		saveShot(t, dir, "table-dark.png", tt)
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

	for _, id := range []string{"vfx-image", "vfx-texture", "vfx-gradient", "vfx-shadow", "vfx-filter"} {
		if shouldCapture(filter, id) {
			app.dark = false
			app.active = storyIndex(t, app, id)
			tt.Frame()
			saveShot(t, dir, id+".png", tt)
		}
	}
}

func TestCodeCopyUpdatesClipboard(t *testing.T) {
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	app.active = storyIndex(t, app, "button")
	tt.Frame()

	if err := tt.Click("复制代码"); err != nil {
		t.Fatalf("click copy code: %v", err)
	}
	if got := tt.Clipboard(); got == "" {
		t.Fatal("expected usage snippet copied to clipboard")
	}
}

func TestCodeToggleStaysCentered(t *testing.T) {
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	app.active = storyIndex(t, app, "button")
	tt.Frame()

	before, ok := tt.Find("查看代码")
	if !ok {
		t.Fatal("collapsed code toggle not found")
	}
	if err := tt.Click("查看代码"); err != nil {
		t.Fatalf("expand usage code: %v", err)
	}
	tt.Frame()
	after, ok := tt.Find("收起代码")
	if !ok {
		t.Fatal("expanded code toggle not found")
	}

	centerX := func(r ui.Rect) float32 { return r.X + r.W/2 }
	if dx := centerX(after) - centerX(before); dx < -1 || dx > 1 {
		t.Fatalf("code toggle moved horizontally by %.1fpx (collapsed %.1f, expanded %.1f)", dx, centerX(before), centerX(after))
	}
	if after.Y < before.Y-1 {
		t.Fatalf("expanded code panel is shorter than collapsed: toggle y %.1f -> %.1f", before.Y, after.Y)
	}
	if after.X > 700 {
		t.Fatalf("expanded code toggle jumped to the right edge: x=%.1f", after.X)
	}

	if err := tt.Click("收起代码"); err != nil {
		t.Fatalf("collapse usage code: %v", err)
	}
	tt.Frame()
	if !tt.HasText("查看代码") {
		t.Fatal("collapsed code toggle did not return")
	}
}

func TestSnippetCallClosesInvocation(t *testing.T) {
	if got, want := snippetCall(`actions.Button(c, "OK"`, "actions.ButtonProps"), `actions.Button(c, "OK")`; got != want {
		t.Fatalf("snippetCall without fields = %q, want %q", got, want)
	}
	got := snippetCall("vfx.Image(c, bmp", "vfx.ImageProps", "Mode: vfx.StylizeBayer")
	want := "vfx.Image(c, bmp, vfx.ImageProps{\n\tMode: vfx.StylizeBayer,\n})"
	if got != want {
		t.Fatalf("snippetCall with fields = %q, want %q", got, want)
	}
}
