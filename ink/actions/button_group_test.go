package actions

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestButtonGroupClickAndDisabled(t *testing.T) {
	tok := theme.LightPaper()
	clicks := []string{}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			ButtonGroup(c, []ButtonGroupItem{
				{ID: "copy", Label: "复制", OnClick: func() { clicks = append(clicks, "copy") }},
				{ID: "share", Label: "分享", OnClick: func() { clicks = append(clicks, "share") }},
				{ID: "locked", Label: "锁定", Disabled: true, OnClick: func() { clicks = append(clicks, "locked") }},
			}, ButtonGroupProps{Label: "文档操作"})

			ButtonGroup(c, []ButtonGroupItem{
				{ID: "all-1", Label: "全禁用甲", OnClick: func() { clicks = append(clicks, "all-1") }},
				{ID: "all-2", Label: "全禁用乙", OnClick: func() { clicks = append(clicks, "all-2") }},
			}, ButtonGroupProps{Label: "禁用组", Disabled: true})
		})
	}, 460, 180)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleGroup, "文档操作"); !ok {
		t.Fatal("expected group role with label 文档操作")
	}
	if err := tt.Click("复制"); err != nil {
		t.Fatalf("click 复制: %v", err)
	}
	if err := tt.Click("分享"); err != nil {
		t.Fatalf("click 分享: %v", err)
	}
	_ = tt.Click("锁定")
	_ = tt.Click("全禁用甲")
	if len(clicks) != 2 || clicks[0] != "copy" || clicks[1] != "share" {
		t.Fatalf("expected clicks [copy share], got %v", clicks)
	}

	info, ok := tt.AccessByRole(ui.RoleButton, "全禁用甲")
	if !ok {
		t.Fatal("expected button 全禁用甲")
	}
	if !info.Disabled {
		t.Fatal("expected group Disabled to disable every item")
	}
}

func TestButtonGroupActiveState(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(tok.Palette.Surface).Padding(16).Children(func() {
			ButtonGroup(c, []ButtonGroupItem{
				{ID: "a", Label: "左"},
				{ID: "b", Label: "中", Active: true},
				{ID: "c", Label: "右"},
			}, ButtonGroupProps{Label: "对齐"})
		})
	}, 360, 120)
	tt.Frame()

	active, ok := tt.AccessByRole(ui.RoleButton, "中")
	if !ok {
		t.Fatal("expected button 中")
	}
	if !active.Checked {
		t.Fatal("expected Active item to expose pressed/checked state")
	}
	inactive, ok := tt.AccessByRole(ui.RoleButton, "左")
	if !ok {
		t.Fatal("expected button 左")
	}
	if inactive.Checked {
		t.Fatal("expected non-active item to be unchecked")
	}
}

func TestButtonGroupActiveUsesInversePlate(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(tok.Palette.Surface).Padding(16).Children(func() {
			ButtonGroup(c, []ButtonGroupItem{
				{ID: "a", Label: "Left"},
				{ID: "b", Label: "Middle", Active: true},
				{ID: "c", Label: "Right"},
			}, ButtonGroupProps{Label: "Alignment"})
		})
	}, 420, 140)
	tt.Frame()

	active, ok := tt.AccessByRole(ui.RoleButton, "Middle")
	if !ok {
		t.Fatal("expected active button Middle")
	}
	inactive, ok := tt.AccessByRole(ui.RoleButton, "Left")
	if !ok {
		t.Fatal("expected inactive button Left")
	}
	img := tt.Image()
	near := func(x, y int, want ui.Color) bool {
		r, g, b, _ := img.At(x, y).RGBA()
		dr := int(r>>8) - int(want.R)
		dg := int(g>>8) - int(want.G)
		db := int(b>>8) - int(want.B)
		return dr*dr+dg*dg+db*db < 900
	}
	sample := func(b ui.Rect) (int, int) { return int(b.X) + 5, int(b.Y) + 5 }
	ax, ay := sample(active.Bounds)
	if !near(ax, ay, tok.Palette.Inverse) {
		t.Errorf("active ButtonGroup item should fill with Inverse plate, got pixel %v", img.At(ax, ay))
	}
	ix, iy := sample(inactive.Bounds)
	if !near(ix, iy, tok.Palette.Control) {
		t.Errorf("inactive ButtonGroup item should keep Control face, got pixel %v", img.At(ix, iy))
	}
}

func TestButtonGroupKeyboardFocusRing(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(tok.Palette.Surface).Padding(16).Children(func() {
			ButtonGroup(c, []ButtonGroupItem{
				{ID: "a", Label: "左"},
				{ID: "b", Label: "中"},
			}, ButtonGroupProps{Label: "格式"})
		})
	}, 420, 140)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()

	first, ok := tt.AccessByRole(ui.RoleButton, "左")
	if !ok {
		t.Fatal("expected button 左")
	}
	if !first.Focused {
		t.Fatalf("expected Tab to focus first button, focused=%v", first.Focused)
	}

	img := tt.Image()
	nearAccent := func(x, y int) bool {
		r, g, b, _ := img.At(x, y).RGBA()
		dr := int(r>>8) - int(tok.Palette.Accent.R)
		dg := int(g>>8) - int(tok.Palette.Accent.G)
		db := int(b>>8) - int(tok.Palette.Accent.B)
		return dr*dr+dg*dg+db*db < 900
	}
	b := first.Bounds
	centerY := int(b.Y + b.H/2)
	foundRing := false
	for dy := 0; dy < 4 && !foundRing; dy++ {
		for dx := 0; dx < 4 && !foundRing; dx++ {
			if nearAccent(int(b.X)+dx, centerY) || nearAccent(int(b.X)+dx, int(b.Y)+dy) {
				foundRing = true
			}
		}
	}
	if !foundRing {
		t.Fatal("expected accent focus ring inside focused group button")
	}
}

func TestButtonGroupDisabledBorders(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Background(tok.Palette.Surface).Padding(16).AlignItems(ui.Start).Children(func() {
			ButtonGroup(c, []ButtonGroupItem{
				{ID: "d1", Label: "甲"},
				{ID: "d2", Label: "乙"},
				{ID: "d3", Label: "丙"},
			}, ButtonGroupProps{Label: "禁用边框", Disabled: true})
		})
	}, 420, 140)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleGroup, "禁用边框")
	if !ok {
		t.Fatal("expected disabled group 禁用边框")
	}
	b := info.Bounds
	y := int(b.Y) + 4
	img := tt.Image()
	near := func(x int, want ui.Color) bool {
		r, g, bl, _ := img.At(x, y).RGBA()
		dr := int(r>>8) - int(want.R)
		dg := int(g>>8) - int(want.G)
		db := int(bl>>8) - int(want.B)
		return dr*dr+dg*dg+db*db < 900
	}

	runs := []int{}
	run := 0
	for x := int(b.X); x < int(b.X+b.W); x++ {
		if near(x, tok.Palette.Divider) {
			run++
		} else if run > 0 {
			runs = append(runs, run)
			run = 0
		}
	}
	if run > 0 {
		runs = append(runs, run)
	}
	if len(runs) != 4 {
		t.Fatalf("expected 4 disabled Divider runs (outer, 2 dividers, outer), got %d: %v", len(runs), runs)
	}
	for i, w := range runs {
		if w > 3 {
			t.Fatalf("disabled border run %d is %dpx wide (doubled line): %v", i, w, runs)
		}
	}
	// The disabled outer frame must not use the enabled Border ink.
	borderPixels := 0
	for x := int(b.X); x < int(b.X+b.W); x++ {
		if near(x, tok.Palette.Border) {
			borderPixels++
		}
	}
	if borderPixels > 0 {
		t.Fatalf("disabled group frame/dividers should use Divider ink, found %d Border-ink pixels", borderPixels)
	}
}

func TestButtonGroupSharedBorders(t *testing.T) {
	tok := theme.LightPaper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).AlignItems(ui.Start).Children(func() {
			ButtonGroup(c, []ButtonGroupItem{
				{ID: "a", Label: "甲"},
				{ID: "b", Label: "乙"},
				{ID: "c", Label: "丙"},
			}, ButtonGroupProps{Label: "共享边框"})
		})
	}, 420, 140)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleGroup, "共享边框")
	if !ok {
		t.Fatal("expected group 共享边框")
	}
	b := info.Bounds
	y := int(b.Y) + 4 // inside vertical padding, away from glyphs
	img := tt.Image()
	nearBorder := func(x int) bool {
		r, g, bl, _ := img.At(x, y).RGBA()
		dr := int(r>>8) - int(tok.Palette.Border.R)
		dg := int(g>>8) - int(tok.Palette.Border.G)
		db := int(bl>>8) - int(tok.Palette.Border.B)
		return dr*dr+dg*dg+db*db < 900
	}

	runs := []int{}
	run := 0
	for x := int(b.X); x < int(b.X+b.W); x++ {
		if nearBorder(x) {
			run++
		} else if run > 0 {
			runs = append(runs, run)
			run = 0
		}
	}
	if run > 0 {
		runs = append(runs, run)
	}
	if len(runs) != 4 {
		t.Fatalf("expected 4 single border runs (outer, 2 dividers, outer), got %d: %v", len(runs), runs)
	}
	for i, w := range runs {
		if w > 2 {
			t.Fatalf("border run %d is %dpx wide (doubled line): %v", i, w, runs)
		}
	}
}
