package data

import (
	"image/color"
	"slices"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func listboxOptions() []ListBoxOption {
	return []ListBoxOption{
		{Value: "a", Label: "Alpha", Description: "First item"},
		{Value: "b", Label: "Beta", Description: "Second item"},
		{Value: "c", Label: "Gamma", Description: "Disabled item", Disabled: true},
		{Value: "d", Label: "Delta", Description: "Fourth item"},
	}
}

func TestListBoxSingleSelectClick(t *testing.T) {
	tok := theme.LightPaper()
	value := "a"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ListBox(c, "single", listboxOptions(), ListBoxProps{
				Label:  "Single list",
				Value:  &value,
				Height: 240,
			}).Width(320)
		})
	}, 420, 360)
	tt.Frame()

	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("click Beta: %v", err)
	}
	tt.Frame()
	if value != "b" {
		t.Fatalf("expected single Value to be %q, got %q", "b", value)
	}

	list, ok := tt.AccessByRole(ui.RoleListBox, "Single list")
	if !ok {
		t.Fatal("expected accessible RoleListBox named Single list")
	}
	if list.Multiselectable {
		t.Fatal("single ListBox must not be multiselectable")
	}
	alpha, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
	if !ok {
		t.Fatal("expected option Alpha")
	}
	if alpha.Selected {
		t.Fatal("Alpha should no longer be selected")
	}
	beta, ok := tt.AccessByRole(ui.RoleOption, "Beta")
	if !ok {
		t.Fatal("expected option Beta")
	}
	if !beta.Selected {
		t.Fatal("Beta should be selected")
	}
	if beta.Role != ui.RoleOption {
		t.Fatalf("expected RoleOption, got %v", beta.Role)
	}
}

func TestListBoxKeyboardNavigationSkipsDisabled(t *testing.T) {
	tok := theme.LightPaper()
	value := ""
	changes := [][]string{}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ListBox(c, "keys", listboxOptions(), ListBoxProps{
				Label:    "Keyboard list",
				Value:    &value,
				Height:   240,
				OnChange: func(values []string) { changes = append(changes, append([]string(nil), values...)) },
			}).Width(320)
		})
	}, 420, 360)
	tt.Frame()

	// Tab enters the single-strip list at the first enabled option; Space selects it.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Alpha") {
		t.Fatal("Tab should focus the first option Alpha")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if value != "a" {
		t.Fatalf("Space on first option: value=%q, want a", value)
	}
	if len(changes) != 1 || !slices.Equal(changes[0], []string{"a"}) {
		t.Fatalf("Space should report one selection change [a], got %v", changes)
	}

	// Down moves focus to Beta without changing selection.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.Focused("Beta") {
		t.Fatal("Down should focus Beta")
	}
	if value != "a" {
		t.Fatalf("Down should not select without Enter/Space: value=%q, want a", value)
	}
	if len(changes) != 1 {
		t.Fatalf("Down should not fire OnChange, got %v", changes)
	}

	// Down skips the disabled Gamma option and moves focus to Delta.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.Focused("Delta") {
		t.Fatal("Down past disabled option should focus Delta")
	}
	if value != "a" {
		t.Fatalf("Down past disabled option changed selection: value=%q, want a", value)
	}

	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if !tt.Focused("Alpha") {
		t.Fatal("Home should focus Alpha")
	}
	if value != "a" {
		t.Fatalf("Home changed selection: value=%q, want a", value)
	}

	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if !tt.Focused("Delta") {
		t.Fatal("End should focus Delta")
	}
	if value != "a" {
		t.Fatalf("End changed selection: value=%q, want a", value)
	}

	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if !tt.Focused("Beta") {
		t.Fatal("Up past disabled option should focus Beta")
	}
	if value != "a" {
		t.Fatalf("Up changed selection: value=%q, want a", value)
	}
	if len(changes) != 1 {
		t.Fatalf("arrow/Home/End navigation should not fire OnChange, got %v", changes)
	}

	// Enter selects the focused option without needing a second key press.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value != "b" {
		t.Fatalf("Enter should select focused Beta: value=%q, want b", value)
	}
	if len(changes) != 2 || !slices.Equal(changes[1], []string{"b"}) {
		t.Fatalf("Enter should report selection change [b], got %v", changes)
	}
}

func TestListBoxMultipleSelection(t *testing.T) {
	tok := theme.LightPaper()
	values := []string{"a"}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ListBox(c, "multi", listboxOptions(), ListBoxProps{
				Label:    "Multi list",
				Multiple: true,
				Values:   &values,
				Height:   240,
			}).Width(320)
		})
	}, 420, 360)
	tt.Frame()

	list, ok := tt.AccessByRole(ui.RoleListBox, "Multi list")
	if !ok {
		t.Fatal("expected accessible RoleListBox named Multi list")
	}
	if !list.Multiselectable {
		t.Fatal("multiple ListBox should be multiselectable")
	}

	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("click Beta: %v", err)
	}
	tt.Frame()
	if !slices.Equal(values, []string{"a", "b"}) {
		t.Fatalf("after clicking Beta: values=%v, want [a b]", values)
	}

	// Clicking a selected option toggles it off.
	if err := tt.Click("Alpha"); err != nil {
		t.Fatalf("click Alpha: %v", err)
	}
	tt.Frame()
	if !slices.Equal(values, []string{"b"}) {
		t.Fatalf("after clicking Alpha: values=%v, want [b]", values)
	}

	// Space toggles the focused option; arrows only move focus in multi mode.
	if err := tt.Click("Alpha"); err != nil {
		t.Fatalf("click Alpha again: %v", err)
	}
	tt.Frame()
	if !slices.Equal(values, []string{"a", "b"}) {
		t.Fatalf("after clicking Alpha: values=%v, want [a b]", values)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !slices.Equal(values, []string{"a", "b"}) {
		t.Fatalf("arrow changed multi selection: values=%v", values)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !slices.Equal(values, []string{"a"}) {
		t.Fatalf("Space did not toggle focused Beta off: values=%v", values)
	}

	beta, ok := tt.AccessByRole(ui.RoleOption, "Beta")
	if !ok {
		t.Fatal("expected option Beta")
	}
	if beta.Selected {
		t.Fatal("Beta should be deselected")
	}
	alpha, _ := tt.AccessByRole(ui.RoleOption, "Alpha")
	if !alpha.Selected {
		t.Fatal("Alpha should be selected")
	}
}

func TestListBoxDisabledOptionIgnored(t *testing.T) {
	tok := theme.LightPaper()
	value := "a"

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ListBox(c, "disabled", listboxOptions(), ListBoxProps{
				Label:  "Disabled list",
				Value:  &value,
				Height: 240,
			}).Width(320)
		})
	}, 420, 360)
	tt.Frame()

	gamma, ok := tt.AccessByRole(ui.RoleOption, "Gamma")
	if !ok {
		t.Fatal("expected disabled option Gamma")
	}
	if !gamma.Disabled {
		t.Fatal("Gamma should be reported disabled to assistive technology")
	}

	_ = tt.Click("Gamma")
	tt.Frame()
	if value != "a" {
		t.Fatalf("clicking disabled option changed value to %q", value)
	}
	if gamma, _ := tt.AccessByRole(ui.RoleOption, "Gamma"); gamma.Selected {
		t.Fatal("disabled option must not become selected")
	}
}

func TestListBoxEmptyState(t *testing.T) {
	tok := theme.LightPaper()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			ListBox(c, "empty-fallback", nil, ListBoxProps{
				Label: "Empty fallback",
			}).Width(280)
			ListBox(c, "empty-default", nil, ListBoxProps{
				Label:     "Empty default",
				EmptyText: "No entries yet",
			}).Width(280)
			ListBox(c, "empty-custom", nil, ListBoxProps{
				Label: "Empty custom",
				Empty: func() {
					EmptyState(c, EmptyStateProps{
						Title:   "Custom empty builder",
						Compact: true,
					})
				},
			}).Width(280)
		})
	}, 420, 360)
	tt.Frame()

	if !tt.HasText("No options") {
		t.Fatalf("expected English fallback empty text, got %q", tt.Texts())
	}
	if !tt.HasText("No entries yet") {
		t.Fatalf("expected default empty text, got %q", tt.Texts())
	}
	if !tt.HasText("Custom empty builder") {
		t.Fatalf("expected custom empty builder content, got %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleListBox, "Empty default"); !ok {
		t.Fatal("empty ListBox should still be an accessible RoleListBox")
	}
}

func TestListBoxScrollsOverflow(t *testing.T) {
	tok := theme.LightPaper()
	opts := make([]ListBoxOption, 12)
	for i := range opts {
		opts[i] = ListBoxOption{
			Value: string(rune('a' + i)),
			Label: "Item " + string(rune('A'+i)),
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ListBox(c, "overflow", opts, ListBoxProps{
				Label:  "Overflow list",
				Height: 120,
			}).Width(280)
		})
	}, 380, 320)
	tt.Frame()

	list, ok := tt.AccessByRole(ui.RoleListBox, "Overflow list")
	if !ok {
		t.Fatal("expected accessible overflow ListBox")
	}
	if list.Bounds.H > 160 {
		t.Fatalf("ListBox height %.1f did not respect Height=120 max", list.Bounds.H)
	}

	before, ok := tt.Find("Item A")
	if !ok {
		t.Fatal("expected first item rendered")
	}
	cx := list.Bounds.X + list.Bounds.W*0.5
	cy := list.Bounds.Y + list.Bounds.H*0.5
	tt.Move(cx, cy)
	tt.Scroll(cx, cy, 0, 96)
	tt.Frame()
	after, ok := tt.Find("Item A")
	if !ok {
		t.Fatal("expected first item still built after scroll")
	}
	if after.W > 0 && after.H > 0 {
		t.Fatalf("scroll did not move first item out of view: %+v -> %+v", before, after)
	}

	// Scrolling to the end brings the last item into view within the clamped list.
	tt.Scroll(cx, cy, 0, 1000)
	tt.Frame()
	last, ok := tt.Find("Item L")
	if !ok {
		t.Fatal("expected last item rendered")
	}
	if last.H <= 0 || last.W <= 0 || last.Y < list.Bounds.Y || last.Y+last.H > list.Bounds.Y+list.Bounds.H+1 {
		t.Fatalf("last item not visible at end of scroll: %+v in list %+v", last, list.Bounds)
	}
}

func listBoxTestNear(got color.RGBA, want ui.Color, tol int) bool {
	diff := func(a, b uint8) int {
		d := int(a) - int(b)
		if d < 0 {
			d = -d
		}
		return d
	}
	return diff(got.R, want.R) <= tol && diff(got.G, want.G) <= tol && diff(got.B, want.B) <= tol
}

func TestListBoxSelectionPatternLightAndDark(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", theme.LightPaper()},
		{"dark", theme.DarkCarbon()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tok := tc.tok
			pal := tok.Palette
			value := "b"
			opts := []ListBoxOption{
				{Value: "a", Label: "Alpha"},
				{Value: "b", Label: "Beta"},
				{Value: "c", Label: "Gamma", Disabled: true},
			}

			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c, tok)
				ui.Box(c).Fill().Background(pal.Background).Padding(16).Children(func() {
					ListBox(c, "pixels", opts, ListBoxProps{
						Label:  "Pattern list",
						Value:  &value,
						Height: 240,
					}).Width(300)
				})
			}, 360, 280)
			tt.Frame()

			selected, ok := tt.AccessByRole(ui.RoleOption, "Beta")
			if !ok {
				t.Fatal("expected Beta option")
			}
			unselected, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
			if !ok {
				t.Fatal("expected Alpha option")
			}
			disabled, ok := tt.AccessByRole(ui.RoleOption, "Gamma")
			if !ok {
				t.Fatal("expected Gamma option")
			}

			img := tt.Image()
			rowPoint := func(r ui.Rect) (int, int) {
				return int(r.X + r.W - 10), int(r.Y + r.H*0.5)
			}

			// Selected row is a lifted Surface plate.
			sx, sy := rowPoint(selected.Bounds)
			if got := img.RGBAAt(sx, sy); !listBoxTestNear(got, pal.Surface, 8) {
				t.Fatalf("selected row plate = %v, want Surface %v", got, pal.Surface)
			}
			// Unselected row shows the Background paper ground.
			ux, uy := rowPoint(unselected.Bounds)
			if got := img.RGBAAt(ux, uy); !listBoxTestNear(got, pal.Background, 8) {
				t.Fatalf("unselected row = %v, want Background %v", got, pal.Background)
			}

			// Selected row carries the 5px cobalt square dot near its leading edge.
			hasAccent := func(r ui.Rect) bool {
				x0 := int(r.X)
				y0 := int(r.Y)
				x1 := int(r.X + 34)
				y1 := int(r.Y + r.H)
				if x1 > img.Rect.Dx() {
					x1 = img.Rect.Dx()
				}
				if y1 > img.Rect.Dy() {
					y1 = img.Rect.Dy()
				}
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						if listBoxTestNear(img.RGBAAt(x, y), pal.Accent, 20) {
							return true
						}
					}
				}
				return false
			}
			if !hasAccent(selected.Bounds) {
				t.Fatal("selected row is missing the cobalt selection dot")
			}
			if hasAccent(unselected.Bounds) {
				t.Fatal("unselected row should not show a cobalt dot")
			}

			// Hover gives a quiet SurfaceHover wash on enabled rows.
			cx := unselected.Bounds.X + unselected.Bounds.W*0.5
			cy := unselected.Bounds.Y + unselected.Bounds.H*0.5
			tt.Move(cx, cy)
			tt.Frame()
			img = tt.Image()
			if got := img.RGBAAt(ux, uy); !listBoxTestNear(got, pal.SurfaceHover, 10) {
				t.Fatalf("hovered row = %v, want SurfaceHover %v", got, pal.SurfaceHover)
			}

			// Disabled rows ignore hover and keep the paper ground.
			dcx := disabled.Bounds.X + disabled.Bounds.W*0.5
			dcy := disabled.Bounds.Y + disabled.Bounds.H*0.5
			tt.Move(dcx, dcy)
			tt.Frame()
			img = tt.Image()
			dx, dy := rowPoint(disabled.Bounds)
			if got := img.RGBAAt(dx, dy); !listBoxTestNear(got, pal.Background, 8) {
				t.Fatalf("disabled row hovered = %v, want Background %v", got, pal.Background)
			}
		})
	}
}
