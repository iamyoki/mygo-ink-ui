package main

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
)

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || (r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF) {
			return true
		}
	}
	return false
}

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
	appEN := newStorybookApp()
	appZH := newStorybookApp()
	if len(appEN.stories) != 40 {
		t.Fatalf("expected 40 registered stories, got %d", len(appEN.stories))
	}
	ttEN := ui.NewTester(appEN.view, 1260, 1180)
	ttZH := ui.NewTester(appZH.view, 1260, 1180)
	ttEN.SetLocale("en")
	ttZH.SetLocale("zh-Hans")

	for i, st := range appEN.stories {
		appEN.openStoryByIndex(i)
		appEN.dark = false
		appZH.openStoryByIndex(i)
		appZH.dark = false

		if strings.TrimSpace(st.Summary) == "" {
			t.Errorf("story %q: Summary (EN) must not be empty", st.ID)
		} else if containsCJK(st.Summary) {
			t.Errorf("story %q: EN Summary must not contain CJK: %q", st.ID, st.Summary)
		}
		if strings.TrimSpace(st.SummaryZH) == "" {
			t.Errorf("story %q: SummaryZH must not be empty", st.ID)
		} else if !containsCJK(st.SummaryZH) {
			t.Errorf("story %q: SummaryZH should contain CJK: %q", st.ID, st.SummaryZH)
		}

		// English (default) mode.
		ttEN.Frame()
		if !ttEN.HasText(st.Name) {
			t.Errorf("story %q (%s) [EN]: expected header %q rendered", st.ID, st.Pkg, st.Name)
		}
		if !ttEN.HasText(st.Summary) {
			t.Errorf("story %q [EN]: expected English summary rendered", st.ID)
		}
		for _, want := range []string{"Usage", "Examples", "CONTROLS", "ALL VARIANTS", "View code", "Reset"} {
			if !ttEN.HasText(want) {
				t.Errorf("story %q [EN]: expected %q rendered", st.ID, want)
			}
		}
		if ttEN.HasText("LIVE CODE") {
			t.Errorf("story %q [EN]: explanatory LIVE CODE label should not render", st.ID)
		}
		ttEN.SetClipboard("")
		if err := ttEN.Click("Copy code"); err != nil {
			t.Errorf("story %q [EN]: click Copy code: %v", st.ID, err)
		}
		enSnippet := ttEN.Clipboard()

		// Chinese (zh-Hans) mode.
		ttZH.Frame()
		if !ttZH.HasText(st.Name) {
			t.Errorf("story %q (%s) [ZH]: expected header %q rendered", st.ID, st.Pkg, st.Name)
		}
		if st.SummaryZH != "" && !ttZH.HasText(st.SummaryZH) {
			t.Errorf("story %q [ZH]: expected Chinese summary rendered", st.ID)
		}
		for _, want := range []string{"用法", "示例", "CONTROLS", "全部变体", "查看代码", "重置"} {
			if !ttZH.HasText(want) {
				t.Errorf("story %q [ZH]: expected %q rendered", st.ID, want)
			}
		}
		if ttZH.HasText("LIVE CODE") {
			t.Errorf("story %q [ZH]: explanatory LIVE CODE label should not render", st.ID)
		}
		ttZH.SetClipboard("")
		if err := ttZH.Click("复制代码"); err != nil {
			t.Errorf("story %q [ZH]: click 复制代码: %v", st.ID, err)
		}
		zhSnippet := ttZH.Clipboard()

		if enSnippet == "" {
			t.Errorf("story %q: expected non-empty usage Go snippet", st.ID)
		} else if containsCJK(enSnippet) {
			t.Errorf("story %q: usage Go snippet must not contain CJK runes:\n%s", st.ID, enSnippet)
		}
		if enSnippet != zhSnippet {
			t.Errorf("story %q: usage Go snippet changed between EN and ZH locales", st.ID)
		}
		if containsCJK(zhSnippet) {
			t.Errorf("story %q: ZH-mode usage Go snippet must not contain CJK runes:\n%s", st.ID, zhSnippet)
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
		app.openStoryByID("button")
		tt.Frame()
		saveShot(t, dir, "button-light.png", tt)

		// Usage card is interactive with always-open controls and live code.
		for _, want := range []string{"Usage", "Examples", "CONTROLS", "ALL VARIANTS", "View code"} {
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
		app.openStoryByID("input")
		tt.Frame()
		saveShot(t, dir, "input-light.png", tt)
	}

	if shouldCapture(filter, "select") {
		// Verify OPEN dropdown rendering & shadow layering.
		app.dark = false
		app.openStoryByID("select")
		tt.Frame()
		if err := tt.Click("Cobalt Blue"); err != nil {
			t.Fatalf("open select in snapshot test: %v", err)
		}
		tt.Frame()
		saveShot(t, dir, "select-open-light.png", tt)
	}

	if shouldCapture(filter, "accordion") {
		app.dark = false
		app.openStoryByID("accordion")
		tt.Frame()
		saveShot(t, dir, "accordion-light.png", tt)
	}

	if shouldCapture(filter, "table") {
		app.dark = false
		app.openStoryByID("table")
		tt.Frame()
		saveShot(t, dir, "table-light.png", tt)

		app.dark = true
		tt.Frame()
		saveShot(t, dir, "table-dark.png", tt)
	}

	if shouldCapture(filter, "segmented") {
		app.dark = false
		app.openStoryByID("segmented")
		tt.Frame()
		saveShot(t, dir, "segmented-light.png", tt)
	}

	if shouldCapture(filter, "menu") {
		app.dark = false
		app.openStoryByID("menu")
		tt.Frame()
		if err := tt.Click("Actions"); err != nil {
			t.Fatalf("open menu in snapshot test: %v", err)
		}
		tt.Frame()
		saveShot(t, dir, "menu-open-light.png", tt)
	}

	for _, id := range []string{"vfx-image", "vfx-texture", "vfx-gradient", "vfx-shadow", "vfx-filter"} {
		if shouldCapture(filter, id) {
			app.dark = false
			app.openStoryByID(id)
			tt.Frame()
			saveShot(t, dir, id+".png", tt)
		}
	}
}

func hasAccess(tt *ui.Tester, name string) bool {
	_, ok := tt.Access(name)
	return ok
}

func TestUtilityClusterLocaleAndThemeToggle(t *testing.T) {
	app := newStorybookApp()
	var gotLocale string
	app.setLocale = func(tag string) { gotLocale = tag }
	tt := ui.NewTester(app.view, 1260, 1180)
	app.openStoryByID("button")
	tt.Frame()

	// English is the default when c.Locale() is empty.
	for _, want := range []string{"EN", "中", "Usage", "Examples", "CONTROLS", "ALL VARIANTS", "View code", "Reset"} {
		if !tt.HasText(want) {
			t.Errorf("default EN mode: expected %q rendered", want)
		}
	}
	if !hasAccess(tt, "Switch to dark theme") {
		t.Error("default EN light mode: expected theme button labeled 'Switch to dark theme'")
	}

	// Theme toggle inside top-right utility cluster.
	if err := tt.Click("Switch to dark theme"); err != nil {
		t.Fatalf("click theme toggle: %v", err)
	}
	tt.Frame()
	if !app.dark {
		t.Fatal("expected dark mode enabled after clicking theme toggle")
	}
	if !hasAccess(tt, "Switch to light theme") {
		t.Error("EN dark mode: expected theme button labeled 'Switch to light theme'")
	}
	if err := tt.Click("Switch to light theme"); err != nil {
		t.Fatalf("click theme toggle back to light: %v", err)
	}
	tt.Frame()
	if app.dark {
		t.Fatal("expected light mode restored after clicking theme toggle")
	}

	// Language toggle calls setLocale with "zh-Hans".
	if err := tt.Click("中"); err != nil {
		t.Fatalf("click 中 toggle: %v", err)
	}
	if gotLocale != "zh-Hans" {
		t.Fatalf("clicking 中 requested locale %q, want %q", gotLocale, "zh-Hans")
	}

	// Drive active locale via Tester.SetLocale and verify ZH shell chrome.
	tt.SetLocale("zh-Hans")
	for _, want := range []string{"用法", "示例", "CONTROLS", "全部变体", "查看代码", "重置"} {
		if !tt.HasText(want) {
			t.Errorf("ZH mode: expected %q rendered", want)
		}
	}
	if !hasAccess(tt, "切换暗色主题") {
		t.Error("ZH light mode: expected theme button labeled '切换暗色主题'")
	}

	// Switching back to EN requests "en".
	if err := tt.Click("EN"); err != nil {
		t.Fatalf("click EN toggle: %v", err)
	}
	if gotLocale != "en" {
		t.Fatalf("clicking EN requested locale %q, want %q", gotLocale, "en")
	}
	tt.SetLocale("en")
	if !tt.HasText("View code") || !tt.HasText("Reset") {
		t.Error("returning to EN mode did not restore English chrome")
	}
}

func TestCodeCopyUpdatesClipboard(t *testing.T) {
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	app.openStoryByID("button")
	tt.Frame()

	// English copy success.
	if err := tt.Click("Copy code"); err != nil {
		t.Fatalf("click copy code: %v", err)
	}
	if got := tt.Clipboard(); got == "" {
		t.Fatal("expected usage snippet copied to clipboard")
	}
	if !hasAccess(tt, "Copied") {
		t.Fatal("expected copy confirmation label 'Copied' after successful copy")
	}

	// Copy failure must not show confirmation.
	tt.Advance(2 * time.Second)
	tt.SetClipboard("")
	tt.FailClipboard(errors.New("clipboard denied"))
	if err := tt.Click("Copy code"); err != nil {
		t.Fatalf("click copy code under failure: %v", err)
	}
	if hasAccess(tt, "Copied") {
		t.Fatal("expected no 'Copied' confirmation when clipboard write fails")
	}

	// Chinese copy success.
	tt.FailClipboard(nil)
	tt.SetLocale("zh-Hans")
	if err := tt.Click("复制代码"); err != nil {
		t.Fatalf("click 复制代码: %v", err)
	}
	if got := tt.Clipboard(); got == "" {
		t.Fatal("expected usage snippet copied to clipboard in ZH mode")
	}
	if !hasAccess(tt, "已复制") {
		t.Fatal("expected copy confirmation label '已复制' after successful copy in ZH mode")
	}
}

func TestCodeToggleStaysCentered(t *testing.T) {
	for _, tc := range []struct {
		name     string
		locale   string
		viewLbl  string
		hideLbl  string
	}{
		{name: "EN", locale: "en", viewLbl: "View code", hideLbl: "Hide code"},
		{name: "ZH", locale: "zh-Hans", viewLbl: "查看代码", hideLbl: "收起代码"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newStorybookApp()
			tt := ui.NewTester(app.view, 1260, 1180)
			app.openStoryByID("button")
			tt.SetLocale(tc.locale)

			before, ok := tt.Find(tc.viewLbl)
			if !ok {
				t.Fatalf("collapsed code toggle %q not found", tc.viewLbl)
			}
			if err := tt.Click(tc.viewLbl); err != nil {
				t.Fatalf("expand usage code: %v", err)
			}
			tt.Frame()
			after, ok := tt.Find(tc.hideLbl)
			if !ok {
				t.Fatalf("expanded code toggle %q not found", tc.hideLbl)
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

			if err := tt.Click(tc.hideLbl); err != nil {
				t.Fatalf("collapse usage code: %v", err)
			}
			tt.Frame()
			if !tt.HasText(tc.viewLbl) {
				t.Fatalf("collapsed code toggle %q did not return", tc.viewLbl)
			}
		})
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

func TestDesignSystemView(t *testing.T) {
	dir := os.Getenv("INK_SNAPSHOT_DIR")
	filter := parseStoryFilter(os.Getenv("INK_SNAPSHOT_STORY"))
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	// Open Design System from the pinned Sidebar entry.
	if err := tt.Click("Design System"); err != nil {
		t.Fatalf("click Design System sidebar entry: %v", err)
	}
	tt.Frame()

	// All four specification sections in English (Light mode).
	for _, want := range []string{
		"DESIGN.MD v2.0",
		"Sharp Print Brutalism × Restrained E-Ink",
		// Section 1: Palette & WCAG contrast matrix.
		"Color Token Matrix",
		"Background",
		"SurfaceSunken",
		"Accent (Cobalt)",
		"#1E4FE0",
		"Border (Ink)",
		"#1A1C20",
		"Divider",
		// Section 2: Elevation ladder.
		"Flat + Three-Tier Elevation Ladder",
		"None · Flat",
		"SM · Subtle",
		"MD · Medium",
		"LG · High",
		"y+10 · spr 24",
		// Section 3: Typography + Halftone & Grain.
		"TYPOGRAPHY SCALE",
		"HALFTONE & GRAIN",
		"6.8%",
		"Paper grain",
		// Section 4: Anti-patterns.
		"ANTI-PATTERNS (REFUSED)",
		"SYNCED WITH DESIGN.MD v2.0",
	} {
		if !tt.HasText(want) {
			t.Errorf("Design System [EN/Light]: expected %q rendered", want)
		}
	}
	if shouldCapture(filter, "design-system") {
		saveShot(t, dir, "design-system-light.png", tt)
	}

	// In-page paper grain toggle updates root grain setting live.
	if !app.grainOn {
		t.Fatal("expected grainOn true by default")
	}
	if err := tt.Click("Paper grain"); err != nil {
		t.Fatalf("click Paper grain toggle off: %v", err)
	}
	tt.Frame()
	if app.grainOn {
		t.Fatal("expected grainOn false after toggling off")
	}
	if !tt.HasText("0.0%") {
		t.Error("expected 0.0% grain opacity readout after toggling grain off")
	}
	if err := tt.Click("Paper grain"); err != nil {
		t.Fatalf("click Paper grain toggle on: %v", err)
	}
	tt.Frame()
	if !app.grainOn {
		t.Fatal("expected grainOn true after toggling back on")
	}
	if !tt.HasText("6.8%") {
		t.Error("expected 6.8% grain opacity readout after restoring grain in light mode")
	}

	// Switch to Dark mode via the top-right utility cluster.
	if err := tt.Click("Switch to dark theme"); err != nil {
		t.Fatalf("switch to dark theme in Design System: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"#3465F2", "#090909", "4.2%"} {
		if !tt.HasText(want) {
			t.Errorf("Design System [EN/Dark]: expected %q rendered", want)
		}
	}
	if shouldCapture(filter, "design-system") {
		saveShot(t, dir, "design-system-dark.png", tt)
	}

	// Switch to Chinese (zh-Hans) and verify all four sections localize cleanly.
	tt.SetLocale("zh-Hans")
	for _, want := range []string{
		"设计系统",
		"色彩 Token 矩阵",
		"扁平 + 三档浮层投影阶梯",
		"none · 扁平",
		"SM · 轻浮",
		"MD · 中浮",
		"LG · 高浮",
		"TYPOGRAPHY SCALE",
		"HALFTONE & GRAIN",
		"全局纸纹",
		"ANTI-PATTERNS (REFUSED)",
	} {
		if !tt.HasText(want) {
			t.Errorf("Design System [ZH/Dark]: expected %q rendered", want)
		}
	}

	// Selecting a Story Module from the Sidebar exits Design System view.
	if err := tt.Click("Button"); err != nil {
		t.Fatalf("click Button story from Design System: %v", err)
	}
	tt.Frame()
	if mode, _ := app.routeState(); mode == viewDesignSystem {
		t.Fatal("expected clicking a story to exit Design System view")
	}
	if !tt.HasText("CONTROLS") {
		t.Error("expected Button story usage controls rendered after leaving Design System")
	}
}

func TestOverviewDefaultLandingAndNav(t *testing.T) {
	app := newStorybookApp()
	if mode, _ := app.routeState(); mode != viewOverview {
		t.Fatal("expected Storybook to default to Overview view")
	}
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	// Default landing renders Overview while keeping Sidebar entries visible.
	for _, want := range []string{
		"Overview",
		"Design System",
		"Button",
		"Sharp Print Brutalism × Restrained E-Ink for Go.",
		"go get github.com/iamyoki/mygo-ink-ui",
		"Browse components",
	} {
		if !tt.HasText(want) {
			t.Errorf("Overview [EN/Light]: expected %q rendered", want)
		}
	}

	// Dark mode polarity renders cleanly.
	if err := tt.Click("Switch to dark theme"); err != nil {
		t.Fatalf("switch to dark theme on Overview: %v", err)
	}
	tt.Frame()
	if !app.dark || !tt.HasText("Sharp Print Brutalism × Restrained E-Ink for Go.") {
		t.Error("Overview [EN/Dark]: expected hero headline rendered in dark mode")
	}

	// Chinese locale renders translated copy.
	tt.SetLocale("zh-Hans")
	for _, want := range []string{"概览", "设计系统", "浏览组件", "go get github.com/iamyoki/mygo-ink-ui"} {
		if !tt.HasText(want) {
			t.Errorf("Overview [ZH/Dark]: expected %q rendered", want)
		}
	}
	tt.SetLocale("en")

	// Clicking Design System leaves Overview; clicking pinned Overview returns.
	if err := tt.Click("Design System"); err != nil {
		t.Fatalf("click Design System: %v", err)
	}
	tt.Frame()
	if mode, _ := app.routeState(); mode != viewDesignSystem {
		t.Fatalf("expected clicking Design System to enter viewDesignSystem, got %v", mode)
	}
	if err := tt.Click("Overview"); err != nil {
		t.Fatalf("click pinned Overview entry: %v", err)
	}
	tt.Frame()
	if mode, _ := app.routeState(); mode != viewOverview {
		t.Fatalf("expected clicking pinned Overview to return to viewOverview, got %v", mode)
	}

	// Clicking a story leaves Overview; clicking the Sidebar brand header returns.
	if err := tt.Click("Button"); err != nil {
		t.Fatalf("click Button story: %v", err)
	}
	tt.Frame()
	if mode, _ := app.routeState(); mode != viewStory {
		t.Fatalf("expected clicking Button story to enter viewStory, got %v", mode)
	}
	if err := tt.Click("mygo-ink Overview"); err != nil {
		t.Fatalf("click Sidebar brand header: %v", err)
	}
	tt.Frame()
	if mode, _ := app.routeState(); mode != viewOverview {
		t.Fatalf("expected clicking Sidebar brand header to return to viewOverview, got %v", mode)
	}
}

func TestOverviewHeroCopyAndCTAs(t *testing.T) {
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	// Copy install command updates clipboard and shows confirmation.
	tt.SetClipboard("")
	if err := tt.Click("Copy install command"); err != nil {
		t.Fatalf("click copy install command: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "go get github.com/iamyoki/mygo-ink-ui" {
		t.Fatalf("clipboard = %q, want %q", got, "go get github.com/iamyoki/mygo-ink-ui")
	}
	if !tt.HasText("Copied") {
		t.Fatal("expected 'Copied' confirmation after copying install command")
	}

	// Confirmation expires after timer elapses.
	tt.Advance(2 * time.Second)
	if tt.HasText("Copied") {
		t.Fatal("expected 'Copied' confirmation to expire after timeout")
	}

	// Clipboard failure must not show confirmation.
	tt.SetClipboard("")
	tt.FailClipboard(errors.New("clipboard denied"))
	if err := tt.Click("Copy install command"); err != nil {
		t.Fatalf("click copy install command under failure: %v", err)
	}
	tt.Frame()
	if tt.HasText("Copied") {
		t.Fatal("expected no 'Copied' confirmation when clipboard write fails")
	}

	// Chinese copy confirmation.
	tt.FailClipboard(nil)
	tt.SetLocale("zh-Hans")
	if err := tt.Click("复制安装命令"); err != nil {
		t.Fatalf("click 复制安装命令: %v", err)
	}
	tt.Frame()
	if !tt.HasText("已复制") {
		t.Fatal("expected '已复制' confirmation in ZH mode")
	}
	tt.SetLocale("en")

	// Hero CTA: Browse components opens story 0.
	if err := tt.Click("Browse components"); err != nil {
		t.Fatalf("click Browse components CTA: %v", err)
	}
	tt.Frame()
	if mode, active := app.routeState(); mode != viewStory || active != 0 {
		t.Fatalf("expected Browse components CTA to open story 0, got mode=%v active=%d", mode, active)
	}

	// Return and click Hero CTA: View Design System.
	if err := tt.Click("Overview"); err != nil {
		t.Fatalf("return to Overview: %v", err)
	}
	tt.Frame()
	if err := tt.Click("View Design System"); err != nil {
		t.Fatalf("click View Design System CTA: %v", err)
	}
	tt.Frame()
	if mode, _ := app.routeState(); mode != viewDesignSystem {
		t.Fatalf("expected View Design System CTA to open viewDesignSystem, got %v", mode)
	}
}

func TestOverviewBentoShowcaseAndPackageIndex(t *testing.T) {
	dir := os.Getenv("INK_SNAPSHOT_DIR")
	filter := parseStoryFilter(os.Getenv("INK_SNAPSHOT_STORY"))

	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1480)
	tt.SetLocale("en")

	// All 6 Bento showcase cards and Package Index render on Overview.
	for _, want := range []string{
		"01 · ACTIONS",
		"02 · FORMS",
		"03 · DATA",
		"04 · NAVIGATION & PROGRESS",
		"05 · OVERLAY & FEEDBACK",
		"06 · VFX SHADERS",
		"Package Index",
		"ink/actions",
		"ink/forms",
		"ink/data",
		"ink/navigation",
		"ink/overlay",
		"ink/feedback",
		"ink/vfx",
	} {
		if !tt.HasText(want) {
			t.Errorf("Overview [EN/Light]: expected %q rendered", want)
		}
	}

	if shouldCapture(filter, "overview") {
		saveShot(t, dir, "overview-light.png", tt)
	}

	// Interact with live Popover inside Bento card 05.
	if err := tt.Click("Inspect elevation"); err != nil {
		t.Fatalf("click Inspect elevation popover trigger: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Floating Surface") {
		t.Error("expected Popover Floating Surface to open inside Bento card 05")
	}
	if err := tt.Click("Close popover"); err != nil {
		t.Fatalf("close popover in Bento card 05: %v", err)
	}
	tt.Frame()

	// Interact with live Segmented inside Bento card 04.
	if err := tt.Click("Proofed"); err != nil {
		t.Fatalf("click Proofed segment in Bento card 04: %v", err)
	}
	tt.Frame()
	if !tt.HasText("100%") {
		t.Error("expected progress bar to update to 100% when Proofed segment selected")
	}

	// Dark polarity snapshot & sanity check.
	app.dark = true
	tt.Frame()
	if shouldCapture(filter, "overview") {
		saveShot(t, dir, "overview-dark.png", tt)
	}

	// Chinese localization check.
	app.dark = false
	tt.SetLocale("zh-Hans")
	for _, want := range []string{"交互预览", "包索引", "概览", "查看设计系统"} {
		if !tt.HasText(want) {
			t.Errorf("Overview [ZH/Light]: expected %q rendered", want)
		}
	}
	if shouldCapture(filter, "overview") {
		saveShot(t, dir, "overview-zh-light.png", tt)
	}
	tt.SetLocale("en")

	// Verify all 6 Bento card jump links navigate to their matching Story Module.
	bentoJumps := []struct {
		label   string
		storyID string
	}{
		{"Open Button", "button"},
		{"Open Combobox", "combobox"},
		{"Open Table", "table"},
		{"Open Progress", "progress"},
		{"Open Popover", "popover"},
		{"Open Texture", "vfx-texture"},
	}
	for _, j := range bentoJumps {
		if err := tt.Click(j.label); err != nil {
			t.Fatalf("click Bento jump %q: %v", j.label, err)
		}
		tt.Frame()
		mode, active := app.routeState()
		got := ""
		if active >= 0 {
			got = app.stories[active].ID
		}
		if mode != viewStory || got != j.storyID {
			t.Fatalf("Bento jump %q opened story %q (mode=%v), want %q", j.label, got, mode, j.storyID)
		}
		if err := tt.Click("Overview"); err != nil {
			t.Fatalf("return to Overview after %q: %v", j.label, err)
		}
		tt.Frame()
	}

	// Verify Package Index counts match registered stories dynamically and jump links work.
	wantCounts := map[string]int{}
	firstStory := map[string]string{}
	for _, st := range app.stories {
		if _, ok := firstStory[st.Pkg]; !ok {
			firstStory[st.Pkg] = st.ID
		}
		wantCounts[st.Pkg]++
	}
	summaries := packageSummaries(app.stories)
	if len(summaries) != 7 {
		t.Fatalf("expected 7 package summaries, got %d", len(summaries))
	}
	for _, s := range summaries {
		if s.Count != wantCounts[s.Pkg] {
			t.Errorf("package %s count = %d, want %d", s.Pkg, s.Count, wantCounts[s.Pkg])
		}
	}

	if err := tt.Click("Browse ink/vfx"); err != nil {
		t.Fatalf("click package index jump for ink/vfx: %v", err)
	}
	tt.Frame()
	mode, active := app.routeState()
	got := ""
	if active >= 0 {
		got = app.stories[active].ID
	}
	if mode != viewStory || got != firstStory["ink/vfx"] {
		t.Fatalf("package index jump for ink/vfx opened %q (mode=%v), want %q", got, mode, firstStory["ink/vfx"])
	}
}

func TestSidebarSearchRendersBelowBrandHeader(t *testing.T) {
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	brand, ok := tt.Find("mygo-ink")
	if !ok {
		t.Fatal("brand header 'mygo-ink' not found")
	}
	searchRect, ok := tt.Find("Search components")
	if !ok {
		t.Fatal("EN search input 'Search components' not found")
	}
	if searchRect.Y <= brand.Y {
		t.Fatalf("expected search input (y=%.1f) below brand header (y=%.1f)", searchRect.Y, brand.Y)
	}
	if searchRect.X >= 232 {
		t.Fatalf("expected search input inside sidebar (x=%.1f < 232)", searchRect.X)
	}
	node, ok := tt.Access("Search components")
	if !ok {
		t.Fatal("EN search input accessibility node not found")
	}
	if node.Placeholder != "Search..." {
		t.Fatalf("EN search placeholder = %q, want %q", node.Placeholder, "Search...")
	}

	tt.SetLocale("zh-Hans")
	zhNode, ok := tt.Access("搜索组件")
	if !ok {
		t.Fatal("ZH search input accessibility node '搜索组件' not found")
	}
	if zhNode.Placeholder != "搜索组件..." {
		t.Fatalf("ZH search placeholder = %q, want %q", zhNode.Placeholder, "搜索组件...")
	}
}

func sidebarStoryNames(tt *ui.Tester) []string {
	var names []string
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Bounds.X < 232 && n.Bounds.Y > 80 &&
			n.Name != "Overview" && n.Name != "概览" &&
			n.Name != "Design System" && n.Name != "设计系统" {
			names = append(names, n.Name)
		}
	}
	return names
}

func containsName(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}

func TestSidebarSearchFiltersLive(t *testing.T) {
	app := newStorybookApp()
	app.openStoryByID("button")
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	// Initial highlight must be -1 so focusing with an empty query does not highlight row 0.
	if app.search.highlight != -1 {
		t.Fatalf("initial sidebarSearch.highlight = %d, want -1", app.search.highlight)
	}
	if err := tt.Click("Search components"); err != nil {
		t.Fatalf("focus search input: %v", err)
	}
	if app.search.highlight != -1 {
		t.Fatalf("after focusing empty search, highlight = %d, want -1", app.search.highlight)
	}

	// Filter by EN component name; active story stays Button until selected.
	tt.Type("combobox")
	names := sidebarStoryNames(tt)
	if !containsName(names, "Combobox") || containsName(names, "Table") {
		t.Fatalf("query 'combobox': got sidebar stories %v", names)
	}
	if _, active := app.routeState(); active < 0 || app.stories[active].ID != "button" {
		t.Fatalf("typing changed active story index to %d, want 'button'", active)
	}

	// Filter by package name.
	app.search.query = ""
	tt.Frame()
	if err := tt.Click("Search components"); err != nil {
		t.Fatalf("refocus search input: %v", err)
	}
	tt.Type("overlay")
	names = sidebarStoryNames(tt)
	if !containsName(names, "Modal") || !containsName(names, "Drawer") || containsName(names, "Combobox") {
		t.Fatalf("query 'overlay': got sidebar stories %v", names)
	}

	// Filter by EN category.
	app.search.query = "NAVIGATION"
	tt.Frame()
	names = sidebarStoryNames(tt)
	if !containsName(names, "Tabs") || !containsName(names, "Segmented") || containsName(names, "Modal") {
		t.Fatalf("query 'NAVIGATION': got sidebar stories %v", names)
	}

	// Filter by ZH category even while UI locale is EN.
	app.search.query = "表单"
	tt.Frame()
	names = sidebarStoryNames(tt)
	if !containsName(names, "Combobox") || !containsName(names, "Select") || containsName(names, "Table") {
		t.Fatalf("query '表单': got sidebar stories %v", names)
	}

	// Filter by EN summary keyword.
	app.search.query = "floating panel"
	tt.Frame()
	names = sidebarStoryNames(tt)
	if !containsName(names, "Combobox") || containsName(names, "Tabs") {
		t.Fatalf("query 'floating panel': got sidebar stories %v", names)
	}

	// Filter by ZH summary keyword.
	app.search.query = "可搜索选择器"
	tt.Frame()
	names = sidebarStoryNames(tt)
	if !containsName(names, "Combobox") || containsName(names, "Table") {
		t.Fatalf("query '可搜索选择器': got sidebar stories %v", names)
	}

	// Active story still unchanged throughout filtering.
	if _, active := app.routeState(); active < 0 || app.stories[active].ID != "button" {
		t.Fatalf("filtering changed active story index to %d, want 'button'", active)
	}
}

func TestSidebarSearchFocusShortcuts(t *testing.T) {
	app := newStorybookApp()
	app.openStoryByID("button")
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	// Cmd/Ctrl+K focuses search input from anywhere.
	tt.Key(ui.Cmd, ui.KeyK)
	if !tt.Focused("Search components") {
		t.Fatal("expected Cmd/Ctrl+K to focus search input")
	}

	// Move focus to a non-editable button and press '/'.
	if err := tt.Click("Switch to dark theme"); err != nil {
		t.Fatalf("click theme button: %v", err)
	}
	if tt.Focused("Search components") {
		t.Fatal("expected focus to leave search input after clicking theme button")
	}
	tt.Key(0, ui.KeySlash)
	if !tt.Focused("Search components") {
		t.Fatal("expected '/' outside editable input to focus search input")
	}

	// '/' must NOT steal focus from an editable text input.
	app.openStoryByID("input")
	tt.Frame()
	if err := tt.Click("Type something..."); err != nil {
		t.Fatalf("focus editable input on input story: %v", err)
	}
	if !tt.Focused("Type something...") {
		t.Fatal("expected editable input to hold focus")
	}
	tt.Key(0, ui.KeySlash)
	if tt.Focused("Search components") {
		t.Fatal("expected '/' NOT to steal focus from an editable text input")
	}

	// Cmd/Ctrl+K DOES focus search even when an editable text input is focused.
	tt.Key(ui.Cmd, ui.KeyK)
	if !tt.Focused("Search components") {
		t.Fatal("expected Cmd/Ctrl+K to focus search input even from an editable text input")
	}
}

func TestSidebarSearchKeyboardNavigation(t *testing.T) {
	app := newStorybookApp()
	app.openStoryByID("button")
	app.openDesignSystem()
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	// Filter to ink/navigation (Tabs, Segmented) while active story stays button.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("ink/navigation")
	if app.router.Path() != "/design-system" {
		t.Fatalf("typing should keep Design System open until a result is selected, got %q", app.router.Path())
	}

	// Highlight starts at first match (Tabs); ArrowDown moves to Segmented; Enter opens it and exits Design System.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if mode, active := app.routeState(); mode != viewStory || active < 0 || app.stories[active].ID != "segmented" {
		t.Fatalf("ArrowDown+Enter opened mode=%v active=%d (path=%q), want 'segmented'", mode, active, app.router.Path())
	}

	// Escape clears query and restores full sidebar list.
	tt.Key(0, ui.KeyEscape)
	if app.search.query != "" {
		t.Fatalf("Escape left query %q, want empty", app.search.query)
	}
	if got := len(sidebarStoryNames(tt)); got != 40 {
		t.Fatalf("after Escape, expected 40 sidebar stories, got %d", got)
	}

	// ArrowDown then ArrowUp returns to Tabs; Enter navigates to Tabs.
	tt.Type("ink/navigation")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if _, active := app.routeState(); active < 0 || app.stories[active].ID != "tabs" {
		t.Fatalf("ArrowDown+ArrowUp+Enter opened active=%d (path=%q), want 'tabs'", active, app.router.Path())
	}

	// ArrowUp from first match wraps to last match (Segmented).
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if _, active := app.routeState(); active < 0 || app.stories[active].ID != "segmented" {
		t.Fatalf("ArrowUp wrap + Enter opened active=%d (path=%q), want 'segmented'", active, app.router.Path())
	}

	// Clicking the inline clear button also clears query and restores all stories.
	if err := tt.Click("Clear search"); err != nil {
		t.Fatalf("click inline Clear search button: %v", err)
	}
	if app.search.query != "" {
		t.Fatalf("Clear search button left query %q, want empty", app.search.query)
	}
	if got := len(sidebarStoryNames(tt)); got != 40 {
		t.Fatalf("after clicking Clear search, expected 40 sidebar stories, got %d", got)
	}
}

func TestSidebarSearchEmptyStateAndClear(t *testing.T) {
	app := newStorybookApp()
	app.openStoryByID("button")
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	// Zero matches in EN renders compact EmptyState with clear button.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("zzzz-no-such-component")
	if !tt.HasText("No matching stories") {
		t.Fatal("expected EN empty state title 'No matching stories'")
	}
	if !tt.HasText("Clear search") {
		t.Fatal("expected EN empty state action 'Clear search'")
	}
	if _, active := app.routeState(); active < 0 || app.stories[active].ID != "button" {
		t.Fatalf("empty search changed active story index to %d, want 'button'", active)
	}

	// Zero matches in ZH renders localized EmptyState.
	tt.SetLocale("zh-Hans")
	if !tt.HasText("无匹配组件") {
		t.Fatal("expected ZH empty state title '无匹配组件'")
	}
	if !tt.HasText("清空搜索") {
		t.Fatal("expected ZH empty state action '清空搜索'")
	}

	// Clicking the EmptyState action button clears search and restores all 40 stories.
	// Use the button inside the EmptyState (positioned below the search input box).
	tt.SetLocale("en")
	var actionBtn ui.AccessInfo
	found := false
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "Clear search" && n.Bounds.Y > actionBtn.Bounds.Y {
			actionBtn = n
			found = true
		}
	}
	if !found {
		t.Fatal("EmptyState 'Clear search' button not found")
	}
	tt.ClickAt(actionBtn.Bounds.X+actionBtn.Bounds.W/2, actionBtn.Bounds.Y+actionBtn.Bounds.H/2)
	if app.search.query != "" {
		t.Fatalf("EmptyState clear left query %q, want empty", app.search.query)
	}
	if tt.HasText("No matching stories") {
		t.Fatal("expected EmptyState to disappear after clearing search")
	}
	if got := len(sidebarStoryNames(tt)); got != 40 {
		t.Fatalf("after EmptyState clear, expected 40 sidebar stories, got %d", got)
	}
}

func TestRouterNavigationHistoryAndDeepLinks(t *testing.T) {
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")

	// Initial state: Overview at "/", no history in either direction.
	if app.router.Path() != "/" || app.router.CanGoBack() || app.router.CanGoForward() {
		t.Fatalf("initial route = %q (back=%v fwd=%v), want '/' with empty history", app.router.Path(), app.router.CanGoBack(), app.router.CanGoForward())
	}
	if app.router.Title() != "Overview" {
		t.Fatalf("initial title = %q, want 'Overview'", app.router.Title())
	}
	if !hasAccess(tt, "Back") || !hasAccess(tt, "Forward") {
		t.Fatal("expected EN utility cluster Back/Forward buttons")
	}

	// Navigate Overview -> Design System -> Button.
	if err := tt.Click("Design System"); err != nil {
		t.Fatalf("click Design System: %v", err)
	}
	tt.Frame()
	if app.router.Path() != "/design-system" || app.router.Title() != "Design System" {
		t.Fatalf("after Design System: path=%q title=%q", app.router.Path(), app.router.Title())
	}
	if err := tt.Click("Button"); err != nil {
		t.Fatalf("click Button: %v", err)
	}
	tt.Frame()
	if app.router.Path() != "/components/button" || app.router.Title() != "Button" {
		t.Fatalf("after Button: path=%q title=%q", app.router.Path(), app.router.Title())
	}

	// Click Back / Forward utility buttons.
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("click Back: %v", err)
	}
	tt.Frame()
	if app.router.Path() != "/design-system" || !app.router.CanGoBack() || !app.router.CanGoForward() {
		t.Fatalf("after Back click: path=%q back=%v fwd=%v", app.router.Path(), app.router.CanGoBack(), app.router.CanGoForward())
	}
	if err := tt.Click("Forward"); err != nil {
		t.Fatalf("click Forward: %v", err)
	}
	tt.Frame()
	if app.router.Path() != "/components/button" || app.router.CanGoForward() {
		t.Fatalf("after Forward click: path=%q fwd=%v", app.router.Path(), app.router.CanGoForward())
	}

	// Platform shortcuts: Cmd+[/] on macOS, Alt+Left/Right elsewhere.
	backMod, backKey := ui.Alt, ui.KeyLeft
	fwdMod, fwdKey := ui.Alt, ui.KeyRight
	if runtime.GOOS == "darwin" {
		backMod, backKey = ui.Super, ui.KeyBracketLeft
		fwdMod, fwdKey = ui.Super, ui.KeyBracketRight
	}
	tt.Key(backMod, backKey)
	if app.router.Path() != "/design-system" {
		t.Fatalf("back shortcut landed at %q, want '/design-system'", app.router.Path())
	}
	tt.Key(fwdMod, fwdKey)
	if app.router.Path() != "/components/button" {
		t.Fatalf("forward shortcut landed at %q, want '/components/button'", app.router.Path())
	}

	// Hardware / mouse side keys.
	tt.Key(0, ui.KeyBack)
	tt.Key(0, ui.KeyBack)
	if app.router.Path() != "/" || app.router.CanGoBack() {
		t.Fatalf("two KeyBack landed at %q (back=%v), want '/'", app.router.Path(), app.router.CanGoBack())
	}
	tt.Key(0, ui.KeyForward)
	if app.router.Path() != "/design-system" {
		t.Fatalf("KeyForward landed at %q, want '/design-system'", app.router.Path())
	}

	// Pushing a new route from the middle truncates forward history.
	if err := tt.Click("Table"); err != nil {
		t.Fatalf("click Table: %v", err)
	}
	tt.Frame()
	if app.router.Path() != "/components/table" || app.router.CanGoForward() {
		t.Fatalf("branching to Table: path=%q fwd=%v, want '/components/table' and no forward history", app.router.Path(), app.router.CanGoForward())
	}

	// Localized labels in ZH mode.
	tt.SetLocale("zh-Hans")
	if !hasAccess(tt, "后退") || !hasAccess(tt, "前进") {
		t.Fatal("expected ZH utility cluster 后退/前进 buttons")
	}
	tt.SetLocale("en")

	// Deep link and unknown route fallback.
	app.router.Replace("/components/combobox")
	tt.Frame()
	if mode, active := app.routeState(); mode != viewStory || active < 0 || app.stories[active].ID != "combobox" || !tt.HasText("Combobox") {
		t.Fatalf("deep link /components/combobox got mode=%v active=%d", mode, active)
	}
	app.router.Replace("/components/nonexistent")
	tt.Frame()
	if mode, _ := app.routeState(); mode != viewOverview || !tt.HasText("Sharp Print Brutalism × Restrained E-Ink for Go.") {
		t.Fatalf("unknown route should fall back to Overview, got mode=%v", mode)
	}
}

func TestStorybookVersionResolutionAndDisplay(t *testing.T) {
	orig := appVersion
	t.Cleanup(func() { appVersion = orig })

	appVersion = "dev"
	if got := storybookVersion(); got != "dev" {
		t.Fatalf("storybookVersion() with dev = %q, want 'dev'", got)
	}
	app := newStorybookApp()
	tt := ui.NewTester(app.view, 1260, 1180)
	tt.SetLocale("en")
	if !tt.HasText("dev") {
		t.Fatal("expected 'dev' version badge rendered on Overview/Sidebar")
	}

	appVersion = "v0.1.0"
	if got := storybookVersion(); got != "v0.1.0" {
		t.Fatalf("storybookVersion() with injected tag = %q, want 'v0.1.0'", got)
	}
	tt.Frame()
	if !tt.HasText("v0.1.0") {
		t.Fatal("expected injected 'v0.1.0' version badge rendered on Overview/Sidebar")
	}
	if !tt.HasText("MYGO-INK v0.1.0") {
		t.Fatal("expected Overview footer divider to display injected 'v0.1.0'")
	}
}
