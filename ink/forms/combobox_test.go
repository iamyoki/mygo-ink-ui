package forms

import (
	"strings"
	"testing"

	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"

	"github.com/egoist/mygo/ui"
)

func comboboxTestOptions() []SelectOption {
	return []SelectOption{
		{Value: "a", Label: "Alpha"},
		{Value: "b", Label: "Beta"},
		{Value: "c", Label: "Gamma"},
	}
}

func TestComboboxFilterAndChoose(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "fruit", &val, opts, ComboboxProps{
				Label:       "Favorite",
				Placeholder: "Choose a fruit...",
			})
		})
	}, 320, 300)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "Favorite")
	if !ok {
		t.Fatalf("combobox accessible node Favorite not found, texts=%q", tt.Texts())
	}
	if info.Value != "Alpha" {
		t.Fatalf("expected selected label Alpha in the input, got value %q", info.Value)
	}
	clickRole(t, tt, ui.RoleComboBox, "Favorite")
	tt.Frame()
	for _, want := range []string{"Beta", "Gamma"} {
		if !tt.HasText(want) {
			t.Errorf("expected popup option %q, texts=%q", want, tt.Texts())
		}
	}

	// Typing replaces the selected label (select-all on open) and filters options.
	tt.Type("ga")
	tt.Frame()
	if !tt.HasText("Gamma") {
		t.Fatalf("filter should keep Gamma, texts=%q", tt.Texts())
	}
	if tt.HasText("Beta") {
		t.Errorf("filter should hide Beta, texts=%q", tt.Texts())
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val != "c" {
		t.Fatalf("Enter on filtered Gamma should set value c, got %q", val)
	}
	if !tt.Focused("Favorite") {
		t.Error("input should keep focus after choosing")
	}
	if tt.HasText("Beta") {
		t.Error("popup should close after choosing")
	}
}

func TestComboboxPopupAlignsWithFieldEdge(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := []SelectOption{
		{Value: "a", Label: "Alpha"},
		{Value: "b", Label: "Beta"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "align", &val, opts, ComboboxProps{
				Label:       "Fruit",
				Placeholder: "Pick one",
				Description: "Helper copy",
				Width:       260,
			})
		})
	}, 360, 260)
	tt.Frame()

	clickRole(t, tt, ui.RoleComboBox, "Fruit")
	tt.Frame()

	input, ok := tt.AccessByRole(ui.RoleComboBox, "Fruit")
	if !ok {
		t.Fatal("Fruit combobox not found")
	}
	desc, ok := tt.Find("Helper copy")
	if !ok {
		t.Fatal("combobox description not found")
	}
	if dx := input.Bounds.X - desc.X; dx < -1 || dx > 1 {
		t.Errorf("combobox input should share the field left edge: input x=%.1f, field content x=%.1f (dx=%.1f)", input.Bounds.X, desc.X, dx)
	}
	option, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("Beta option not found")
	}
	if dx := option.X - desc.X; dx < 7 || dx > 12 {
		t.Errorf("popup option text should sit at the field edge plus panel/item inset (~10): option x=%.1f, field x=%.1f (dx=%.1f)", option.X, desc.X, dx)
	}
}

func TestComboboxKeyboardNavigationAndEscape(t *testing.T) {
	tok := theme.LightPaper()
	val := ""
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "nav", &val, opts, ComboboxProps{Label: "Pick"})
		})
	}, 320, 300)
	tt.Frame()

	clickRole(t, tt, ui.RoleComboBox, "Pick")
	tt.Frame()
	// Down highlights the first option, then the second; Enter chooses it.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val != "b" {
		t.Fatalf("Down Down Enter should choose Beta, got %q", val)
	}
	if tt.HasText("Gamma") {
		t.Error("popup should close after Enter")
	}

	// Reopen and close with Escape without changing the value.
	clickRole(t, tt, ui.RoleComboBox, "Pick")
	tt.Frame()
	if !tt.HasText("Gamma") {
		t.Fatalf("reopened popup should show Gamma, texts=%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Gamma") {
		t.Error("Escape should close the popup")
	}
	if val != "b" {
		t.Fatalf("Escape should not change value, got %q", val)
	}
}

func TestComboboxMouseClickOption(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "mouse", &val, opts, ComboboxProps{Label: "Mouse fruit"})
		})
	}, 320, 300)
	tt.Frame()

	clickRole(t, tt, ui.RoleComboBox, "Mouse fruit")
	tt.Frame()
	if !tt.HasText("Beta") || !tt.HasText("Gamma") {
		t.Fatalf("popup should render options before click, texts=%q", tt.Texts())
	}
	// The open popup must win hit-testing/ZIndex over content below the input.
	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("click Beta option in open popup: %v", err)
	}
	tt.Frame()
	if val != "b" {
		t.Fatalf("clicking Beta option should choose b, got %q", val)
	}
	if tt.HasText("Gamma") {
		t.Error("popup should close after mouse choice")
	}
	info, ok := tt.AccessByRole(ui.RoleComboBox, "Mouse fruit")
	if !ok {
		t.Fatal("combobox accessible node Mouse fruit not found")
	}
	if info.Value != "Beta" {
		t.Errorf("combobox should show chosen Beta, got %q", info.Value)
	}
}

func TestComboboxClearFocusRing(t *testing.T) {
	tok := theme.LightPaper()
	val := "b"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Background(tok.Palette.Surface).Padding(16).Children(func() {
			Combobox(c, "clear-focus", &val, opts, ComboboxProps{Label: "Focus fruit"})
		})
	}, 320, 220)
	tt.Frame()

	// Tab past the input to the Clear button; it must show a visible accent focus ring.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Clear") {
		t.Fatalf("Tab should focus Clear, focused texts=%q", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "Clear")
	if !ok {
		t.Fatal("Clear button not accessible")
	}
	if info.Bounds.W < 24 || info.Bounds.H < 24 {
		t.Errorf("Combobox Clear hit target should be at least 24x24, got %.1fx%.1f", info.Bounds.W, info.Bounds.H)
	}
	img := tt.Image()
	pal := tok.Palette
	nearAccent := func(px int, py int) bool {
		r, g, b, _ := img.At(px, py).RGBA()
		dr := int(r>>8) - int(pal.Accent.R)
		dg := int(g>>8) - int(pal.Accent.G)
		db := int(b>>8) - int(pal.Accent.B)
		return dr*dr+dg*dg+db*db < 1200
	}
	x0 := max(0, int(info.Bounds.X)-6)
	y0 := max(0, int(info.Bounds.Y)-6)
	x1 := min(img.Rect.Dx(), int(info.Bounds.X+info.Bounds.W)+6)
	y1 := min(img.Rect.Dy(), int(info.Bounds.Y+info.Bounds.H)+6)
	found := false
	for y := y0; y < y1 && !found; y++ {
		for x := x0; x < x1; x++ {
			if nearAccent(x, y) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("focused Clear button should draw a visible Accent focus ring")
	}
}

func TestComboboxClear(t *testing.T) {
	tok := theme.LightPaper()
	val := "b"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "clear", &val, opts, ComboboxProps{Label: "Fruit"})
		})
	}, 320, 220)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleComboBox, "Fruit")
	if !ok {
		t.Fatal("combobox accessible node Fruit not found")
	}
	if info.Value != "Beta" {
		t.Fatalf("expected selected label Beta, got value %q", info.Value)
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatalf("click Clear: %v", err)
	}
	tt.Frame()
	if val != "" {
		t.Fatalf("Clear should empty value, got %q", val)
	}
	info, ok = tt.AccessByRole(ui.RoleComboBox, "Fruit")
	if !ok {
		t.Fatal("combobox should keep its accessible name after clearing")
	}
	if info.Value != "" {
		t.Errorf("Clear should empty the input text, got value %q", info.Value)
	}
	// External value changes sync back into the input text.
	val = "c"
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleComboBox, "Fruit")
	if !ok {
		t.Fatal("combobox accessible node Fruit not found after external set")
	}
	if info.Value != "Gamma" {
		t.Errorf("external value c should show Gamma, got %q", info.Value)
	}
}

func TestComboboxDisabled(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "disabled", &val, opts, ComboboxProps{Label: "Locked", Disabled: true})
		})
	}, 320, 220)
	tt.Frame()

	if info, ok := tt.AccessByRole(ui.RoleComboBox, "Locked"); ok {
		tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	}
	tt.Frame()
	tt.Type("zzz")
	tt.Frame()
	if tt.HasText("Beta") || tt.HasText("Gamma") {
		t.Errorf("disabled combobox should not open, texts=%q", tt.Texts())
	}
	if val != "a" {
		t.Fatalf("disabled combobox should not mutate value, got %q", val)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear"); ok {
		t.Error("disabled combobox should not show a Clear action")
	}
}

func TestComboboxErrorAndMetadata(t *testing.T) {
	tok := theme.LightPaper()
	val := "a"
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(12).Children(func() {
			Combobox(c, "error", &val, opts, ComboboxProps{
				Label:       "ErrCombo",
				Description: "选择一项有效内容",
				Error:       "该项不在列表中",
				State:       StateWarning,
				Width:       220,
			})
		})
	}, 360, 240)
	tt.Frame()

	for _, want := range []string{"选择一项有效内容", "该项不在列表中"} {
		if !tt.HasText(want) {
			t.Errorf("expected metadata text %q to render", want)
		}
	}
	info, ok := tt.AccessByRole(ui.RoleComboBox, "ErrCombo")
	if !ok {
		t.Fatal("combobox accessible node ErrCombo not found")
	}
	if !info.Invalid {
		t.Error("combobox with Error should be Invalid for assistive technology")
	}
	if !strings.Contains(info.Description, "该项不在列表中") || !strings.Contains(info.Description, "选择一项有效内容") {
		t.Errorf("expected error and description in accessible Description, got %q", info.Description)
	}
	img := tt.Image()
	if !rectHasColorPad(img, info.Bounds, tok.Palette.Danger, 12, 12) {
		t.Error("combobox with Error should render Danger border")
	}
}

func TestComboboxNoMatchEmptyState(t *testing.T) {
	tok := theme.LightPaper()
	val := ""
	opts := comboboxTestOptions()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, tok)
		ui.Box(c).Fill().Padding(16).Children(func() {
			Combobox(c, "empty", &val, opts, ComboboxProps{
				Label:       "Search",
				Placeholder: "Search...",
			})
		})
	}, 320, 260)
	tt.Frame()

	clickRole(t, tt, ui.RoleComboBox, "Search")
	tt.Frame()
	tt.Type("zzz")
	tt.Frame()
	if !tt.HasText("No matches") {
		t.Fatalf("no match should show compact empty state, texts=%q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "No matches"); !ok {
		t.Error("no match should expose the compact EmptyState group")
	}
	if tt.HasText("Alpha") || tt.HasText("Beta") {
		t.Errorf("no match should hide all options, texts=%q", tt.Texts())
	}
	// Keys have nothing to choose and Escape closes the empty popup.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val != "" {
		t.Fatalf("Enter with no match should keep value empty, got %q", val)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("No matches") {
		t.Error("Escape should close the empty popup")
	}
}

func TestComboboxCustomEmptyProps(t *testing.T) {
	tok := theme.LightPaper()
	opts := comboboxTestOptions()

	t.Run("EmptyText overrides default", func(t *testing.T) {
		val := ""
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			ui.Box(c).Fill().Padding(16).Children(func() {
				Combobox(c, "empty-text", &val, opts, ComboboxProps{
					Label:       "Filter",
					Placeholder: "Filter...",
					EmptyText:   "Nothing found",
				})
			})
		}, 320, 260)
		tt.Frame()

		clickRole(t, tt, ui.RoleComboBox, "Filter")
		tt.Frame()
		tt.Type("zzz")
		tt.Frame()
		if !tt.HasText("Nothing found") {
			t.Fatalf("expected custom EmptyText %q, texts=%q", "Nothing found", tt.Texts())
		}
		if tt.HasText("No matches") {
			t.Errorf("default empty text should not render when EmptyText is set, texts=%q", tt.Texts())
		}
	})

	t.Run("Empty callback overrides EmptyText and default", func(t *testing.T) {
		val := ""
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c, tok)
			ui.Box(c).Fill().Padding(16).Children(func() {
				Combobox(c, "empty-fn", &val, opts, ComboboxProps{
					Label:       "FilterFn",
					Placeholder: "Filter...",
					EmptyText:   "Should be ignored",
					Empty: func() {
						data.EmptyState(c, data.EmptyStateProps{
							Title:   "Custom combobox empty",
							Compact: true,
						})
					},
				})
			})
		}, 320, 260)
		tt.Frame()

		clickRole(t, tt, ui.RoleComboBox, "FilterFn")
		tt.Frame()
		tt.Type("zzz")
		tt.Frame()
		if !tt.HasText("Custom combobox empty") {
			t.Fatalf("expected custom Empty callback output, texts=%q", tt.Texts())
		}
		if tt.HasText("Should be ignored") || tt.HasText("No matches") {
			t.Errorf("Empty callback should override EmptyText and default, texts=%q", tt.Texts())
		}
	})
}
