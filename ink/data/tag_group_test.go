package data

import (
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func TestTagGroupRemoveClick(t *testing.T) {
	tok := theme.LightPaper()
	tags := []string{"Design", "Print", "Ink"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		TagGroup(c, "demo", &tags)
	}, 320, 80)
	tt.Frame()

	remove, ok := tt.AccessByRole(ui.RoleButton, "Remove Print")
	if !ok {
		t.Fatal("remove Print button not accessible")
	}
	if remove.Bounds.W < 24 || remove.Bounds.H < 24 {
		t.Fatalf("remove target should be at least 24x24, got %.1fx%.1f", remove.Bounds.W, remove.Bounds.H)
	}
	if err := tt.Click("Remove Print"); err != nil {
		t.Fatalf("click remove Print: %v", err)
	}
	tt.Frame()
	want := []string{"Design", "Ink"}
	if len(tags) != len(want) {
		t.Fatalf("tags after remove = %v, want %v", tags, want)
	}
	for i := range want {
		if tags[i] != want[i] {
			t.Fatalf("tags after remove = %v, want %v", tags, want)
		}
	}
	if tt.HasText("Print") {
		t.Fatal("removed tag still rendered")
	}
}

func TestTagGroupReadOnly(t *testing.T) {
	tok := theme.LightPaper()
	tags := []string{"Design", "Print"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		TagGroup(c, "ro", &tags, TagGroupProps{ReadOnly: true})
	}, 320, 80)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Design"); ok {
		t.Fatal("read-only TagGroup should not render remove buttons")
	}
	if !tt.HasText("Design") || !tt.HasText("Print") {
		t.Fatal("read-only TagGroup should still render its tags")
	}
}

func TestTagGroupReadOnlyKeyboardFocusAndNavigation(t *testing.T) {
	tok := theme.LightPaper()
	pal := tok.Palette
	tags := []string{"Design", "Print", "Ink"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(pal.Surface).Padding(8).Children(func() {
			TagGroup(c, "ro-keys", &tags, TagGroupProps{Label: "Read-only tags", ReadOnly: true})
		})
	}, 360, 100)
	tt.Frame()

	if info, ok := tt.AccessByRole(ui.RoleGroup, "Read-only tags"); !ok {
		t.Fatal("read-only TagGroup should expose an accessible group")
	} else if info.Name != "Read-only tags" {
		t.Fatalf("group accessible name = %q", info.Name)
	}
	// Tab enters the read-only group at the first tag and arrows navigate it.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Design") {
		t.Fatalf("Tab should focus the first read-only tag, texts=%q", tt.Texts())
	}
	// Focus cue is the accent tag border.
	info, ok := tt.AccessByRole(ui.RoleListItem, "Design")
	if !ok {
		t.Fatal("read-only tag Design should be accessible")
	}
	img := tt.Image()
	b := info.Bounds
	foundAccent := false
	for y := int(b.Y) - 1; y <= int(b.Y+b.H)+1 && !foundAccent; y++ {
		for x := int(b.X) - 1; x <= int(b.X+b.W)+1; x++ {
			if x < 0 || y < 0 || x >= img.Rect.Dx() || y >= img.Rect.Dy() {
				continue
			}
			if listBoxTestNear(img.RGBAAt(x, y), pal.Accent, 20) {
				foundAccent = true
				break
			}
		}
	}
	if !foundAccent {
		t.Fatal("focused read-only tag should show an Accent border focus cue")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.Focused("Print") {
		t.Fatal("Right arrow should move read-only tag focus to Print")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if !tt.Focused("Ink") {
		t.Fatal("End should move read-only tag focus to Ink")
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if !tt.Focused("Design") {
		t.Fatal("Home should move read-only tag focus to Design")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if !tt.Focused("Ink") {
		t.Fatal("Left arrow should wrap read-only tag focus to Ink")
	}
}

func TestTagGroupDisabled(t *testing.T) {
	tok := theme.LightPaper()
	tags := []string{"Design", "Print"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		TagGroup(c, "dis", &tags, TagGroupProps{Disabled: true})
	}, 320, 80)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleButton, "Remove Design")
	if !ok {
		t.Fatal("disabled TagGroup should keep labeled remove buttons")
	}
	if !info.Disabled {
		t.Fatal("remove button in disabled TagGroup should be disabled")
	}
	_ = tt.Click("Remove Design")
	tt.Frame()
	if len(tags) != 2 || tags[0] != "Design" || tags[1] != "Print" {
		t.Fatalf("disabled TagGroup should ignore remove click, got %v", tags)
	}
}

func TestTagGroupKeyboardNavigation(t *testing.T) {
	tok := theme.LightPaper()
	tags := []string{"Design", "Print", "Ink"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		TagGroup(c, "keys", &tags, TagGroupProps{Label: "Document tags"})
	}, 360, 80)
	tt.Frame()

	if info, ok := tt.AccessByRole(ui.RoleGroup, "Document tags"); !ok {
		t.Fatal("TagGroup should expose an accessible group role and label")
	} else if info.Name != "Document tags" {
		t.Fatalf("group accessible name = %q, want Document tags", info.Name)
	}

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Remove Design") {
		t.Fatal("Tab should focus the first tag remove button")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.Focused("Remove Print") {
		t.Fatal("Right arrow should move focus to the next tag")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.Focused("Remove Ink") {
		t.Fatal("Right arrow should move focus to the last tag")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.Focused("Remove Design") {
		t.Fatal("Right arrow should wrap focus to the first tag")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if !tt.Focused("Remove Ink") {
		t.Fatal("Left arrow should wrap focus to the last tag")
	}
}

func TestTagGroupKeyboardRemove(t *testing.T) {
	tok := theme.LightPaper()
	tags := []string{"Design", "Print"}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		TagGroup(c, "enter", &tags)
	}, 320, 80)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Remove Design") {
		t.Fatal("Tab should focus the first tag remove button")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(tags) != 1 || tags[0] != "Print" {
		t.Fatalf("Enter on focused remove should delete Design, got %v", tags)
	}
}

func TestTagGroupEmpty(t *testing.T) {
	tok := theme.LightPaper()
	var nilTags *[]string
	tags := []string{}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		TagGroup(c, "empty", &tags)
		TagGroup(c, "nil", nilTags)
	}, 320, 80)
	tt.Frame()

	if tt.HasText("Remove") {
		t.Fatal("empty TagGroup should not render remove controls")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Tags"); !ok {
		t.Fatal("empty TagGroup should still expose its group")
	}
	_ = tt.Click("Remove")
	if len(tags) != 0 {
		t.Fatalf("empty TagGroup should stay empty, got %v", tags)
	}
}
